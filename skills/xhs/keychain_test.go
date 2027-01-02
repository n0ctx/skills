package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/chromedp/chromedp"
)

func TestLockedKeychain(t *testing.T) {
	s := saved(t)
	dir := t.TempDir()
	started := filepath.Join(dir, "started")
	browser := filepath.Join(dir, "chrome")
	if err := os.WriteFile(browser, []byte("#!/bin/sh\n: > '"+started+"'\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	oldPage, oldKeychain := withPage, keychainOpen
	defer func() { withPage, keychainOpen = oldPage, oldKeychain }()
	withPage = chrome{chromedp.ExecPath(browser)}.open
	keychainOpen = func(context.Context) bool { return false }
	before, err := os.ReadFile(s.root.path("current"))
	if err != nil {
		t.Fatal(err)
	}
	newLoginTrace(s.root, windowLogin, false).finish(challenge)
	trace, err := os.ReadFile(s.root.path(traceFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"login"}, {"login", "--headless"}, {"login", "--verify"}, {"status", "--check"},
		{"search", "杭州"}, {signed, "--refresh"}, {"batch", signed, signed}} {
		var f failure
		if err := run(context.Background(), args, io.Discard); !errors.As(err, &f) || f != keychainLocked {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, err := os.Stat(started); err == nil {
		t.Error("Chrome started with a locked keychain")
	}
	if after, err := os.ReadFile(s.root.path("current")); err != nil || string(after) != string(before) {
		t.Errorf("session record changed: %s, %v", after, err)
	}
	if after, err := os.ReadFile(s.root.path(traceFile)); err != nil || string(after) != string(trace) {
		t.Error("previous login trace was replaced", err)
	}
	newLoginTrace(s.root, windowLogin, false).finish(keychainLocked) // locked between the two checks
	if err := run(context.Background(), []string{"login", "--diagnostics"}, io.Discard); err != nil {
		t.Error(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	keychainOpen = func(context.Context) bool { cancel(); return false }
	if err := withPage(ctx, s.profile(), backgroundPage, nil); !errors.Is(err, context.Canceled) {
		t.Error("interrupt reported as a locked keychain", err)
	}
}
