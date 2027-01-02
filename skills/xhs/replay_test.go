package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

//go:embed testdata/*.html testdata/*.json
var samples embed.FS

func sample(name string) string {
	b, err := samples.ReadFile("testdata/" + name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

var originalHTTP = http.DefaultTransport
var httpBlock = transport(func(*http.Request) (*http.Response, error) {
	panic("offline test attempted unrecorded HTTP")
})

func TestMain(m *testing.M) {
	http.DefaultTransport = httpBlock
	client.Transport = httpBlock
	keychainOpen = func(context.Context) bool { return true } // tests use a mock keychain
	withPage = func(context.Context, string, pageMode, func(context.Context) error) error {
		panic("offline test attempted unrecorded browser access")
	}
	if len(os.Args) > 2 && os.Args[1] == "--replay-cli" {
		// The parent runs each command in the same disposable home. No test
		// runner output or custom error formatting between the caller and main.
		scenario := os.Args[2]
		home, err := os.Stat(os.Getenv("HOME"))
		cwd, statErr := os.Stat(".")
		if err != nil || statErr != nil || !os.SameFile(home, cwd) {
			panic("replay requires a disposable working directory")
		}
		if strings.HasPrefix(scenario, "browser:") {
			withPage = fixturePage
			os.Setenv("XHS_SCENE", strings.TrimPrefix(scenario, "browser:"))
		}
		if scenario == "reset" {
			c, err := trafficDir()
			if err != nil || os.Remove(c.path("state")) != nil {
				panic("missing simulated pause")
			}
		}
		client.Transport = replayHTTP(scenario)
		os.Args = append(os.Args[:1], os.Args[3:]...)
		main()
		return
	}
	home, err := os.MkdirTemp("", "xhs-tests-")
	if err != nil {
		panic(err)
	}
	for _, k := range homeVars {
		if err := os.Setenv(k, home); err != nil {
			panic(err)
		}
	}
	for _, k := range []string{"XHS_SCENE", "XHS_FIXTURE_EXPIRE", "XHS_FIXTURE_CONFLICT"} {
		os.Unsetenv(k)
	}
	code := m.Run()
	if err := os.RemoveAll(home); err != nil {
		panic(err)
	}
	os.Exit(code)
}

// Match the wire, not product helpers or normalized URLs. Unexpected traffic
// (including an anonymous retry of a signed-in refusal) must fail the trial.
func replayHTTP(scene string) http.RoundTripper {
	calls := 0
	return transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			panic("unexpected method or credentials")
		}
		status := 200
		h := http.Header{}
		body := ""
		const mobileURL = "https://www.xiaohongshu.com/discovery/item/1234567890abcdef12345678?xsec_token=private%2Btoken%3D&xsec_source=pc_search"
		switch {
		case scene == "count" && r.URL.String() == mobileURL:
			f, err := os.OpenFile("attempts", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				panic(err)
			}
			if _, err = f.WriteString("1"); err != nil {
				panic(err)
			}
			if err = f.Close(); err != nil {
				panic(err)
			}
			time.Sleep(400 * time.Millisecond)
			body = sample("public.html")
		case scene == "retry" && r.URL.String() == mobileURL:
			status = 503
			h.Set("Retry-After", "3600")
		case scene == "hang":
			if err := os.WriteFile("attempt", []byte("1"), 0600); err != nil {
				panic(err)
			}
			<-r.Context().Done()
			return nil, r.Context().Err()
		case scene == "public" && calls == 1 && r.URL.String() == mobileURL:
			body = sample("public.html")
		case scene == "fallback" && calls == 1 && r.URL.String() == "https://www.xiaohongshu.com/discovery/item/1234567890abcdef12345678?xsec_token=aa%3D&xsec_source=app_share" && strings.Contains(r.UserAgent(), "iPhone"):
			body = `<script>window.__INITIAL_STATE__={"noteData":{"data":{}}}</script>`
		case scene == "fallback" && calls == 2 && r.URL.String() == "https://www.xiaohongshu.com/explore/1234567890abcdef12345678?xsec_token=aa%3D" && !strings.Contains(r.UserAgent(), "iPhone"):
			body = sample("public.html")
		case scene == "redirect" && calls == 1 && r.URL.String() == mobileURL:
			status = 302
			h.Set("Location", "/login?redirectPath=private+token")
		case (scene == "broken-image" || scene == "image") && calls == 1 && r.URL.String() == "https://v.xhscdn.com/a":
			body = readReplayFile("image.png")
		case scene == "broken-image" && calls == 2 && r.URL.String() == "https://v.xhscdn.com/b":
			png := readReplayFile("image.png")
			body = png[:len(png)-8]
		case scene == "movie" && calls == 1 && r.URL.String() == "https://v.xhscdn.com/video.mp4":
			clip := readReplayFile("fixture.mp4")
			body = clip[:len(clip)-24]
		case scene == "movie" && calls == 2 && r.URL.String() == "https://v.xhscdn.com/backup.mp4":
			body = readReplayFile("fixture.mp4")
		default:
			panic(fmt.Sprintf("unexpected %s request %d: %s", scene, calls, r.URL.Path))
		}
		return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body)), ContentLength: -1, Request: r}, nil
	})
}

