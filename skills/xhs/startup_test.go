//go:build darwin || linux

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestStuckStartup(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "chrome")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec /bin/sleep 60\n"), 0700); err != nil {
		t.Fatal(err)
	}
	b := chrome{chromedp.ExecPath(script)}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	started, err := b.launch(ctx, filepath.Join(dir, "browser"), backgroundPage, 150*time.Millisecond)
	if started != nil || err != startupFailure || ctx.Err() != nil {
		t.Fatalf("started=%t err=%v parent=%v", started != nil, err, ctx.Err())
	}
}

func TestStartupCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	attempts := 0
	browser := chrome{chromedp.ExecPath("/usr/bin/false"), chromedp.ModifyCmdFunc(func(cmd *exec.Cmd) {
		attempts++
		if attempts == 2 {
			cancel()
		}
	})}
	err := browser.open(ctx, t.TempDir(), backgroundPage, func(context.Context) error { t.Fatal("unexpected page action"); return nil })
	if !errors.Is(err, context.Canceled) || attempts != 2 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}

// Simulate a local loader crash before Chrome can expose a debugging port.
// Never navigate, even on the successful launch.
func TestChromeStartup(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	for _, permanent := range []bool{false, true} {
		attempts, actions := 0, 0
		dir := t.TempDir()
		failed := filepath.Join(dir, "failed-launch")
		if err := os.WriteFile(failed, []byte("#!/bin/sh\necho 'private loader detail' >&2\nexit 1\n"), 0700); err != nil {
			t.Fatal(err)
		}
		browser := chrome{chromedp.Flag("use-mock-keychain", true), chromedp.Flag("password-store", "basic"), chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND"), chromedp.Flag("no-proxy-server", true), chromedp.ModifyCmdFunc(func(cmd *exec.Cmd) {
			attempts++
			if permanent || attempts == 1 {
				cmd.Path = failed
			}
		})}
		err := browser.open(context.Background(), filepath.Join(dir, "profile"), backgroundPage, func(context.Context) error { actions++; return challenge })
		if attempts != 2 || permanent && (actions != 0 || err == nil || err.Error() != "cannot start dedicated Chrome or Chromium; install a supported browser or close the xhs window") || !permanent && (actions != 1 || !errors.Is(err, challenge)) {
			t.Errorf("permanent=%t: launches=%d actions=%d err=%v", permanent, attempts, actions, err)
		}
	}
}
