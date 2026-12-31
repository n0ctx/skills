package main

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/cdproto/network"
	cdpage "github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// Only Chrome owns the website's session. Never import or export cookie jars.
var withPage = chrome(nil).open

type chrome []chromedp.ExecAllocatorOption

type pageMode int

const (
	backgroundPage pageMode = iota
	windowLogin
	remoteLogin
)

var startupFailure = errors.New("cannot start dedicated Chrome or Chromium; install a supported browser or close the xhs window")

func (extra chrome) open(parent context.Context, profile string, mode pageMode, f func(context.Context) error) error {
	// A local loader crash can kill Chrome before it exposes a debugging port.
	// Retry the empty browser once, never a page action or a site refusal.
	const startupLimit = 15 * time.Second
	started, err := extra.launch(parent, profile, mode, f, startupLimit)
	if started || err != startupFailure {
		return err
	}
	select {
	case <-parent.Done():
		return parent.Err()
	case <-time.After(250 * time.Millisecond):
	}
	_, err = extra.launch(parent, profile, mode, f, startupLimit)
	return err
}

func (extra chrome) launch(parent context.Context, profile string, mode pageMode, f func(context.Context) error, limit time.Duration) (bool, error) {
	opts := []chromedp.ExecAllocatorOption{chromedp.UserDataDir(profile), chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck, chromedp.Flag("disable-sync", true), chromedp.Flag("disable-extensions", true), chromedp.Flag("disable-background-networking", true), chromedp.Flag("enable-automation", true)}
	if mode != windowLogin {
		opts = append(opts, chromedp.Headless)
	}
	if err := parent.Err(); err != nil {
		return false, err
	}
	opts, closeOwner, err := watchOwner(opts, profile)
	if err != nil {
		return false, err
	}
	defer closeOwner()
	opts = append(opts, extra...)
	// The allocator limits port discovery and dialing, but not the first
	// CDP commands. Stop a wedged launch without timing out the scan itself.
	lifetime, kill := context.WithCancel(parent)
	defer kill()
	alloc, release := chromedp.NewExecAllocator(lifetime, opts...)
	defer release()
	b, stop := chromedp.NewContext(alloc, chromedp.WithErrorf(func(string, ...any) {}))
	defer stop()
	watchdog := time.AfterFunc(limit, kill)
	err = chromedp.Run(b)
	if !watchdog.Stop() || err != nil {
		if parent.Err() != nil {
			return false, parent.Err()
		}
		return false, startupFailure
	}
	defer func() { c, cancel := context.WithTimeout(b, 5*time.Second); defer cancel(); _ = chromedp.Cancel(c) }()
	ctx := b
	if mode == backgroundPage {
		timed, done := context.WithTimeout(ctx, 55*time.Second)
		defer done()
		ctx = timed
	}
	// Stop the page action even if a refusal arrives while waiting for
	// hydration, a filter change or a later search response.
	action, abort := context.WithCancelCause(ctx)
	defer abort(nil)
	watch := make(responseWatch)
	chromedp.ListenTarget(action, func(ev any) {
		if err := watch.stop(ev); err != nil {
			abort(err)
		}
	})
	err = f(action)
	if cause := context.Cause(action); cause != nil && ctx.Err() == nil {
		return true, cause
	}
	return true, err
}

// CDP can deliver only ExtraInfo for CORS failures. Keep no headers,
// request bodies or URLs, and forget IDs when the transfer finishes.
type responseWatch map[network.RequestID]bool

func watched(raw string, kind network.ResourceType) bool {
	return kind == network.ResourceTypeDocument && strings.HasPrefix(raw, site+"/") || noteSearchEndpoint(raw) || loginEndpoint(raw) != ""
}

func (w responseWatch) stop(event any) error {
	switch v := event.(type) {
	case *network.EventRequestWillBeSent:
		delete(w, v.RequestID)
		if v.Request != nil && watched(v.Request.URL, v.Type) {
			w[v.RequestID] = true
		}
	case *network.EventResponseReceivedExtraInfo:
		if w[v.RequestID] {
			return browserStop(v.StatusCode, v.Headers)
		}
	case *network.EventResponseReceived:
		if r := v.Response; r != nil && (w[v.RequestID] || watched(r.URL, v.Type)) {
			return browserStop(r.Status, r.Headers)
		}
	case *network.EventLoadingFinished:
		delete(w, v.RequestID)
	case *network.EventLoadingFailed:
		delete(w, v.RequestID)
	}
	return nil
}

func browserStop(status int64, h network.Headers) error {
	if status == 429 || status == 503 {
		var delay string
		for k, v := range h {
			if strings.EqualFold(k, "Retry-After") {
				delay, _ = v.(string)
			}
		}
		if status == 429 || delay != "" {
			return throttle{retryTime(delay)}
		}
	}
	if status == 403 || status == 461 || status == 471 {
		return refusal(status)
	}
	return nil
}

const site = "https://www.xiaohongshu.com"

func visit(ctx context.Context, target string) error {
	if chromedp.Run(ctx, chromedp.ActionFunc(func(c context.Context) error {
		_, _, problem, err := cdpage.Navigate(target).Do(c)
		if err != nil || problem != "" {
			return webFailure
		}
		return nil
	})) != nil {
		return webFailure
	}
	return nil
}

