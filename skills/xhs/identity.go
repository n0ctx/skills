package main

import (
	"context"
	"encoding/json"
	"net/url"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

// Observe the site's own account response. Never request it separately or
// inspect the QR response (which can contain credentials).
type identityWatch struct {
	mu      sync.Mutex
	request network.RequestID
	ready   bool
	signals chan loginEvent
	pending map[network.RequestID]string
	dropped int
}

func (w *identityWatch) event(v any) {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch e := v.(type) {
	case *network.EventRequestWillBeSent:
		if w.signals == nil {
			return
		}
		delete(w.pending, e.RequestID)
		if name := loginEndpoint(e.Request.URL); name != "" {
			if e.Request.Method == "OPTIONS" {
				name = "preflight"
			}
			if w.pending == nil {
				w.pending = make(map[network.RequestID]string)
			}
			if len(w.pending) < 32 {
				w.pending[e.RequestID] = name
			} else {
				w.dropped++
			}
		}
	case *network.EventLoadingFailed:
		if name := w.pending[e.RequestID]; name != "" && name != "preflight" {
			state := "network_failed"
			if e.Canceled {
				state = "canceled"
			}
			w.enqueue(loginEvent{Event: name, State: state})
		}
		delete(w.pending, e.RequestID)
	case *network.EventResponseReceived:
		if e.Type == network.ResourceTypePreflight || w.pending[e.RequestID] == "preflight" {
			return
		}
		u, err := url.Parse(e.Response.URL)
		if err != nil || u.Scheme != "https" || (u.Host != "edith.xiaohongshu.com" && u.Host != "www.xiaohongshu.com") {
			return
		}
		if u.Path == "/api/sns/web/v2/user/me" {
			w.request = e.RequestID
			w.ready = false
		}
		if w.signals != nil {
			name := w.pending[e.RequestID]
			if e.Type == network.ResourceTypeDocument {
				name = "document"
			}
			if name != "" {
				w.enqueue(loginEvent{Event: name, HTTP: e.Response.Status})
			}
		}
	case *network.EventLoadingFinished:
		delete(w.pending, e.RequestID)
		if e.RequestID == w.request && e.EncodedDataLength < 1<<20 {
			w.ready = true
		}
	}
}
func (w *identityWatch) enqueue(e loginEvent) {
	select {
	case w.signals <- e:
	default:
		w.dropped++
	}
}
func (w *identityWatch) drain(t *loginTrace) {
	if t == nil {
		return
	}
	w.mu.Lock()
	t.Dropped += w.dropped
	w.dropped = 0
	w.mu.Unlock()
	// CDP listeners must never wait on disk or block Chrome.
	for n := len(w.signals); n > 0; n-- {
		t.record(<-w.signals)
	}
}
func (w *identityWatch) take(ctx context.Context, t *loginTrace) string {
	w.mu.Lock()
	id, ready := w.request, w.ready
	w.ready = false
	w.mu.Unlock()
	if !ready {
		return ""
	}
	var identity string
	state := "unreadable"
	err := chromedp.Run(ctx, chromedp.ActionFunc(func(c context.Context) error {
		body, err := network.GetResponseBody(id).Do(c)
		if err == nil {
			identity, state = classifyAccount(body)
		}
		return err
	}))
	w.mu.Lock()
	superseded := w.request != id
	w.mu.Unlock()
	if superseded {
		state = "superseded"
	}
	t.record(loginEvent{Event: "account", State: state})
	if err != nil || superseded {
		return ""
	}
	return identity
}
func accountIdentity(body []byte) string {
	id, _ := classifyAccount(body)
	return id
}
func classifyAccount(body []byte) (string, string) {
	var r struct {
		Success bool
		Code    *int
		Data    struct {
			Guest *bool
			ID    string `json:"user_id"`
			Basic struct {
				ID string `json:"user_id"`
			} `json:"basic_info"`
		}
	}
	switch {
	case json.Unmarshal(body, &r) != nil || r.Code == nil:
		return "", "malformed"
	case !r.Success || *r.Code != 0:
		return "", "refused"
	case r.Data.Guest == nil:
		return "", "unknown"
	case *r.Data.Guest:
		return "", "guest"
	}
	id := r.Data.ID
	if id == "" {
		id = r.Data.Basic.ID
	}
	if id == "" || r.Data.Basic.ID != "" && id != r.Data.Basic.ID {
		return "", "ambiguous"
	}
	return fingerprint(id), "identified"
}

func (s *session) account(ctx context.Context, mode pageMode, path string, t *loginTrace) (string, error) {
	var identity string
	err := withPage(ctx, s.profile(), mode, func(b context.Context) error {
		w := new(identityWatch)
		script := inspectJS
		if t != nil {
			script = inspectLoginJS
			w.signals = make(chan loginEvent, 32)
			defer w.drain(t)
			t.mark("browser_ready")
		}
		chromedp.ListenTarget(b, w.event)
		if chromedp.Run(b, network.Enable()) != nil {
			return webFailure
		}
		if err := visit(b, site+path); err != nil {
			return err
		}
		var seen time.Time
		var qr loginQR
		if mode == remoteLogin {
			qr.path = s.home().path("login.png")
			defer qr.remove()
		}
		return pollPage(b, script, func(p pageInfo) (bool, error) {
			w.drain(t)
			t.page(p)
			if mode == windowLogin && p.Origin == site && p.Block == "verify" {
				identity = ""
				return false, nil
			}
			if err := p.problem(); err != nil {
				return false, err
			}
			// A QR confirmation, a sidebar, or loggedIn alone cannot identify an account.
			candidate := w.take(b, t)
			if p.User != "" && !p.Guest {
				pageID := fingerprint(p.User)
				if candidate != "" && pageID != candidate {
					return false, wrongAccount
				}
				candidate = pageID
			}
			if candidate != "" {
				if identity != "" && identity != candidate || s.Identity != "" && s.Identity != candidate {
					return false, wrongAccount
				}
				if identity == "" {
					t.mark("identity_seen")
					identity = candidate
					seen = time.Now()
				}
			}
			if mode == backgroundPage || s.Identity != "" {
				// A stale response cannot override the reopened page. A guest
				// placeholder alone never proves expiry, even on a slow connection.
				if p.loginPage() && mode == windowLogin {
					return false, nil
				}
				if p.loginPage() {
					return false, failure{"login_redirect", "login redirect; session validity unknown, check the official site"}
				}
				return identity != "" && p.User != "" && !p.Guest, nil
			}
			if mode == remoteLogin && identity == "" && p.loginPage() {
				if err := qr.update(b); err != nil {
					return false, err
				}
			}
			if identity != "" {
				return time.Since(seen) >= time.Second, nil
			}
			return false, nil
		})
	})
	return identity, err
}
