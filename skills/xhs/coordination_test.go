package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/chromedp/cdproto/network"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func resetTraffic(t *testing.T) {
	t.Helper()
	c, err := trafficDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(c.path("state")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

// Independent fixture scenarios use the same disposable login. Simulate
// the end of a pause only after verifying the next process stayed offline.
func (c cli) endPause(code string) {
	c.t.Helper()
	c.call("local", code, signed, "--anonymous", "--refresh")
	c.call("reset", "", "status")
}

func TestMediaStopAcrossCommands(t *testing.T) {
	for _, code := range []int{429, 403, 461} {
		isolate(t)
		calls := 0
		mock(t, func(r *http.Request) (int, string, string) {
			calls++
			if strings.HasSuffix(r.URL.Host, "xhscdn.com") {
				return code, "", ""
			}
			return 200, "", payload
		})
		for _, args := range [][]string{{signed}, {signed, "--download", "--out", t.TempDir()}, {signed, "--refresh", "--anonymous"}} {
			_ = run(context.Background(), args, io.Discard)
		}
		if calls != 2 {
			t.Errorf("HTTP %d: %d requests, want 2", code, calls)
		}
	}
}

func TestConcurrentRefresh(t *testing.T) {
	isolate(t)
	var calls atomic.Int32
	mock(t, func(*http.Request) (int, string, string) {
		calls.Add(1)
		time.Sleep(150 * time.Millisecond)
		return 200, "", payload
	})
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := run(context.Background(), []string{signed, "--refresh"}, io.Discard); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Errorf("%d requests, want 1", calls.Load())
	}
}

func TestSearchReuseProcess(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome replay")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	first := c.call("browser:filters", "", "search", "咖啡 + 茶", "--sort", "latest", "--type", "image", "--limit", "2")
	again := c.call("cache", "", "search", "咖啡 + 茶", "--sort", "latest", "--type", "image", "--limit", "2")
	if !bytes.Equal(first, again) {
		t.Fatal("search result changed")
	}
	c.call("browser:empty", "", "search", "empty")
	c.call("cache", "", "search", "empty")
}

func TestBrowserRetryHeaders(t *testing.T) {
	for _, raw := range []string{site + "/api/sns/web/v1/search/notes", site + "/api/sns/web/v2/user/me?x=1"} {
		for _, status := range []int64{429, 503} {
			w := make(responseWatch)
			w.stop(&network.EventRequestWillBeSent{RequestID: "a", Request: &network.Request{URL: raw}})
			err := w.stop(&network.EventResponseReceivedExtraInfo{RequestID: "a", StatusCode: status, Headers: network.Headers{"rEtRy-after": " 3600 "}})
			var th throttle
			if !errors.As(err, &th) || time.Until(th.until) < 59*time.Minute {
				t.Fatalf("missing Retry-After: %v", err)
			}
		}
	}
}

func TestBrowserServerDelay(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome replay")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	c.call("browser:service-busy", "rate limited", "search", "咖啡 + 茶")
	var v struct {
		Traffic trafficState
		Health  string
	}
	if json.Unmarshal(c.call("local", "", "status"), &v) != nil || v.Health != "verified" || v.Traffic.Outcome != "limited" || time.Until(v.Traffic.Until) < 59*time.Minute {
		t.Fatal(v)
	}
	c.call("local", "rate limited", "status", "--check")
	c.call("local", "rate limited", "login", "--verify")
	c.call("local", "rate limited", signed, "--anonymous")
}

func TestFailedPublication(t *testing.T) {
	isolate(t)
	c, _ := trafficDir()
	path := c.path("state")
	err := withTraffic(context.Background(), false, func() error {
		// Make the final atomic rename fail, without touching any real home.
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		return restricted
	})
	if !errors.Is(err, trafficFailure) || !errors.Is(err, restricted) {
		t.Fatal(err)
	}
	if err := withTraffic(context.Background(), false, func() error { t.Fatal("repeated after failed write"); return nil }); err != trafficFailure {
		t.Fatal(err)
	}
}

