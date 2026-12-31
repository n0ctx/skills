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
}

func (w *identityWatch) event(v any) {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch e := v.(type) {
	case *network.EventResponseReceived:
		u, err := url.Parse(e.Response.URL)
		if err == nil && u.Scheme == "https" && (u.Host == "edith.xiaohongshu.com" || u.Host == "www.xiaohongshu.com") && u.Path == "/api/sns/web/v2/user/me" {
			w.request = e.RequestID
			w.ready = false
		}
	case *network.EventLoadingFinished:
		if e.RequestID == w.request && e.EncodedDataLength < 1<<20 {
			w.ready = true
		}
	}
}
func (w *identityWatch) take(ctx context.Context) string {
	w.mu.Lock()
	id, ready := w.request, w.ready
	w.ready = false
	w.mu.Unlock()
	if !ready {
		return ""
	}
	var identity string
	err := chromedp.Run(ctx, chromedp.ActionFunc(func(c context.Context) error {
		body, err := network.GetResponseBody(id).Do(c)
		if err == nil {
			identity = accountIdentity(body)
		}
		return err
	}))
	w.mu.Lock()
	defer w.mu.Unlock()
	if err != nil || w.request != id {
		return ""
	}
	return identity
}
func accountIdentity(body []byte) string {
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
	if json.Unmarshal(body, &r) != nil || !r.Success || r.Code == nil || *r.Code != 0 || r.Data.Guest == nil || *r.Data.Guest {
		return ""
	}
	id := r.Data.ID
	if id == "" {
		id = r.Data.Basic.ID
	}
	if id == "" || r.Data.Basic.ID != "" && id != r.Data.Basic.ID {
		return ""
	}
	return fingerprint(id)
}

func (s *session) account(ctx context.Context, mode pageMode, path string) (string, error) {
	var identity string
	err := withPage(ctx, s.profile(), mode, func(b context.Context) error {
		w := new(identityWatch)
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
		return waitPage(b, func(p pageInfo) (bool, error) {
			if mode == windowLogin && p.Origin == site && p.Block == "verify" {
				identity = ""
				return false, nil
			}
			if err := p.problem(); err != nil {
				return false, err
			}
			// A QR confirmation, a sidebar, or loggedIn alone cannot identify an account.
			candidate := w.take(b)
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