func readReplayFile(name string) string {
	b, err := os.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

type cli struct {
	t   *testing.T
	dir string
}

func newCLI(t *testing.T) cli {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "image.png"), []byte(testPNG(t)), 0600); err != nil {
		t.Fatal(err)
	}
	return cli{t, dir}
}
func (c cli) command(scene string, args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], append([]string{"--replay-cli", scene}, args...)...)
	cmd.Dir = c.dir
	for _, k := range homeVars {
		cmd.Env = append(cmd.Env, k+"="+c.dir)
	}
	for _, k := range []string{"PATH", "SystemRoot", "TMPDIR", "TEMP", "TMP", "LANG"} {
		if v := os.Getenv(k); v != "" {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	return cmd
}
func (c cli) call(scene, wantErr string, args ...string) []byte {
	c.t.Helper()
	cmd := c.command(scene, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	err := cmd.Run()
	label := args[0]
	if strings.HasPrefix(label, "xhs:") {
		label = "read ref"
	} else if strings.HasPrefix(label, "https:") {
		label = "read URL"
	}
	c.t.Logf("%s %s (%s)", scene, label, time.Since(start).Round(time.Millisecond))
	for _, secret := range []string{"fixture-user", "private+token", "private%2Btoken", "clip/token", "second/token", "xsec_token"} {
		if strings.Contains(stdout.String()+stderr.String(), secret) {
			c.t.Fatal("private context in CLI output")
		}
	}
	if wantErr != "" {
		var problem struct{ Code, Error string }
		jsonErr := json.Unmarshal(stderr.Bytes(), &problem)
		match := problem.Code == wantErr || (problem.Code == "" && strings.Contains(problem.Error, wantErr))
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || stdout.Len() != 0 || jsonErr != nil || problem.Error == "" || !match {
			c.t.Fatalf("%s %s: want %q and no stdout; got %v stdout=%s stderr=%s", scene, label, wantErr, err, &stdout, &stderr)
		}
		return stderr.Bytes()
	}
	if err != nil || stderr.Len() != 0 || !json.Valid(stdout.Bytes()) {
		c.t.Fatalf("%s %s: %v stdout=%s stderr=%s", scene, label, err, &stdout, &stderr)
	}
	return stdout.Bytes()
}
func expectNote(t *testing.T, b []byte, caption string, images int) {
	t.Helper()
	var v struct {
		ID, Text, Type string
		Preview        bool
		Images         int
	}
	if json.Unmarshal(b, &v) != nil || v.ID != "1234567890abcdef12345678" || v.Type != "image" || v.Preview || v.Text != caption || v.Images != images || bytes.Contains(b, []byte("stale_at")) {
		t.Fatalf("want full %q with %d images, got %s", caption, images, b)
	}
}

const searchURL = "https://www.xiaohongshu.com/explore/1234567890abcdef12345678?xsec_token=private%2Btoken%3D&xsec_source=pc_search"

func TestReplayAnonymous(t *testing.T) {
	c := newCLI(t)
	expectNote(t, c.call("fallback", "", signed), "public caption", 2)
	expectNote(t, c.call("cache", "", "https://www.xiaohongshu.com/discovery/item/1234567890abcdef12345678?xsec_token=aa%3D&xsec_source=app_share"), "public caption", 2)
	// Different token, same ID: a login redirect must not serve the other cache.
	c.call("redirect", "login redirect", searchURL)
	c.call("cooldown", "login redirect", searchURL, "--refresh")
	out := t.TempDir()
	c.call("broken-image", "incomplete media container", signed, "--download", "--out", out)
	if files, err := os.ReadDir(out); err != nil || len(files) != 0 {
		t.Fatalf("partial album retained: %v %v", files, err)
	}
}