type pageInfo struct {
	Origin, Path, Block, User, SiteCode                string
	Guest                                              bool
	Status                                             int64
	QR, LoginPrompt, SuccessNotice, DeviceVerification bool
}

const inspectJS = `(()=>{
 const read=v=>v?.value??v?._value??v;
 const state=read(window.__INITIAL_STATE__);
 const account=read(state?.user);
 const u=read(account?.userInfo);
 const basic=read(u?.basic_info??u?.basicInfo);
 const logged=read(account?.loggedIn);
 const guest=read(u?.guest)===true||logged===false;
 const self=document.querySelector('.main-container .user a.link-wrapper[href^="/user/profile/"]');
 const ownID=self?.pathname?.match(/^\/user\/profile\/([a-f0-9]{24})\/?$/)?.[1];
 const user=read(u?.userId)||read(u?.user_id)||basic?.user_id||basic?.userId||(logged===true&&ownID)||'';
 const path=location.pathname;
 let block='';
 if(path.startsWith('/website-login/error')||document.title==='安全限制')block='restricted';
 else if(/^\/(?:website-login\/captcha|captcha|verify|security-verification)/.test(path)||document.querySelector('#captcha-container,.captcha-modal,.verify-modal')||document.title==='安全验证')block='verify';
 const codes=/^\/website-login\/error\/?$/.test(path)?new URLSearchParams(location.search).getAll('error_code'):[];
 const siteCode=codes.length===1&&codes[0].length<=10?codes[0]:'';
 return {origin:location.origin,path,block,siteCode,status:performance.getEntriesByType('navigation')[0]?.responseStatus||0,user:typeof user==='string'?user:'',guest};
})()`

// Both a navigation and a search POST can return a refusal before the
// website renders any account or challenge UI.
func refusal(status int64) error {
	switch status {
	case 401:
		return invalidSession
	case 403:
		return restricted
	case 429:
		return limited
	case 461, 471:
		return challenge
	}
	return nil
}

func (p pageInfo) problem() error {
	if p.Origin != site {
		return restricted
	}
	switch p.Block {
	case "verify":
		return challenge
	case "restricted":
		return restriction(p.SiteCode)
	}
	return refusal(p.Status)
}
func (p pageInfo) loginPage() bool {
	return p.Path == "/login" || strings.HasPrefix(p.Path, "/login/") || p.Path == "/website-login" || strings.HasPrefix(p.Path, "/website-login/")
}
func (s *session) check(p pageInfo) error {
	if e := p.problem(); e != nil {
		return e
	}
	if p.loginPage() {
		return failure{"login_redirect", "redirected to login; use xhs status --check before signing in again"}
	}
	// As on profile reopen, a guest frame can precede account hydration.
	// Wait for the matching user before accepting data; a 401 is definitive.
	if !p.Guest && p.User != "" && fingerprint(p.User) != s.Identity {
		return wrongAccount
	}
	return nil
}
func waitPage(ctx context.Context, ready func(pageInfo) (bool, error)) error {
	return pollPage(ctx, inspectJS, ready)
}

func pollPage(ctx context.Context, script string, ready func(pageInfo) (bool, error)) error {
	tick := time.NewTicker(180 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return failure{"page_timeout", "website did not provide the expected data in time; session not cleared"}
			}
			return webFailure
		case <-tick.C:
		}
		var p pageInfo
		if chromedp.Run(ctx, chromedp.Evaluate(script, &p)) != nil || p.Origin == "null" {
			continue
		}
		if ok, e := ready(p); e != nil || ok {
			return e
		}
	}
}
func (s *session) detail(ctx context.Context, u *url.URL) (Note, error) {
	m := notePath.FindStringSubmatch(u.Path)
	if m == nil {
		return Note{}, invalid
	}
	id := m[1]
	var n Note
	var inspectedHTML bool
	target := url.URL{Scheme: "https", Host: "www.xiaohongshu.com", Path: "/explore/" + id, RawQuery: u.RawQuery}
	e := withPage(ctx, s.profile(), backgroundPage, func(b context.Context) error {
		if err := visit(b, target.String()); err != nil {
			return err
		}
		return waitPage(b, func(p pageInfo) (bool, error) {
			if err := s.check(p); err != nil {
				return false, err
			}
			if strings.HasPrefix(p.Path, "/404") {
				return false, unavailable
			}
			if p.Guest || p.User == "" || p.Path != target.Path {
				return false, nil
			}
			var body string
			if chromedp.Run(b, chromedp.Evaluate(`(()=>{const m=window.__INITIAL_STATE__?.note?.noteDetailMap;const map=m?.value??m?._value??m;const v=map?.['`+id+`']?.note;return v?JSON.stringify(v):''})()`, &body)) != nil {
				return false, nil
			}
			if body != "" {
				n = parsePage(`window.__INITIAL_STATE__={"note":{"noteDetailMap":{"`+id+`":{"note":`+body+`}}}}`, id)
				return n.ID != "" && !n.Preview && n.hasMedia(), nil
			}
			if inspectedHTML {
				return false, nil
			}
			if chromedp.Run(b, chromedp.Evaluate(`document.readyState==='complete'?document.documentElement.outerHTML:''`, &body)) != nil || body == "" {
				return false, nil
			}
			n = parsePage(body, id)
			inspectedHTML = true
			return n.ID != "" && !n.Preview && n.hasMedia(), nil
		})
	})
	return n, e
}
