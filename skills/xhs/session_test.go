package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func saved(t *testing.T) *session {
	t.Helper()
	isolate(t)
	s, done, e := openSession(context.Background(), "login")
	if e != nil {
		t.Fatal(e)
	}
	defer done()
	s.Dir = "profile-100"
	s.Identity = fingerprint("private-user")
	if os.Mkdir(string(s.home()), 0700) != nil || s.observe(nil) != nil {
		t.Fatal("seed session")
	}
	return s
}
func TestSessionFailure(t *testing.T) {
	s := saved(t)
	ctx := context.Background()
	old := withPage
	defer func() { withPage = old }()
	for _, failure := range []error{webFailure, challenge, restricted, formatFailure, context.Canceled} {
		withPage = func(context.Context, string, pageMode, func(context.Context) error) error { return failure }
		for _, args := range [][]string{{"login"}, {"status", "--check"}, {"search", "杭州"}, {signed, "--refresh"}} {
			resetTraffic(t)
			if e := run(ctx, args, io.Discard); !errors.Is(e, failure) {
				t.Errorf("%s: %v", args[0], e)
			}
			current, done, e := openSession(ctx, "")
			if e != nil || current == nil || current.Dir != s.Dir || current.Identity != s.Identity {
				t.Fatal("lost login", e)
			}
			done()
		}
	}
	entries, _ := os.ReadDir(string(s.root))
	for _, f := range entries {
		if f.IsDir() && f.Name() != s.Dir {
			t.Fatal("orphan login")
		}
	}
	var b bytes.Buffer
	if run(ctx, []string{"status"}, &b) != nil || strings.Contains(b.String(), "private-user") || !strings.Contains(b.String(), `"health":"unknown"`) {
		t.Fatal(b.String())
	}
}
func TestSessionIsolation(t *testing.T) {
	s := saved(t)
	ctx := context.Background()
	c := cache(s.home().path("notes"))
	if os.Mkdir(string(c), 0700) != nil {
		t.Fatal("notes")
	}
	u, _ := input(signed)
	c.store(Note{ID: id, Text: "only here"}, u, u)
	mock(t, func(*http.Request) (int, string, string) { return 200, "", payload })
	for _, cmd := range []struct {
		args []string
		want string
	}{{[]string{signed}, "only here"}, {[]string{signed, "--anonymous"}, "caption"}, {[]string{signed}, "only here"}, {[]string{"logout"}, "absent"}, {[]string{signed}, "caption"}} {
		var b bytes.Buffer
		if e := run(ctx, cmd.args, &b); e != nil || !strings.Contains(b.String(), cmd.want) {
			t.Fatal(e, b.String())
		}
	}
	if _, e := os.Stat(string(s.home())); !os.IsNotExist(e) {
		t.Fatal("profile retained")
	}
	if e := run(ctx, []string{"search", "杭州"}, io.Discard); e != noSession {
		t.Fatal(e)
	}
}
func TestCorruptLogout(t *testing.T) {
	s := saved(t)
	if os.WriteFile(s.root.path("current"), []byte("{"), 0600) != nil {
		t.Fatal("write")
	}
	ctx := context.Background()
	if run(ctx, []string{"status"}, io.Discard) != stateFailure {
		t.Fatal("unsafe load")
	}
	if run(ctx, []string{"logout"}, io.Discard) != nil {
		t.Fatal("cannot recover")
	}
	files, _ := filepath.Glob(s.root.path("profile-*"))
	if len(files) > 0 {
		t.Fatal(files)
	}
}
func TestNoLoginOnSearch(t *testing.T) {
	isolate(t)
	ctx := context.Background()
	for _, args := range [][]string{{"search", "a", "--limit", "0"}, {"search", "a", "--type", "photo"}, {"search", "a", "--sort", "unknown"}, {"search", "a", "--anonymous"}, {"search", " "}} {
		if e := run(ctx, args, io.Discard); e == nil || e == noSession {
			t.Fatal(args, e)
		}
	}
	if e := run(ctx, []string{"search", "a"}, io.Discard); e != noSession {
		t.Fatal(e)
	}
}

const fixtureCard = `{"id":"` + id + `","model_type":"note","xsec_token":"private+token=","note_card":{"type":"normal","display_title":"test title","user":{"nickname":"A"},"interact_info":{"liked_count":"12"}}}`
const fixtureResponse = `{"success":true,"code":0,"data":{"items":[` + fixtureCard + `],"has_more":true}}`

func TestParseSearch(t *testing.T) {
	for _, v := range []string{`{"code":0,"success":true,"data":{"has_more":false}}`, `{"code":0,"success":true,"data":{"items":[],"has_more":false}}`} {
		if r, e := parseSearch([]byte(v)); e != nil || len(r.Items) != 0 {
			t.Fatal(e)
		}
	}
	for _, v := range []string{``, `<html>`, `{}`, `{"code":0,"success":true,"data":{}}`, `{"code":0,"success":true,"data":{"has_more":true}}`, `{"code":-100,"success":true,"data":{"has_more":false}}`, strings.Replace(fixtureResponse, "private+token=", "", 1), strings.Replace(fixtureResponse, "normal", "newtype", 1)} {
		if _, e := parseSearch([]byte(v)); e == nil {
			t.Fatalf("false success: %s", v)
		}
	}
	r, e := parseSearch([]byte(fixtureResponse))
	if e != nil || len(r.Items) != 1 || !r.More || r.Items[0].Likes != "12" {
		t.Fatal(e)
	}
	b, _ := json.Marshal(r)
	if bytes.Contains(b, []byte("token")) {
		t.Fatal("context leak")
	}
}
func TestBrowserCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := chrome(nil).open(ctx, t.TempDir(), backgroundPage, nil); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
func TestNoResurrection(t *testing.T) {
	s := saved(t)
	ctx := context.Background()
	_, done, e := openSession(ctx, "")
	if e != nil {
		t.Fatal(e)
	}
	result := make(chan error, 1)
	go func() { result <- run(ctx, []string{"logout"}, io.Discard) }()
	select {
	case <-result:
		t.Fatal("logout raced writer")
	case <-time.After(100 * time.Millisecond):
	}
	if s.observe(nil) != nil {
		t.Fatal("save")
	}
	done()
	if e = <-result; e != nil {
		t.Fatal(e)
	}
	next, unlock, e := openSession(ctx, "")
	defer unlock()
	if next != nil || e != nil {
		t.Fatal("session resurrected")
	}
}
