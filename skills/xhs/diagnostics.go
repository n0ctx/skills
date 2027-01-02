package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Only visible signals, not dialog text or image data, leave the page.
const inspectLoginJS = `(()=>{
 const p=` + inspectJS + `;
 try {
   const visible=el=>el.getClientRects().length>0 && getComputedStyle(el).visibility!=='hidden'
   const has=(selector,pattern)=>Array.from(document.querySelectorAll(selector)).some(el=>visible(el)&&pattern.test(el.textContent.trim()))
   p.qr=Array.from(document.querySelectorAll('img.qrcode-img,canvas.qrcode-img')).some(visible)
   p.deviceVerification=Array.from(document.querySelectorAll('.r-captcha-modal .qrcode-img')).some(visible)
   p.loginPrompt=has('button,[role="button"],.login-btn',/^登录$/)||Array.from(document.querySelectorAll('input[placeholder*="登录探索"]')).some(visible)
   p.successNotice=has('[role="alert"],[role="status"],[class*="toast"],[class*="Toast"]',/登录成功/)
 }catch{}
 return p
})()`

const traceFile = "login-diagnostics.json"
const traceLimit = 160

// Only coarse states and counts cross this boundary. Never serialize a page,
// request, account identifier, QR payload, browser error or profile path.
type loginEvent struct {
	MS                 int64  `json:"ms"`
	Event              string `json:"event"`
	State              string `json:"state,omitempty"`
	HTTP               int64  `json:"http,omitempty"`
	Page               string `json:"page,omitempty"`
	QR                 bool   `json:"qr,omitempty"`
	LoginPrompt        bool   `json:"loginPrompt,omitempty"`
	SuccessNotice      bool   `json:"successNotice,omitempty"`
	DeviceVerification bool   `json:"deviceVerification,omitempty"`
}

type loginTrace struct {
	Started  time.Time    `json:"started"`
	Mode     string       `json:"mode"`
	Result   string       `json:"result"`
	Events   []loginEvent `json:"events"`
	Dropped  int          `json:"dropped,omitempty"`
	root     cache
	start    time.Time
	lastPage loginEvent
}

func newLoginTrace(root cache, mode pageMode, verify bool) *loginTrace {
	now := time.Now()
	t := &loginTrace{root: root, start: now, Started: now.UTC(), Mode: "window", Result: "pending"}
	if mode == remoteLogin {
		t.Mode = "headless"
	} else if verify {
		t.Mode = "verify"
	}
	t.mark("start")
	return t
}

func (t *loginTrace) mark(name string) {
	t.record(loginEvent{Event: name})
}

// The session lock serializes writers. Readers can inspect the last atomic
// snapshot during login, even if the process later exits without cleanup.
func (t *loginTrace) record(e loginEvent) {
	if t == nil {
		return
	}
	if e.Event == "browser_ready" {
		t.lastPage = loginEvent{}
	}
	if e.Event == "page" {
		if e == t.lastPage {
			return
		}
		t.lastPage = e
	}
	e.MS = time.Since(t.start).Milliseconds()
	if len(t.Events) >= traceLimit {
		// Successful polls can run for minutes. Preserve page transitions
		// and refusals before keeping another routine HTTP 200.
		drop := traceLimit / 2
		for i, prev := range t.Events {
			if prev.Event == "qr_poll" && prev.HTTP == 200 {
				drop = i
				break
			}
		}
		copy(t.Events[drop:], t.Events[drop+1:])
		t.Events = t.Events[:traceLimit-1]
		t.Dropped++
	}
	t.Events = append(t.Events, e)
	_ = t.root.write(t.root.path(traceFile), t)
}

func (t *loginTrace) finish(err error) {
	var f failure
	switch {
	case err == nil:
		t.Result = "saved"
	case errors.Is(err, context.Canceled):
		t.Result = "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		t.Result = "timeout"
	case errors.As(err, &f):
		t.Result = f.Code
	case errors.Is(err, limited):
		t.Result = "rate_limited"
	case errors.Is(err, startupFailure):
		t.Result = "browser_start_failed"
	default:
		t.Result = "failed"
	}
	t.mark("end")
}

func (t *loginTrace) page(p pageInfo) {
	if t == nil {
		return
	}
	e := loginEvent{Event: "page", Page: "other", State: "unknown", HTTP: p.Status}
	if p.Origin == site {
		switch {
		case p.loginPage():
			e.Page = "login"
		case p.Path == "/explore" || p.Path == "/":
			e.Page = "home"
		}
		switch {
		case p.Block == "verify":
			e.State = "challenge"
		case p.Block == "restricted":
			e.State = "restricted"
		case p.Guest:
			e.State = "guest"
		case p.User != "":
			e.State = "identified"
		}
		e.QR, e.LoginPrompt, e.SuccessNotice = p.QR, p.LoginPrompt, p.SuccessNotice
		e.DeviceVerification = p.DeviceVerification
	}
	t.record(e)
}

// Only status metadata from the site's own requests. Never read QR bodies.
func loginEndpoint(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Host != "edith.xiaohongshu.com" && u.Host != "www.xiaohongshu.com") {
		return ""
	}
	switch u.Path {
	case "/api/sns/web/v1/login/qrcode/create":
		return "qr_create"
	case "/api/sns/web/v1/login/qrcode/status":
		return "qr_poll"
	case "/api/sns/web/v2/user/me":
		return "account_http"
	}
	return ""
}

// The snapshot is local data, not a trusted source of arbitrary strings.
func (t *loginTrace) valid() bool {
	if t.Started.IsZero() || len(t.Events) > traceLimit {
		return false
	}
	switch t.Mode {
	case "window", "headless", "verify":
	default:
		return false
	}
	switch t.Result {
	case "pending", "saved", "failed", "canceled", "timeout", "rate_limited", "browser_start_failed", "keychain_locked",
		"login_timeout", "login_redirect", "page_timeout", "qr_expired", "qr_unavailable", "session_expired", "session_storage",
		"account_changed", "restricted", "verification_required", "network_error", "upstream_changed":
	default:
		return false
	}
	for _, e := range t.Events {
		switch e.Event {
		case "start", "browser_ready", "document", "page", "qr_create", "qr_poll", "account_http", "account", "identity_seen", "reopen", "save", "end":
		default:
			return false
		}
		switch e.Page {
		case "", "home", "login", "other":
		default:
			return false
		}
		switch e.State {
		case "", "guest", "identified", "challenge", "restricted", "unknown", "refused", "unreadable", "superseded", "ambiguous", "malformed", "network_failed", "canceled":
		default:
			return false
		}
	}
	return true
}

func showLoginTrace(w io.Writer) error {
	base, err := os.UserConfigDir()
	if err != nil {
		return stateFailure
	}
	root := filepath.Join(base, "xhs", "auth")
	path := filepath.Join(root, traceFile)
	absent := func() error { return json.NewEncoder(w).Encode(map[string]string{"result": "absent"}) }
	st, err := os.Lstat(root)
	if os.IsNotExist(err) {
		return absent()
	}
	if err != nil || !st.IsDir() {
		return stateFailure
	}
	st, err = os.Lstat(path)
	if os.IsNotExist(err) {
		return absent()
	}
	if err != nil || !st.Mode().IsRegular() || st.Size() > 64<<10 {
		return stateFailure
	}
	b, err := os.ReadFile(path)
	var trace loginTrace
	if err != nil || json.Unmarshal(b, &trace) != nil || !trace.valid() {
		return stateFailure
	}
	return json.NewEncoder(w).Encode(trace)
}
