package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// Opening a video must not change the account's watch history, and reading
// subtitles does not need the video stream.
var blocked = []string{"*api.bilibili.com/x/click-interface/*", "*api.bilibili.com/x/v2/history/*",
	"*.bilivideo.com/*", "*.bilivideo.cn/*", "*.akamaized.net/*", "*.mcdn.*"}

var noChrome = failure{Code: "missing_tool", Message: "cannot start Chrome; install Google Chrome; if a bili window is open, close it"}
var errQuiet = errors.New("expected page response did not arrive")

// tab is one page plus the API replies the page itself requested.
type tab struct {
	ctx     context.Context
	mu      sync.Mutex
	replies map[string][][]byte
	refused refusal
}

func endpoint(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host != "api.bilibili.com" {
		return ""
	}
	switch u.Path {
	case "/x/player/wbi/v2", "/x/player/v2":
		return "player"
	case "/x/web-interface/nav":
		return "nav"
	}
	return ""
}

// extraChrome lets tests point Chrome at a local site.
var extraChrome []chromedp.ExecAllocatorOption

// openTab runs f in Chrome. The caller must already hold the request gate.
func openTab(parent context.Context, profile string, window bool, limit time.Duration, f func(*tab) error) error {
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	opts := append([]chromedp.ExecAllocatorOption{chromedp.UserDataDir(profile), chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck,
		chromedp.Flag("disable-sync", true), chromedp.Flag("disable-extensions", true), chromedp.Flag("mute-audio", true),
		chromedp.Flag("enable-automation", true), chromedp.WindowSize(1440, 900)}, extraChrome...)
	if !window {
		opts = append(opts, chromedp.Headless)
	}
	// Chrome exits when this pipe closes, even if bili itself is killed.
	input, owner, err := os.Pipe()
	if err != nil {
		return err
	}
	defer input.Close()
	defer owner.Close()
	sink, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer sink.Close()
	opts = append(opts, chromedp.ModifyCmdFunc(func(cmd *exec.Cmd) {
		cmd.Args = append(cmd.Args, "--remote-debugging-pipe")
		cmd.ExtraFiles = []*os.File{input, sink}
	}))
	if !keychainOpen(ctx) { // check last: it may have locked while bili waited its turn
		if parent.Err() != nil {
			return parent.Err()
		}
		return keychainLocked
	}
	alloc, release := chromedp.NewExecAllocator(ctx, opts...)
	defer release()
	page, stop := chromedp.NewContext(alloc, chromedp.WithErrorf(func(string, ...any) {}))
	defer stop()
	if chromedp.Run(page) != nil {
		if parent.Err() != nil {
			return parent.Err()
		}
		return noChrome
	}
	defer func() { // close gracefully so Chrome saves the session
		c, cancel := context.WithTimeout(page, 5*time.Second)
		defer cancel()
		_ = chromedp.Cancel(c)
	}()
	t := &tab{ctx: page, replies: map[string][][]byte{}}
	t.listen(cancel)
	err = chromedp.Run(page, network.Enable(), network.SetBlockedURLs(blocked), fetch.Enable().WithPatterns([]*fetch.RequestPattern{
		{URLPattern: "*.bilibili.com/*", RequestStage: fetch.RequestStageResponse},
		{URLPattern: "*.hdslb.com/*", RequestStage: fetch.RequestStageResponse}}))
	if err == nil {
		err = f(t)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.refused != "" {
		return t.refused
	}
	if parent.Err() != nil {
		return parent.Err()
	}
	return err
}

func (t *tab) listen(abort func()) {
	pending := map[network.RequestID]string{}
	chromedp.ListenTarget(t.ctx, func(ev any) {
		switch e := ev.(type) {
		case *fetch.EventRequestPaused:
			// Replies stop here before Chrome applies CORS, which would
			// otherwise hide a refusal that lacks the usual headers.
			u, err := url.Parse(e.Request.URL)
			status := e.ResponseStatusCode
			if err == nil && (status == 412 || status == 429 || status == 403 && (u.Host == "api.bilibili.com" ||
				e.ResourceType == network.ResourceTypeDocument || // a 403 on an image must not pause everything
				strings.HasSuffix(u.Host, ".hdslb.com") && e.ResourceType != network.ResourceTypeImage)) {
				t.mu.Lock()
				t.refused = refusal(fmt.Sprintf("HTTP %d", status))
				t.mu.Unlock()
				abort()
				return
			}
			go func() { _ = chromedp.Run(t.ctx, fetch.ContinueRequest(e.RequestID)) }()
		case *network.EventResponseReceived:
			if name := endpoint(e.Response.URL); name != "" {
				pending[e.RequestID] = name
			}
		case *network.EventLoadingFinished:
			name := pending[e.RequestID]
			if name == "" {
				return
			}
			delete(pending, e.RequestID)
			go func() {
				_ = chromedp.Run(t.ctx, chromedp.ActionFunc(func(c context.Context) error {
					b, err := network.GetResponseBody(e.RequestID).Do(c)
					if err == nil && len(b) > 0 {
						t.mu.Lock()
						t.replies[name] = append(t.replies[name], b)
						t.mu.Unlock()
					}
					return err
				}))
			}()
		}
	})
}

// await returns once accept takes a reply from the named endpoint.
func (t *tab) await(name string, limit time.Duration, accept func([]byte) bool) error {
	for end := time.Now().Add(limit); time.Now().Before(end); {
		t.mu.Lock()
		list := t.replies[name]
		t.mu.Unlock()
		for _, b := range list {
			if accept(b) {
				return nil
			}
		}
		if err := sleep(t.ctx, 100*time.Millisecond); err != nil {
			return err
		}
	}
	return errQuiet
}

func (t *tab) open(target string) error { return chromedp.Run(t.ctx, chromedp.Navigate(target)) }

func (t *tab) eval(js string, v any) error {
	return chromedp.Run(t.ctx, chromedp.Evaluate(js, v, func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
		return p.WithAwaitPromise(true)
	}))
}

// signedIn reads the first account reply that the page received.
func (t *tab) signedIn(limit time.Duration) (yes bool, err error) {
	code := 0
	err = t.await("nav", limit, func(b []byte) bool {
		var v struct {
			Code int `json:"code"`
			Data *struct {
				IsLogin *bool `json:"isLogin"`
			} `json:"data"`
		}
		if json.Unmarshal(b, &v) != nil {
			return false
		}
		if code = v.Code; riskCode(code) {
			return true
		}
		if v.Data == nil || v.Data.IsLogin == nil {
			return false
		}
		yes = *v.Data.IsLogin
		return true
	})
	if riskCode(code) {
		err = refusal(fmt.Sprintf("code %d", code))
	}
	return
}

// riskCode recognizes Bilibili's refusals inside an HTTP 200 reply.
func riskCode(code int) bool { return code == -352 || code == -412 }
