package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
)

func TestDoubleLoginDiagnostics(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:double", "", "login")
	report := c.call("local", "", "login", "--diagnostics")
	var v struct {
		Result string
		Events []struct {
			MS                             int64
			Event, State                   string
			QR, LoginPrompt, SuccessNotice bool
			HTTP                           int
		}
	}
	if json.Unmarshal(report, &v) != nil || v.Result != "saved" {
		t.Fatalf("missing saved report: %s", report)
	}
	var steps []string
	var last int64
	for _, e := range v.Events {
		if e.MS < last {
			t.Fatalf("unordered timeline %s", report)
		}
		last = e.MS
		switch e.Event {
		case "page":
			if e.QR {
				steps = append(steps, "qr")
			}
			if e.SuccessNotice && e.LoginPrompt && e.State == "guest" {
				steps = append(steps, "still_guest")
			}
		case "account":
			steps = append(steps, e.State)
		case "qr_poll":
			if e.HTTP == 200 {
				steps = append(steps, "poll")
			}
		case "reopen", "save":
			steps = append(steps, e.Event)
		}
	}
	for _, want := range strings.Fields("qr poll still_guest guest qr poll identified reopen save") {
		for len(steps) > 0 && steps[0] != want {
			steps = steps[1:]
		}
		if len(steps) == 0 {
			t.Fatalf("missing %s: %s", want, report)
		}
		steps = steps[1:]
	}
	for _, secret := range []string{"deviceVerification", "never-log", fingerprint("fixture-user"), "https:", "/api/", c.dir, "登录成功", "cookie"} {
		if bytes.Contains(report, []byte(secret)) {
			t.Fatalf("private data in report: %s", secret)
		}
	}
	c.call("local", "", "status")
	if !bytes.Equal(c.call("local", "", "login", "--diagnostics"), report) {
		t.Fatal("status changed trace")
	}
	c.call("browser:mismatch", "account_changed", "login")
	failed := c.call("local", "", "login", "--diagnostics")
	if !bytes.Contains(failed, []byte(`"result":"account_changed"`)) || bytes.Contains(failed, []byte("qr_poll")) {
		t.Fatal("failed replacement trace", string(failed))
	}
	c.call("local", "", "logout")
	if !bytes.Contains(c.call("local", "", "login", "--diagnostics"), []byte(`"result":"absent"`)) {
		t.Fatal("trace retained after logout")
	}
}

func TestDeviceLoginDiagnostics(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:device", "", "login")
	b := c.call("local", "", "login", "--diagnostics")
	if !bytes.Contains(b, []byte(`"deviceVerification":true`)) || !bytes.Contains(b, []byte(`"qr":true`)) {
		t.Fatalf("cannot distinguish device verification: %s", b)
	}
}

