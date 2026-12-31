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
	"testing"
	"time"
)

func TestFailedVerificationPause(t *testing.T) {
	for _, failure := range []error{context.Canceled, context.DeadlineExceeded, throttle{time.Now().Add(time.Minute)}, webFailure} {
		saved(t)
		ctx := context.Background()
		c, _ := trafficDir()
		if err := withTraffic(ctx, false, func() error { return challenge }); !errors.Is(err, challenge) {
			t.Fatal(err)
		}
		prev, _ := c.traffic()
		old := withPage
		withPage = func(context.Context, string, pageMode, func(context.Context) error) error { return failure }
		err := run(ctx, []string{"login", "--verify"}, io.Discard)
		withPage = old
		got, e := c.traffic()
		if !errors.Is(err, failure) || e != nil || got.Until.Before(prev.Until) {
			t.Errorf("%v shortened verification: %v => %v (%v, %v)", failure, prev, got, err, e)
		}
	}
}

func TestVerifyStorageRefusal(t *testing.T) {
	s := saved(t)
	old := withPage
	defer func() { withPage = old }()
	withPage = func(context.Context, string, pageMode, func(context.Context) error) error {
		p := s.root.path("current")
		if os.Remove(p) != nil || os.Mkdir(p, 0700) != nil {
			t.Fatal("inject storage failure")
		}
		return restriction("300012")
	}
	err := run(context.Background(), []string{"login", "--verify"}, io.Discard)
	c, _ := trafficDir()
	got, e := c.traffic()
	if !errors.Is(err, stateFailure) || !errors.Is(err, restricted) || e != nil || got.SiteCode != "300012" {
		t.Fatalf("lost refusal: %v; %v %v", err, got, e)
	}
}

func TestBatchShortRefusal(t *testing.T) {
	s := saved(t)
	c := cache(s.home().path("notes"))
	if err := os.MkdirAll(string(c), 0700); err != nil {
		t.Fatal(err)
	}
	const share = "https://xhslink.cn/o/example"
	for _, raw := range []string{share, full} {
		u, e := input(raw)
		if e != nil {
			t.Fatal(e)
		}
		c.store(Note{ID: id}, u, u)
		if raw == share {
			at := time.Now().Add(-time.Hour)
			if err := os.Chtimes(c.key(u), at, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	calls := 0
	mock(t, func(*http.Request) (int, string, string) { calls++; return 429, "", "" })
	var out bytes.Buffer
	err := run(context.Background(), []string{"batch", share, full}, &out)
	if !errors.Is(err, limited) || out.Len() != 0 || calls != 1 {
		t.Fatalf("want one request and no output: %d %v %s", calls, err, out.String())
	}
}

func TestLiteralFrameDirectory(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("requires FFmpeg")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "%02d")
	for _, d := range []string{dir, filepath.Join(root, "01")} {
		if e := os.Mkdir(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	video := filepath.Join(root, "video.mp4")
	if e := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=size=32x32:duration=1", "-c:v", "mpeg4", video).Run(); e != nil {
		t.Fatal(e)
	}
	files, err := derive(context.Background(), video, dir, options{frames: 2})
	entries, _ := os.ReadDir(filepath.Join(root, "01"))
	if err != nil || len(files) != 2 || len(entries) != 0 {
		t.Fatalf("literal directory: files %v err %v sibling %v", files, err, entries)
	}
}
