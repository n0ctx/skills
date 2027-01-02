package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const videoPage = `<script>window.__INITIAL_STATE__={"error":{},"tags":[{"tag_name":"t"}],"videoData":{"aid":2,"bvid":"BV1xx411c7mD","title":"T","pubdate":1489905816,"desc":"-","owner":{"name":"A"},"stat":{"view":5,"like":2},"rights":{"pay":0},"pages":[{"page":1,"part":"one","duration":60},{"page":2,"part":"two","duration":100}]}};(function(){})()</script>`

type site struct {
	calls  int
	status int
	body   string
	to     string
}

func (s *site) RoundTrip(r *http.Request) (*http.Response, error) {
	s.calls++
	h := http.Header{}
	if s.to != "" {
		h.Set("Location", s.to)
	}
	return &http.Response{StatusCode: s.status, Header: h, Body: io.NopCloser(strings.NewReader(s.body)), Request: r}, nil
}

func use(t *testing.T, s *site) *store {
	dir, old := t.TempDir(), openStore
	openStore = func() (*store, error) { return newStore(dir, s) }
	oldSession := sessionDir
	sessionDir = func() (string, error) { return filepath.Join(dir, "config"), nil }
	t.Cleanup(func() { openStore, sessionDir = old, oldSession })
	st, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func code(err error) string {
	var f failure
	errors.As(err, &f)
	return f.Code
}

func TestInput(t *testing.T) {
	for raw, want := range map[string]target{
		"BV1xx411c7mD": {id: "BV1xx411c7mD"},
		"av170001":     {id: "av170001"},
		"看看 https://www.bilibili.com/video/BV1xx411c7mD/?p=2&share=1 吧": {id: "BV1xx411c7mD", part: 2},
		"m.bilibili.com/video/av170001":                                 {id: "av170001"},
		"【标题】 https://b23.tv/AbC123d":                                   {short: "https://b23.tv/AbC123d"},
		"https://b23.tv/BV1xx411c7mD":                                   {id: "BV1xx411c7mD"},
	} {
		if got, err := parseInput(raw); err != nil || got != want {
			t.Errorf("%s: %+v %v", raw, got, err)
		}
	}
	for _, raw := range []string{"", "hello", "BV1xx411c7mDextra", "https://evil.com/x", "https://www.bilibili.com/bangumi/play/ep1", "https://live.bilibili.com/1"} {
		if got, err := parseInput(raw); err == nil {
			t.Errorf("%q accepted as %+v", raw, got)
		}
	}
}

func TestReadPartsAndCache(t *testing.T) {
	s := &site{status: 200, body: videoPage}
	use(t, s)
	v, err := read(context.Background(), "https://www.bilibili.com/video/BV1xx411c7mD/?p=2", 0, "", false)
	if err != nil || v.Part != 2 || v.Duration != 100 || v.PartTitle != "two" || v.Text != "" || v.Date != "2017-03-19" || v.Subtitles.Status != "login_required" {
		t.Fatalf("%+v %v", v, err)
	}
	if v, err = read(context.Background(), "BV1xx411c7mD", 1, "", false); err != nil || v.Duration != 60 || s.calls != 1 {
		t.Fatalf("%+v %v calls=%d", v, err, s.calls)
	}
	if _, err = read(context.Background(), "BV1xx411c7mD", 3, "", false); code(err) != "usage" {
		t.Fatal(err)
	}
}

func TestPageProblems(t *testing.T) {
	gone := `window.__INITIAL_STATE__={"error":{"code":404,"trueCode":62002},"videoData":{"stat":{},"owner":{}}};`
	for page, want := range map[string]string{gone: "unavailable", "<html>": "format_changed", `window.__INITIAL_STATE__={"error":{}};`: "format_changed"} {
		if _, err := parseVideo(page, "BV1xx411c7mD"); code(err) != want {
			t.Errorf("%s: %v", page, err)
		}
	}
	use(t, &site{status: 200, body: videoPage})
	if _, err := read(context.Background(), "BV1yy411c7mD", 0, "", false); code(err) != "wrong_video" {
		t.Fatal(err)
	}
}

func TestRefusalBlocksLaterRequests(t *testing.T) {
	s := &site{status: 412}
	use(t, s)
	for _, id := range []string{"BV1xx411c7mD", "BV1yy411c7mD"} {
		_, err := read(context.Background(), id, 0, "", false)
		if code(err) != "refused" {
			t.Fatal(err)
		}
	}
	if s.calls != 1 {
		t.Fatalf("%d requests after a refusal", s.calls)
	}
}

func TestCorruptGateStopsTraffic(t *testing.T) {
	s := &site{status: 200, body: videoPage}
	st := use(t, s)
	if err := os.WriteFile(st.path(gateName), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := read(context.Background(), "BV1xx411c7mD", 0, "", false); err == nil || s.calls != 0 {
		t.Fatal(err, s.calls)
	}
}

func TestRedirectOutside(t *testing.T) {
	for _, to := range []string{"https://evil.com/", "https://www.bilibili.com/bangumi/play/ep1"} {
		s := &site{status: 302, to: to}
		use(t, s)
		if _, err := read(context.Background(), "BV1xx411c7mD", 0, "", false); code(err) != "unsupported" || s.calls != 1 {
			t.Fatal(to, err, s.calls)
		}
	}
}

func TestSearch(t *testing.T) {
	page := `<script>window.__pinia=(function(a,b){return {searchResponse:{searchAllResponse:{result:[{result_type:"user",data:[]},{result_type:"video",data:[{type:a,bvid:"BV1xx411c7mD",title:"<em class=\"keyword\">A<\u002Fem>&amp;B",author:"U",pubdate:1489905816,duration:"1:02",play:b},{type:"ad"}]}]}},searchTypeResponse:{searchTypeResponse:{result:[{type:a,bvid:"BV1",pubdate:200,play:1},{type:a,bvid:"BV2",pubdate:300,play:900}]}}}})("video",30000);</script>`
	got, err := parseSearch(page, "")
	if err != nil || !reflect.DeepEqual(got, []card{{ID: "BV1xx411c7mD", Title: "A&B", Author: "U", Date: "2017-03-19", Duration: "1:02", Views: 30000}}) {
		t.Fatalf("%+v %v", got, err)
	}
	if got, err = parseSearch(page, "pubdate"); err != nil || len(got) != 2 || got[0].ID != "BV1" {
		t.Fatal(got, err)
	}
	if _, err = parseSearch(page, "click"); code(err) != "not_sorted" {
		t.Fatal(err)
	}
	for page, want := range map[string]string{"<html>": "format_changed", "window.__pinia={};</script>": "no_results", "window.__pinia=while(1){};</script>": "format_changed"} {
		if _, err := parseSearch(page, ""); code(err) != want {
			t.Errorf("%s: %v", page, err)
		}
	}
}

func TestTimes(t *testing.T) {
	got, err := parseTimes("90, 12:30,1:02:03")
	if err != nil || !reflect.DeepEqual(got, []int{90, 750, 3723}) {
		t.Fatal(got, err)
	}
	for _, raw := range []string{"", "1:75", "1:60:00", "-1", "a", "1,,2"} {
		if _, err := parseTimes(raw); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
	m := media{at: []int{5}, frames: 2}
	if got, err := m.moments(100); err != nil || !reflect.DeepEqual(got, []int{5, 25, 75}) {
		t.Fatal(got, err)
	}
	if _, err := m.moments(5); err == nil {
		t.Fatal("time at the end accepted")
	}
}

func TestPaidMediaRefused(t *testing.T) {
	if _, err := (media{audio: true}).save(context.Background(), Video{Paid: true}); code(err) != "paid" {
		t.Fatal(err)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{"BV1xx411c7mD", "--frames", "0"}, {"BV1xx411c7mD", "--part", "0"}, {"a", "b"}, {"batch", "a"}, {"batch", "BV1xx411c7mD", "BV1yy411c7mD", "--md"}, {"search"}, {"search", "x", "--limit", "31"}, {"x", "--nope"}} {
		if err := run(context.Background(), args, io.Discard); code(err) != "usage" {
			t.Errorf("%v: %v", args, err)
		}
	}
	var b bytes.Buffer
	if err := run(context.Background(), []string{"--help"}, &b); err != nil || !strings.Contains(b.String(), "-frames") {
		t.Fatal(err, b.String())
	}
}

func TestExpiredCache(t *testing.T) {
	s := &site{status: 200, body: videoPage}
	st := use(t, s)
	st.save("BV1xx411c7mD", Video{ID: "old"})
	past := time.Now().Add(-freshFor - time.Second)
	_ = os.Chtimes(st.path("BV1xx411c7mD"), past, past)
	if v, err := read(context.Background(), "BV1xx411c7mD", 0, "", false); err != nil || v.Title != "T" {
		t.Fatal(v, err)
	}
}

// fakeTools puts stand-ins for yt-dlp and ffmpeg first on PATH.
func fakeTools(t *testing.T, ytdlp string) string {
	bin := t.TempDir()
	for name, body := range map[string]string{"yt-dlp": ytdlp, "ffmpeg": "exit 1"} {
		if err := os.WriteFile(bin+"/"+name, []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	return t.TempDir()
}

func TestFailedMediaLeavesNothing(t *testing.T) {
	use(t, &site{})
	out := fakeTools(t, `echo '{"url":"https://x/v","height":1080}'`)
	_, err := media{at: []int{1}, out: out}.save(context.Background(), Video{ID: "BV1xx411c7mD", Part: 1, Duration: 9})
	left, _ := os.ReadDir(out)
	if code(err) != "media" || len(left) != 0 {
		t.Fatal(err, left)
	}
}

func TestMediaRefusalBlocksReads(t *testing.T) {
	s := &site{status: 200, body: videoPage}
	use(t, s)
	out := fakeTools(t, "echo 'ERROR: HTTP Error 412: Precondition Failed' >&2; exit 1")
	if _, err := (media{audio: true, out: out}).save(context.Background(), Video{ID: "x", Part: 1, Duration: 9}); code(err) != "refused" {
		t.Fatal(err)
	}
	if _, err := read(context.Background(), "BV1xx411c7mD", 0, "", false); code(err) != "refused" || s.calls != 0 {
		t.Fatal(err, s.calls)
	}
}

func TestStrayLinkPart(t *testing.T) {
	use(t, &site{status: 200, body: strings.Replace(videoPage, `,{"page":2,"part":"two","duration":100}`, "", 1)})
	link := "https://www.bilibili.com/video/BV1xx411c7mD/?p=4"
	if v, err := read(context.Background(), link, 0, "", false); err != nil || v.Part != 1 {
		t.Fatal(v, err)
	}
	if _, err := read(context.Background(), link, 4, "", false); code(err) != "usage" {
		t.Fatal(err)
	}
}

func TestPickTrack(t *testing.T) {
	all := []track{{Lang: "ai-en"}, {Lang: "ai-zh"}, {Lang: "en-US"}, {Lang: "zh-CN"}}
	for n, want := range map[int]string{1: "ai-en", 2: "ai-zh", 3: "en-US", 4: "zh-CN"} {
		if got, ok := pick(all[:n], ""); !ok || got.Lang != want {
			t.Errorf("%d: %s", n, got.Lang)
		}
	}
	if got, ok := pick(all, "ai-en"); !ok || got.Lang != "ai-en" {
		t.Error(got)
	}
	if _, ok := pick(all, "fr"); ok {
		t.Error("missing language accepted")
	}
}

func TestTranscript(t *testing.T) {
	raw := `{"body":[{"from":0,"to":2,"content":"a\nb"},{"from":14,"to":15,"content":"c"},{"from":15,"to":16,"content":""},{"from":75,"to":80,"content":"d"}]}`
	if got, err := body(raw, 80); err != nil || got != "[0:00] a b c\n[1:15] d" {
		t.Fatalf("%q %v", got, err)
	}
	for _, raw := range []string{"", "{}", `{"body":[]}`, `{"body":[{"from":0,"to":90,"content":"x"}]}`, `{"body":[{"from":0,"to":9,"content":" "}]}`} {
		if _, err := body(raw, 80); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
}

func TestSubtitleCacheAndSpill(t *testing.T) {
	st := use(t, &site{status: 200, body: videoPage})
	dir, _ := sessionDir()
	_ = os.MkdirAll(dir, 0700)
	if err := (&session{dir: dir}).record(true); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{inlineLimit, inlineLimit + 1} {
		text := strings.Repeat("字", n)
		st.save("subs-BV1xx411c7mD-2-", subtitleRecord{Subtitles: Subtitles{Status: "ok", Lang: "ai-zh", Chars: n, Text: text}})
		v, err := read(context.Background(), "BV1xx411c7mD", 2, "", false)
		if err != nil {
			t.Fatal(err)
		}
		if n == inlineLimit && (v.Subtitles.Text != text || v.Subtitles.Path != "") {
			t.Fatal("short transcript was not inline")
		}
		if n > inlineLimit {
			b, err := os.ReadFile(v.Subtitles.Path)
			if err != nil || v.Subtitles.Text != "" || strings.TrimSpace(string(b)) != text {
				t.Fatal("long transcript was not saved", err)
			}
		}
	}
}

func TestStatusAndLogout(t *testing.T) {
	st := use(t, &site{})
	dir, _ := sessionDir()
	_ = os.MkdirAll(filepath.Join(dir, "chrome"), 0700)
	if err := (&session{dir: dir}).record(true); err != nil {
		t.Fatal(err)
	}
	_ = st.write(gateName, gate{Next: time.Now().Add(time.Hour), Reason: "HTTP 412"})
	var b bytes.Buffer
	if err := run(context.Background(), []string{"status"}, &b); err != nil || !strings.Contains(b.String(), `"signed_in":true`) || !strings.Contains(b.String(), "HTTP 412") {
		t.Fatal(err, b.String())
	}
	if err := run(context.Background(), []string{"logout"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatal(left)
	}
}

func TestRetryable(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	if !retryable(ctx, errQuiet) || !retryable(ctx, errUnread) || retryable(ctx, nil) || retryable(ctx, refused(gate{})) {
		t.Fatal("wrong retry decision")
	}
	if cancel(); retryable(ctx, errQuiet) {
		t.Fatal("retried after cancellation")
	}
}

func TestAvMustMatch(t *testing.T) {
	use(t, &site{status: 200, body: videoPage})
	if v, err := read(context.Background(), "av2", 0, "", false); err != nil || v.ID != "BV1xx411c7mD" {
		t.Fatal(v, err)
	}
	if _, err := read(context.Background(), "av3", 0, "", false); code(err) != "wrong_video" {
		t.Fatal(err)
	}
}

func TestToolRefusals(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	for _, status := range []int{403, 412, 429} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		_, err := command(context.Background(), "ffmpeg", "-nostdin", "-v", "warning", "-i", srv.URL, "-f", "null", "-")
		srv.Close()
		var r refusal
		if !errors.As(err, &r) {
			t.Errorf("%d: %v", status, err)
		}
	}
}

func TestSessionWritesAreAtomic(t *testing.T) {
	use(t, &site{})
	dir, _ := sessionDir()
	_ = os.MkdirAll(dir, 0700)
	s := &session{dir: dir}
	if err := s.record(true); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 300 {
			_ = s.record(true)
		}
	}()
	for {
		if got, err := openSession(); err != nil || !got.SignedIn {
			t.Fatal(err)
		}
		select {
		case <-done:
			return
		default:
		}
	}
}

// TestSignalCleanup kills a real bili process while a fake yt-dlp has a child.
func TestSignalCleanup(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "bili")
	if b, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatal(string(b))
	}
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGKILL} {
		t.Run(sig.String(), func(t *testing.T) {
			home := t.TempDir()
			mark := filepath.Join(home, "child")
			out := fakeTools(t, "sleep 30 & echo $! > '"+mark+"'; wait")
			t.Setenv("HOME", home)
			t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
			base, _ := os.UserCacheDir()
			st, err := newStore(filepath.Join(base, "bili"), nil)
			if err != nil {
				t.Fatal(err)
			}
			v, err := parseVideo(videoPage, "BV1xx411c7mD")
			if err != nil {
				t.Fatal(err)
			}
			st.save(v.ID, v)
			cmd := exec.Command(bin, v.ID, "--audio", "--out", out)
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			var pid int
			for i := 0; i < 100 && pid == 0; i++ {
				time.Sleep(50 * time.Millisecond)
				b, _ := os.ReadFile(mark)
				pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
			}
			if pid == 0 {
				t.Fatal("fake downloader did not start")
			}
			start := time.Now()
			_ = syscall.Kill(-cmd.Process.Pid, sig)
			_ = cmd.Wait()
			if took := time.Since(start); took > 3*time.Second {
				t.Errorf("exit took %s", took)
			}
			if left, _ := os.ReadDir(out); len(left) != 0 && sig != syscall.SIGKILL {
				t.Error("partial media left")
			}
			time.Sleep(300 * time.Millisecond)
			if syscall.Kill(pid, 0) == nil {
				t.Error("downloader child survived")
			}
		})
	}
}

func TestLockedKeychainKeepsSignIn(t *testing.T) {
	st := use(t, &site{})
	old := keychainOpen
	keychainOpen = func(context.Context) bool { return false }
	t.Cleanup(func() { keychainOpen = old })
	sess := &session{dir: t.TempDir(), SignedIn: true}
	r, err := st.loadSubtitles(context.Background(), sess, &Video{ID: "BV1xx411c7mD", Part: 1}, "")
	if err != nil || r.Subtitles.Status != "unavailable" || r.Subtitles.Message != keychainLocked.Message {
		t.Fatal(r, err)
	}
	stopped, cancel := context.WithCancel(context.Background())
	keychainOpen = func(context.Context) bool { cancel(); return false }
	if _, err := st.loadSubtitles(stopped, sess, &Video{ID: "BV1xx411c7mD", Part: 1}, ""); !errors.Is(err, context.Canceled) {
		t.Fatal("interrupt was reported as a locked keychain", err)
	}
	if left, _ := os.ReadDir(sess.dir); len(left) != 0 {
		t.Fatal("Chrome or session state was touched", left)
	}
	if err := run(context.Background(), []string{"login"}, io.Discard); code(err) != "keychain_locked" {
		t.Fatal(err)
	}
}