func TestCorruptDiagnostic(t *testing.T) {
	s := saved(t)
	b := []byte(`{"started":"2026-01-01T00:00:00Z","mode":"window","result":"pending","events":[{"event":"page","state":"never-log-local-canary"}]}`)
	if err := os.WriteFile(s.root.path(traceFile), b, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if e := run(context.Background(), []string{"login", "--diagnostics"}, &out); e != stateFailure || out.Len() != 0 {
		t.Fatalf("unexpected output %q %v", out.String(), e)
	}
}

func TestLogoutTraceRecovery(t *testing.T) {
	s := saved(t)
	trace := newLoginTrace(s.root, windowLogin, false)
	trace.finish(nil)
	if s.root.write(s.root.path("absent"), "logout") != nil || os.Remove(s.root.path("current")) != nil {
		t.Fatal("simulate interrupted logout")
	}
	if e := run(context.Background(), []string{"status"}, io.Discard); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(s.root.path(traceFile)); !os.IsNotExist(e) {
		t.Fatal("retained timeline after logout recovery")
	}
	trace = newLoginTrace(s.root, windowLogin, false)
	trace.finish(restricted)
	if s.root.write(s.root.path("absent"), true) != nil {
		t.Fatal("simulate interrupted first login")
	}
	if e := run(context.Background(), []string{"status"}, io.Discard); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(s.root.path(traceFile)); e != nil {
		t.Fatal("lost failed login evidence")
	}
}

func TestLoginDiagnosticLifecycle(t *testing.T) {
	s := saved(t)
	original := withPage
	defer func() { withPage = original }()
	path := s.root.path("login-diagnostics.json")
	errPrivate := errors.New("sensitive browser detail")
	withPage = func(context.Context, string, pageMode, func(context.Context) error) error {
		b, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(b, []byte(`"result":"pending"`)) {
			t.Errorf("no in-progress trace: %s %v", b, err)
		}
		return errPrivate
	}
	if err := run(context.Background(), []string{"login"}, io.Discard); err != errPrivate {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil || bytes.Contains(b, []byte("sensitive")) || !bytes.Contains(b, []byte(`"result":"failed"`)) {
		t.Fatalf("unsafe failure: %s %v", b, err)
	}
	if st, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && st.Mode().Perm() != 0600 {
		t.Fatal("not private")
	}
	for _, cmd := range [][]string{{"status", "--check"}, {"search", "test"}} {
		withPage = func(context.Context, string, pageMode, func(context.Context) error) error { return restricted }
		if err := run(context.Background(), cmd, io.Discard); err != restricted {
			t.Fatal(err)
		}
		if after, _ := os.ReadFile(path); !bytes.Equal(after, b) {
			t.Fatal("non-login changed trace")
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "unrelated"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"login"}, io.Discard); err != restricted {
		t.Fatal("log failure masked login result", err)
	}
	if err := run(context.Background(), []string{"logout"}, io.Discard); err != nil {
		t.Errorf("diagnostic obstruction blocked logout: %v", err)
	}
	if _, err := os.Stat(string(s.home())); !os.IsNotExist(err) {
		t.Error("profile retained")
	}
	if _, err := os.Stat(filepath.Join(path, "unrelated")); err != nil {
		t.Error("unrelated directory removed")
	}
}

func TestCanceledLoginTrace(t *testing.T) {
	s := saved(t)
	original := withPage
	defer func() { withPage = original }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	withPage = func(context.Context, string, pageMode, func(context.Context) error) error {
		cancel()
		return webFailure
	}
	if err := run(ctx, []string{"login"}, io.Discard); err != webFailure {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(s.root.path(traceFile))
	if !bytes.Contains(b, []byte(`"result":"canceled"`)) {
		t.Fatal(string(b))
	}
}

func TestTracePreflight(t *testing.T) {
	w := identityWatch{signals: make(chan loginEvent, 32)}
	for _, method := range []string{"OPTIONS", "GET"} {
		u := site + "/api/sns/web/v2/user/me"
		w.event(&network.EventRequestWillBeSent{RequestID: network.RequestID(method), Request: &network.Request{URL: u, Method: method}})
		w.event(&network.EventResponseReceived{RequestID: network.RequestID(method), Response: &network.Response{URL: u, Status: 200}})
		if method == "OPTIONS" && w.request != "" {
			t.Error("preflight treated as account response")
		}
	}
	if len(w.signals) != 1 {
		t.Fatalf("got %d signals for one business request", len(w.signals))
	}
}

func TestLoginSignalFailure(t *testing.T) {
	root := cache(t.TempDir())
	trace := newLoginTrace(root, windowLogin, false)
	w := identityWatch{signals: make(chan loginEvent, 32)}
	w.event(&network.EventRequestWillBeSent{RequestID: "one", Request: &network.Request{URL: site + "/api/sns/web/v2/user/me?never-log-query"}})
	w.event(&network.EventLoadingFailed{RequestID: "one", ErrorText: "never-log-error"})
	w.drain(trace)
	b, _ := os.ReadFile(root.path(traceFile))
	if !bytes.Contains(b, []byte("network_failed")) || bytes.Contains(b, []byte("never-log")) {
		t.Fatal(string(b))
	}
}

func TestLoginTraceBounded(t *testing.T) {
	s := saved(t)
	trace := newLoginTrace(s.root, windowLogin, false)
	for i := 0; i < 500; i++ {
		if i == 100 {
			trace.record(loginEvent{Event: "page", State: "guest", SuccessNotice: true})
		}
		trace.record(loginEvent{Event: "qr_poll", HTTP: 200})
	}
	found := false
	for _, e := range trace.Events {
		found = found || e.SuccessNotice
	}
	if !found {
		t.Error("lost first scan under polling load")
	}
	trace.mark("reopen")
	trace.finish(context.Canceled)
	if len(trace.Events) != traceLimit || trace.Dropped == 0 || trace.Events[0].Event != "start" || trace.Events[traceLimit-1].Event != "end" || trace.Result != "canceled" {
		t.Fatal("lost boundaries")
	}
	// A diagnostic read cannot wait on the eight-minute login lease.
	_, done, e := openSession(context.Background(), "login")
	if e != nil {
		t.Fatal(e)
	}
	defer done()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	var out bytes.Buffer
	if err := run(ctx, []string{"login", "--diagnostics"}, &out); err != nil || !bytes.Contains(out.Bytes(), []byte("reopen")) {
		t.Fatal(err, out.String())
	}
}
