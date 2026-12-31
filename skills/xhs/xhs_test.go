package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const id = "1234567890abcdef12345678"
const full = "https://www.xiaohongshu.com/explore/" + id

func TestPublicState(t *testing.T) {
	raw := `{"noteId":"` + id + `","desc":"undefined } \"new Set([])\"","user":{"nickName":"A"},"imageList":[{"fileId":"spectrum/abcdefgh","stream":{"h264":[{"masterUrl":"http://v.xhscdn.com/v.mp4"}]}}]}`
	for _, s := range []string{
		`window.__INITIAL_STATE__={"note":{"noteDetailMap":{"x":{"note":{"noteId":"other","title":"bad"}},"` + id + `":{"note":` + raw + `}}},"x":new Set(["a"]), "y":undefined};window.next=1`,
		`window.__INITIAL_STATE__ = {"noteData":{"data":{"note":` + raw + `}}}`,
		`window.__SETUP_SERVER_STATE__={"LAUNCHER_SSR_STORE_PAGE_DATA":{"noteData":` + raw + `}}`,
	} {
		n := parsePage(s, id)
		if n.Author != "A" || n.Text != `undefined } "new Set([])"` || len(n.Images) != 1 {
			t.Errorf("bad extraction %+v", n)
			continue
		}
		b, _ := json.Marshal(project(n, nil, false))
		if strings.Contains(string(b), "https") || !strings.Contains(string(b), `"live_photos":1`) {
			t.Error(string(b))
		}
	}
	if parsePage(`window.__INITIAL_STATE__={"note":{"noteDetailMap":{"other":{"note":{"title":"wrong","noteId":"other"}}}}}`, id).ID != "" {
		t.Fatal("read recommendation")
	}
}
func TestStreamOrder(t *testing.T) {
	n := parsePage(`window.__INITIAL_STATE__={"noteData":{"data":{"noteData":{"noteId":"`+id+`","type":"video","title":"v","video":{"consumer":{"originVideoKey":"spectrum/abcdefgh"},"media":{"stream":{"av1":[{"width":4000,"height":2000,"masterUrl":"http://v.xhscdn.com/v.m3u8"}],"h264":[{"width":720,"height":1280,"masterUrl":"http://v.xhscdn.com/a"},{"width":1920,"height":1080,"masterUrl":"http://v.xhscdn.com/b","backupUrls":["//v.xhscdn.com/c"]}]}}}}}}}`, id)
	if s := n.Video.Sources; len(s) != 4 || s[0].Quality != "original" || s[1].URL != "https://v.xhscdn.com/b" || s[2].URL != "https://v.xhscdn.com/c" {
		t.Fatal(s)
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func mock(t *testing.T, f func(*http.Request) (int, string, string)) {
	old := client.Transport
	t.Cleanup(func() { client.Transport = old })
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Cookie") != "" {
			t.Fatal("unexpected cookie")
		}
		code, loc, s := f(r)
		h := http.Header{}
		if loc != "" {
			h.Set("Location", loc)
		}
		return &http.Response{StatusCode: code, ContentLength: -1, Header: h, Body: io.NopCloser(strings.NewReader(s)), Request: r}, nil
	})
}
func TestShareAndFallback(t *testing.T) {
	calls := 0
	mock(t, func(r *http.Request) (int, string, string) {
		calls++
		switch calls {
		case 1:
			return 200, "", `<a href="` + full + `?a=b&amp;xsec_token=z%3D">Found</a>`
		case 2:
			return 503, "", ""
		case 3:
			return 302, "https://www.xiaohongshu.com/404/sec_no", ""
		}
		if r.URL.Query().Get("xsec_token") != "z=" || r.UserAgent() != desktop {
			t.Fatal("token or UA")
		}
		return 200, "", `<meta content="text &amp; more" property="og:description"><meta property="og:image" content="//v.xhscdn.com/p">`
	})
	u, e := input("分享 http://xhslink.cn/o/abcdef，复制")
	if e != nil {
		t.Fatal(e)
	}
	n, e := fetch(context.Background(), u)
	if e != nil || calls != 4 || !n.Preview || n.Text != "text & more" {
		t.Fatal(n, e, calls)
	}
}
func TestDownloadFallback(t *testing.T) {
	var a Asset
	for _, v := range []string{"http://v.xhscdn.com/a", "//v.xhscdn.com/b", "https://v.xhscdn.com/c", "https://v.xhscdn.com/d"} {
		a.add(v, "page")
	}
	mock(t, func(r *http.Request) (int, string, string) {
		switch r.URL.Path {
		case "/a":
			return 302, "http://localhost:1234/private", ""
		case "/b":
			return 200, "", "<html>blocked</html>"
		case "/d":
			return 200, "", testPNG(t)
		case "/c":
			return 200, "", "\x89PNG\r\n\x1a\n" + strings.Repeat("a", 512)
		}
		t.Fatal("unsafe redirect")
		return 0, "", ""
	})
	dir := t.TempDir()
	f, e := (options{maxMiB: 1}).downloadMedia(context.Background(), a, filepath.Join(dir, "img"), false)
	b, _ := os.ReadFile(f.Path)
	if e != nil || !strings.HasSuffix(f.Path, ".png") || string(b) != testPNG(t) {
		t.Fatal(f, e)
	}
	_, e = save(context.Background(), Note{ID: id, Images: []Asset{a, {}}}, options{out: dir, maxMiB: 1})
	entries, _ := os.ReadDir(dir)
	if e == nil || len(entries) != 1 {
		t.Fatal("partial media retained")
	}
}
func testPNG(t *testing.T) string {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.String()
}
func TestIdentity(t *testing.T) {
	if n := parsePage(`window.__INITIAL_STATE__={"noteData":{"data":{"noteData":{"title":"other","user":{"userId":"foo"}}}}}`, id); n.ID != "" {
		t.Fatal(n)
	}
	if n := parsePage(`window.__INITIAL_STATE__={"note":{"noteDetailMap":{"`+id+`":{"note":{"title":"yes"}}}}}`, id); n.Title != "yes" {
		t.Fatal(n)
	}
}
func TestExpired(t *testing.T) {
	dir := t.TempDir()
	for _, k := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, dir)
	}
	count := 0
	mock(t, func(r *http.Request) (int, string, string) {
		switch r.URL.Path {
		case "/old":
			return 403, "", ""
		case "/backup":
			return 404, "", ""
		case "/new":
			return 200, "", testPNG(t)
		}
		count++
		v := "old"
		if count > 1 {
			v = "new"
		}
		return 200, "", `window.__INITIAL_STATE__={"noteData":{"data":{"noteData":{"noteId":"` + id + `","imageList":[{"url":"https://v.xhscdn.com/` + v + `","urlPre":"https://v.xhscdn.com/backup"}]}}}}`
	})
	for _, args := range [][]string{{full}, {full, "--download", "--out", dir}} {
		if e := run(context.Background(), args, io.Discard); e != nil {
			t.Fatal(e)
		}
	}
	if count != 2 {
		t.Fatal(count)
	}
}
func TestThrottle(t *testing.T) {
	calls := 0
	mock(t, func(*http.Request) (int, string, string) { calls++; return 429, "", "" })
	u, _ := input(full)
	if _, e := fetch(context.Background(), u); !errors.Is(e, limited) || calls != 1 {
		t.Fatal(e, calls)
	}
}
func TestCandidateFailures(t *testing.T) {
	old := client.Transport
	t.Cleanup(func() { client.Transport = old })
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		code := 200
		data := testPNG(t)
		size := int64(-1)
		switch r.URL.Path {
		case "/expired":
			code = 410
		case "/large":
			size = 3 << 20
		case "/missing":
			code = 404
		case "/short":
			size = int64(len(data) + 100)
		}
		return &http.Response{Request: r, StatusCode: code, ContentLength: size, Body: io.NopCloser(strings.NewReader(data))}, nil
	})
	for paths, want := range map[string]error{"large expired missing": expired, "expired large": expired, "large": tooLarge, "short valid": nil} {
		var a Asset
		for _, p := range strings.Fields(paths) {
			a.add("https://v.xhscdn.com/"+p, p)
		}
		f, e := (options{maxMiB: 1}).downloadMedia(context.Background(), a, filepath.Join(t.TempDir(), "img"), false)
		if !errors.Is(e, want) || e == nil && f.Quality != "valid" {
			t.Error(paths, e, f.Quality)
		}
	}
}
func TestLiveTrailer(t *testing.T) {
	mp4 := "\x00\x00\x00\x0cftypisom\x00\x00\x00\x0cmoovabcd\x00\x00\x00\x0cmdatdata"
	dir := t.TempDir()
	p := filepath.Join(dir, "image.jpg")
	if err := os.WriteFile(p, []byte("fake-image\xff\xd9"+mp4+"v3_f31_n            0:5000              LIVE_56             "), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "live.mp4")
	if !saveMotion(p, out) {
		t.Fatal("motion missing")
	}
	if b, _ := os.ReadFile(out); string(b) != mp4 {
		t.Fatal("bad motion boundaries")
	}
}
func TestLiveShare(t *testing.T) {
	raw := os.Getenv("XHS_TEST_URL")
	if raw == "" {
		t.Skip("set XHS_TEST_URL to a known public share")
	}
	u, e := input(raw)
	if e != nil {
		t.Fatal(e)
	}
	n, e := fetch(context.Background(), u)
	if e != nil {
		t.Fatal(e)
	}
	if n.Preview || n.Author == "" || n.Text == "" && n.Title == "" {
		t.Fatal("missing public note fields")
	}
	for _, v := range project(n, nil, true).URLs {
		if v == "" {
			t.Fatal("missing media URL")
		}
	}
	if len(n.Images) == 0 && len(n.Video.Sources) == 0 {
		t.Fatal("no media")
	}
}
