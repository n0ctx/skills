package main

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestExpiredRemoteLogin(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("isolated Chrome fixture")
	}
	isolate(t)
	t.Setenv("XHS_FIXTURE_EXPIRE", "1")
	old := withPage
	defer func() { withPage = old }()
	withPage = fixturePage
	var out bytes.Buffer
	e := run(context.Background(), []string{"login", "--headless"}, &out)
	if f, ok := e.(failure); !ok || f.Code != "qr_expired" {
		t.Fatal(e)
	}
	base, _ := os.UserConfigDir()
	files, _ := filepath.Glob(filepath.Join(base, "xhs", "auth", "profile-*", "login.png"))
	if len(files) != 0 {
		t.Fatal("expired QR retained")
	}
}
func TestRemoteLogin(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("isolated Chrome fixture")
	}
	isolate(t)
	old := withPage
	defer func() { withPage = old }()
	withPage = fixturePage
	base, _ := os.UserConfigDir()
	var path string
	done := make(chan error, 1)
	var out bytes.Buffer
	go func() { done <- run(context.Background(), []string{"login", "--headless"}, &out) }()
	var found bool
	tick := time.NewTicker(40 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case e := <-done:
			if e != nil || !found || !bytes.Contains(out.Bytes(), []byte(`"health":"verified"`)) {
				t.Fatal("headless login", e, found, out.String())
			}
			if _, e = os.Stat(path); !os.IsNotExist(e) {
				t.Fatal("QR retained")
			}
			return
		case <-tick.C:
			if found {
				continue
			}
			paths, _ := filepath.Glob(filepath.Join(base, "xhs", "auth", "profile-*", "login.png"))
			if len(paths) != 1 {
				continue
			}
			path = paths[0]
			if b, e := os.ReadFile(path); e == nil {
				im, e := png.Decode(bytes.NewReader(b))
				if e != nil {
					t.Error(e)
					continue
				}
				st, e := os.Stat(path)
				if e == nil && runtime.GOOS != "windows" && st.Mode().Perm() != 0600 {
					t.Error(st.Mode())
				}
				white, _, _, _ := im.At(0, 0).RGBA()
				black, _, _, _ := im.At(80, 80).RGBA()
				found = im.Bounds().Dx() == 672 && white == 65535 && black == 0
			}
		}
	}
}
