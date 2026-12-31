package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const signed = full + "?xsec_token=aa%3D"
const payload = `window.__INITIAL_STATE__={"noteData":{"data":{"noteData":{"noteId":"` + id + `","desc":"caption","imageList":[{"url":"https://v.xhscdn.com/test"}]}}}}`

var homeVars = []string{"HOME", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "AppData", "LocalAppData", "USERPROFILE"}

func isolate(t *testing.T) string {
	dir := t.TempDir()
	for _, k := range homeVars {
		t.Setenv(k, dir)
	}
	base, e := os.UserCacheDir()
	if e != nil {
		t.Fatal(e)
	}
	return filepath.Join(base, "xhs", "v2")
}
func TestCollapse(t *testing.T) {
	isolate(t)
	var calls atomic.Int32
	mock(t, func(r *http.Request) (int, string, string) {
		calls.Add(1)
		time.Sleep(25 * time.Millisecond)
		if short(r.URL) {
			return 302, signed, ""
		}
		return 200, "", payload
	})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := run(context.Background(), []string{"https://xhslink.cn/o/example"}, io.Discard); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if e := run(context.Background(), []string{strings.Replace(signed, "/explore/", "/discovery/item/", 1) + "&xsec_source=app_share"}, io.Discard); e != nil {
		t.Fatal(e)
	}
	if calls.Load() != 2 {
		t.Fatalf("got %d HTTP calls, want 2", calls.Load())
	}
}
func TestColdWall(t *testing.T) {
	isolate(t)
	calls := 0
	mock(t, func(r *http.Request) (int, string, string) {
		calls++
		return 302, "https://www.xiaohongshu.com/login?redirectPath=secret", ""
	})
	for _, link := range []string{signed, signed + "&a=1"} {
		e := run(context.Background(), []string{link, "--refresh"}, io.Discard)
		if e == nil || strings.Contains(e.Error(), "secret") {
			t.Fatal(e)
		}
	}
	if calls != 1 {
		t.Fatal("requests after explicit login redirect", calls)
	}
}
func TestSeparateShell(t *testing.T) {
	isolate(t)
	calls := 0
	mock(t, func(r *http.Request) (int, string, string) {
		calls++
		if calls == 1 {
			return 200, "", `window.__INITIAL_STATE__={"noteData":{"data":{}}}`
		}
		if calls == 2 {
			return 302, "https://www.xiaohongshu.com/login", ""
		}
		return 200, "", payload
	})
	e := run(context.Background(), []string{signed}, io.Discard)
	if e == nil || !strings.Contains(e.Error(), "empty") {
		t.Fatal(e)
	}
	if e = run(context.Background(), []string{full + "?xsec_token=other"}, io.Discard); e != nil {
		t.Fatal(e)
	}
}
func TestSameShellIsNotSiteWide(t *testing.T) {
	isolate(t)
	var calls int
	mock(t, func(r *http.Request) (int, string, string) {
		calls++
		if strings.Contains(r.URL.Path, id) {
			if r.UserAgent() == mobile {
				return 200, "", "empty"
			}
			return 302, "/login", ""
		}
		return 200, "", strings.ReplaceAll(payload, id, strings.Repeat("f", 24))
	})
	for i := 0; i < 2; i++ {
		if run(context.Background(), []string{signed}, io.Discard) == nil {
			t.Fatal("got note")
		}
	}
	if e := run(context.Background(), []string{strings.Replace(signed, id, strings.Repeat("f", 24), 1)}, io.Discard); e != nil || calls != 3 {
		t.Fatal(e, calls)
	}
}
func TestSharedRefresh(t *testing.T) {
	isolate(t)
	calls := 0
	mock(t, func(r *http.Request) (int, string, string) {
		calls++
		if short(r.URL) {
			return 302, signed, ""
		}
		if calls > 2 {
			return 200, "", strings.Replace(payload, "caption", "new text", 1)
		}
		return 200, "", payload
	})
	for _, a := range [][]string{{"https://xhslink.com/o/foo"}, {signed, "--refresh"}, {"https://xhslink.com/o/foo"}} {
		var b bytes.Buffer
		if e := run(context.Background(), a, &b); e != nil {
			t.Fatal(e)
		}
		if calls >= 3 && !strings.Contains(b.String(), "new text") {
			t.Fatal(b.String())
		}
	}
	if calls != 3 {
		t.Fatal(calls)
	}
}
func TestAliasSpacing(t *testing.T) {
	isolate(t)
	var times []time.Time
	mock(t, func(r *http.Request) (int, string, string) {
		if short(r.URL) {
			times = append(times, time.Now())
			return 302, signed, ""
		}
		return 200, "", payload
	})
	for _, u := range []string{signed, "https://xhslink.com/o/one", "https://xhslink.com/o/two"} {
		if e := run(context.Background(), []string{u}, io.Discard); e != nil {
			t.Fatal(e)
		}
	}
	if len(times) != 2 || times[1].Sub(times[0]) < time.Second {
		t.Fatal(times)
	}
}
func TestBrokenState(t *testing.T) {
	dir := isolate(t)
	if e := os.MkdirAll(filepath.Join(dir, "web-state"), 0700); e != nil {
		t.Fatal(e)
	}
	mock(t, func(*http.Request) (int, string, string) { t.Fatal("uncoordinated request"); return 0, "", "" })
	if e := run(context.Background(), []string{signed}, io.Discard); e == nil {
		t.Fatal("missing error")
	}
}
func TestLockOwner(t *testing.T) {
	dir := isolate(t)
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	release, e := cache(dir).lock(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	old := time.Now().Add(-time.Hour)
	if e = os.Chtimes(filepath.Join(dir, "lookup.lock"), old, old); e != nil && runtime.GOOS != "windows" {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if release2, e := cache(dir).lock(ctx); e == nil {
		release2()
		t.Fatal("stole active lock")
	}
}
func TestCooldownSignals(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	var g gate
	g.observe(shell, now, "a", "one")
	g.observe(shell, now.Add(10*time.Second), "b", "two")
	if !g.Pause.Equal(now.Add(70 * time.Second)) {
		t.Fatal(g)
	}
	until := now.Add(10 * time.Minute)
	if !retryTime(until.Format(http.TimeFormat)).Equal(until) {
		t.Fatal("HTTP-date not preserved")
	}
	if left := time.Until(retryTime("90")); left < 89*time.Second || left > 90*time.Second {
		t.Fatal(left)
	}
}
func TestStaleBoundaries(t *testing.T) {
	dir := isolate(t)
	c := cache(dir)
	u, _ := input(signed)
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	c.store(Note{ID: id, Text: "old"}, u, u)
	unsigned, _ := input(full)
	if n, _ := c.load(unsigned); n.ID != "" {
		t.Fatal("signed data exposed to unsigned lookup")
	}
	old := time.Now().Add(-25 * time.Hour)
	if e := os.Chtimes(c.key(u), old, old); e != nil {
		t.Fatal(e)
	}
	if n, _ := c.load(u); n.ID != "" {
		t.Fatal("expired cache served")
	}
}
func TestStale(t *testing.T) {
	dir := isolate(t)
	calls := 0
	mock(t, func(r *http.Request) (int, string, string) {
		calls++
		if calls == 1 {
			return 200, "", payload
		}
		return 429, "", ""
	})
	call := func(flags ...string) (string, error) {
		var b bytes.Buffer
		e := run(context.Background(), append([]string{signed}, flags...), &b)
		return b.String(), e
	}
	if _, e := call(); e != nil {
		t.Fatal(e)
	}
	paths, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	old := time.Now().Add(-time.Hour)
	for _, p := range paths {
		if e := os.Chtimes(p, old, old); e != nil {
			t.Fatal(e)
		}
	}
	for _, f := range []string{"--urls", "--md"} {
		s, e := call(f)
		if e != nil || !strings.Contains(s, "caption") || !strings.Contains(strings.ToLower(s), "stale") {
			t.Errorf("%s %v", s, e)
		}
	}
	if _, e := call("--refresh"); e == nil {
		t.Fatal("refresh served stale")
	}
	if calls != 2 {
		t.Fatal("ignored cooldown", calls)
	}
}