func TestProcessRefresh(t *testing.T) {
	c := newCLI(t)
	var workers []*exec.Cmd
	for range 5 {
		cmd := c.command("count", searchURL, "--refresh")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		workers = append(workers, cmd)
	}
	for _, cmd := range workers {
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(c.dir, "attempts"))
	if err != nil || string(b) != "1" {
		t.Fatalf("requests: %d, error %v", len(b), err)
	}
}

func TestRetryAcrossProcesses(t *testing.T) {
	c := newCLI(t)
	c.call("retry", "rate limited", searchURL)
	var v struct{ Traffic trafficState }
	if json.Unmarshal(c.call("local", "", "status"), &v) != nil || v.Traffic.Outcome != "limited" || time.Until(v.Traffic.Until) < 59*time.Minute {
		t.Fatal(v)
	}
	c.call("local", "rate limited", "login")
	c.call("local", "rate limited", signed, "--anonymous", "--refresh")
}

func TestSearchSnapshotExpiry(t *testing.T) {
	s := saved(t)
	path := s.home().path("last-search")
	q := query{limit: 1}
	now := time.Now()
	for _, tc := range []struct {
		age time.Duration
		ok  bool
	}{{time.Second, true}, {-time.Hour, false}, {31 * time.Second, false}} {
		if err := s.home().write(path, searchSnapshot{"k", now.Add(-tc.age), results{Items: []hit{}}}); err != nil {
			t.Fatal(err)
		}
		if _, ok := s.cachedSearch(context.Background(), path, "k", q); ok != tc.ok {
			t.Fatal(tc)
		}
		if _, ok := s.cachedSearch(context.Background(), path, "different", q); ok {
			t.Fatal("cross-query reuse")
		}
	}
}

func TestKilledOperation(t *testing.T) {
	c := newCLI(t)
	cmd := c.command("hang", signed)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(c.dir, "attempt")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("request not reached")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	for range 2 {
		c.call("local", "interrupted_request", signed)
	}
	c.call("reset", "", "status")
	c.call("fallback", "", signed)
	c.call("cache", "", signed)
}

func TestLateRecoveryAndStorageFailure(t *testing.T) {
	isolate(t)
	c, _ := trafficDir()
	if privateDir(string(c)) != nil {
		t.Fatal("storage")
	}
	path := c.path("state")
	if c.write(path, trafficState{Outcome: "active", Until: time.Now().Add(-time.Hour)}) != nil {
		t.Fatal("seed")
	}
	never := func() error { t.Fatal("unexpected request"); return nil }
	if err := withTraffic(context.Background(), false, never); err == nil {
		t.Fatal("missing interruption")
	}
	s, err := c.traffic()
	if err != nil || s.Outcome != "interrupted" || time.Until(s.Until) < 119*time.Second {
		t.Fatal(s, err)
	}
	if c.write(path, trafficState{Outcome: "interrupted", Until: time.Now().Add(-time.Second)}) != nil {
		t.Fatal("simulate expiry")
	}
	if err := withTraffic(context.Background(), false, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"outcome":"private-secret"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := withTraffic(context.Background(), false, never); err != trafficFailure {
		t.Fatal(err)
	}
}

func TestTransientBudget(t *testing.T) {
	isolate(t)
	calls := 0
	mock(t, func(*http.Request) (int, string, string) { calls++; return 503, "", "" })
	if err := run(context.Background(), []string{signed}, io.Discard); !errors.Is(err, transient) || calls != 2 {
		t.Fatalf("503: %d requests, %v", calls, err)
	}
}

func TestUnavailableGate(t *testing.T) {
	dir := isolate(t)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/web-state", []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	mock(t, func(*http.Request) (int, string, string) {
		t.Error("traffic despite corrupt state")
		return 200, "", payload
	})
	if err := run(context.Background(), []string{signed}, io.Discard); err == nil || errors.Is(err, limited) {
		t.Errorf("expected storage failure, got %v", err)
	}
}
