package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownMissingFields(t *testing.T) {
	isolate(t)
	mock(t, func(*http.Request) (int, string, string) { return 200, "", payload })
	var out bytes.Buffer
	if e := run(context.Background(), []string{signed, "--md"}, &out); e != nil {
		t.Fatal(e)
	}
	if strings.HasPrefix(out.String(), "# ") || strings.Contains(out.String(), "\n · ") || !strings.Contains(out.String(), " · 1 image\n") || !strings.Contains(out.String(), "caption") {
		t.Errorf("broken heading, author or count: %q", out.String())
	}
	if e := run(context.Background(), []string{signed, "--md"}, brokenOutput{}); !errors.Is(e, io.ErrClosedPipe) {
		t.Errorf("missing write error: %v", e)
	}
}

type brokenOutput struct{}

func (brokenOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestRecommendationDoesNotHideNote(t *testing.T) {
	good := `"note":{"noteId":"` + id + `","desc":"right","imageList":[{"url":"https://v.xhscdn.com/a"}]}`
	bad := `"note":{"noteId":"bbbbbbbbbbbbbbbbbbbbbbbb","desc":"wrong","imageList":{}}`
	for _, entries := range []string{`"other":{` + bad + `},"` + id + `":{` + good + `}`, `"` + id + `":{` + good + `},"other":{` + bad + `}`} {
		n := parsePage(`window.__INITIAL_STATE__={"note":{"noteDetailMap":{`+entries+`}}}`, id)
		if n.Text != "right" || n.Preview {
			t.Errorf("unrelated card erased note: %+v", n)
		}
	}
}

func TestShortPathDoesNotAliasSignedNote(t *testing.T) {
	isolate(t)
	calls := 0
	mock(t, func(r *http.Request) (int, string, string) {
		calls++
		if short(r.URL) {
			return 302, site + "/captcha", ""
		}
		return 200, "", payload
	})
	if err := run(context.Background(), []string{signed}, io.Discard); err != nil {
		t.Fatal(err)
	}
	mimic := strings.Replace(signed, site, "https://xhslink.cn", 1)
	if err := run(context.Background(), []string{mimic}, io.Discard); !errors.Is(err, challenge) || calls != 2 {
		t.Fatalf("short link skipped resolution: calls=%d err=%v", calls, err)
	}
}

func TestUnrelatedHosts(t *testing.T) {
	for _, u := range []string{"https://notxiaohongshu.com/explore/" + id, "notxhslink.com/o/abcd", "https://not.xiaohongshu.com/explore/" + id} {
		if v, err := input(u); err == nil {
			t.Errorf("accepted %s as %v", u, v)
		}
	}
}
func TestEmbeddedFailure(t *testing.T) {
	mock(t, func(*http.Request) (int, string, string) { return 410, "", "" })
	n := Note{ID: id, Type: "image", Images: []Asset{picture(imageData{FileID: "notes_pre_post/abcdefgh"})}}
	if _, err := save(context.Background(), n, options{live: true, maxMiB: 1, out: t.TempDir()}); !errors.Is(err, expired) {
		t.Fatalf("lost refresh signal: %v", err)
	}
}

func TestImageOnlyLiveTrailer(t *testing.T) {
	mp4 := "\x00\x00\x00\x0cftypisom\x00\x00\x00\x0cmoovabcd\x00\x00\x00\x0cmdatdata"
	still := "\xff\xd8\xff" + "pixels\xff\xd9" + mp4 + "v3_f31_n            0:5000              LIVE_56             "
	mock(t, func(*http.Request) (int, string, string) { return 200, "", still })
	n := Note{ID: id, Type: "image", Images: []Asset{picture(imageData{FileID: "notes_pre_post/abcdefgh"})}}
	for _, keep := range []bool{false, true} {
		out := t.TempDir()
		files, e := save(context.Background(), n, options{live: true, download: keep, maxMiB: 1, out: out})
		if e != nil || len(files) == 0 {
			t.Errorf("keep=%v: %v", keep, e)
			continue
		}
		if r := project(n, files, true); r.LiveCount != 1 {
			t.Errorf("saved a clip but counted %d", r.LiveCount)
		}
		path := files[len(files)-1].Path
		got, err := os.ReadFile(path)
		entries, _ := os.ReadDir(filepath.Dir(path))
		want := 1
		if keep {
			want = 2
		}
		if err != nil || string(got) != mp4 || len(entries) != want {
			t.Errorf("wrong motion or retained files: %v %v", files, err)
		}
	}
}

func TestLongerAudio(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("requires FFmpeg")
	}
	dir := t.TempDir()
	video := filepath.Join(dir, "tail.mp4")
	if out, e := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=size=64x64:rate=10:duration=1", "-f", "lavfi", "-i", "anullsrc=duration=2", "-c:v", "mpeg4", "-c:a", "aac", video).CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	if f, e := derive(context.Background(), video, dir, options{frames: 2}); e != nil || len(f) != 2 {
		t.Fatalf("audio tail is not video: %v %v", f, e)
	}
}
