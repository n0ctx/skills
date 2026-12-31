package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const mobile = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 Version/17.4 Mobile/15E148 Safari/604.1"
const desktop = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

var client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var notePath = regexp.MustCompile(`^/(?:explore|discovery/item|user/profile/[0-9a-f]{24})/([0-9a-f]{24})/?$`)
var shortPath = regexp.MustCompile(`^/(?:[A-Za-z0-9_-]+/)?[A-Za-z0-9_-]+/?$`)
var link = regexp.MustCompile(`(?:^|[^a-zA-Z0-9_./@-])((?:https?://)?(?:(?:www\.|m\.)?xiaohongshu\.com|xhslink\.(?:cn|com))/[A-Za-z0-9_./%~-]+(?:\?[A-Za-z0-9_./?=%&+~:$!*,;@'()-]*)?)`)
var pointer = regexp.MustCompile(`(?i)<a\s+[^>]*href=["']([^"']+)["']`)
var invalid = errors.New("expected a full xhslink.cn/com share or xiaohongshu.com note URL")
var unavailable = errors.New("note unavailable publicly; try a fresh Copy Link share including xsec_token")
var changed = errors.New("unrecognized note state; check for a site format change with XHS_TEST_URL")
var expired = errors.New("media link refused")
var limited = errors.New("rate limited; wait before retrying")
var login = errors.New("anonymous page redirected to login; pause before retrying")
var shell = errors.New("empty mobile page; desktop redirected to login; try a fresh share later")
var transient = errors.New("temporary fetch failure")

type throttle struct{ until time.Time }

func (t throttle) Error() string {
	return "rate limited; retry after " + t.until.UTC().Format(time.RFC3339)
}
func (t throttle) Unwrap() error { return limited }
func retryTime(s string) time.Time {
	now := time.Now()
	s = strings.TrimSpace(s)
	if secs, e := strconv.ParseUint(s, 10, 32); e == nil && secs > 0 {
		return now.Add(time.Duration(secs) * time.Second)
	}
	if at, e := http.ParseTime(s); e == nil && at.After(now) {
		return at
	}
	return now.Add(2 * time.Minute)
}

func short(u *url.URL) bool { return u.Host == "xhslink.com" || u.Host == "xhslink.cn" }
func allowed(u *url.URL, media bool) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Opaque != "" {
		return false
	}
	if media {
		return strings.HasSuffix(u.Host, ".xhscdn.com") || u.Host == "ci.xiaohongshu.com"
	}
	if short(u) {
		return shortPath.MatchString(u.Path)
	}
	return (u.Host == "www.xiaohongshu.com" || u.Host == "xiaohongshu.com" || u.Host == "m.xiaohongshu.com") && notePath.MatchString(u.Path)
}

// In URLs, &copy= and &not... are literal parameter names, not HTML
// entities. Decode only complete, semicolon-terminated escapes.
var entity = regexp.MustCompile(`&(?:#[0-9]+|#[xX][0-9a-fA-F]+|[a-zA-Z0-9]+);`)

func unescapeURL(s string) string { return entity.ReplaceAllStringFunc(s, html.UnescapeString) }

func input(s string) (*url.URL, error) {
	s = strings.TrimSpace(unescapeURL(s))
	match := link.FindStringSubmatch(s)
	if match == nil {
		return nil, invalid
	}
	raw := match[1]
	// A standalone URL's query is opaque. Strip prose delimiters only
	// from embedded links or paths that cannot contain them.
	if raw != s || !strings.Contains(raw, "?") {
		raw = strings.TrimRight(raw, ".,;!'")
		if strings.HasSuffix(raw, ")") && strings.Count(raw, ")") > strings.Count(raw, "(") {
			raw = strings.TrimSuffix(raw, ")")
		}
	}
	if !strings.HasPrefix(raw, "http") {
		raw = "https://" + raw
	}
	u, e := url.Parse(raw)
	if e != nil {
		return nil, invalid
	}
	u.Scheme = "https"
	if !allowed(u, false) {
		return nil, invalid
	}
	return u, nil
}

// Redirects stay inside the same trust boundary. Never follow a login or error page.
// One recovery attempt for an explicit temporary outage on a public
// page. Never replay an ambiguous transport error, refusal or media GET.
var serviceBusy = fmt.Errorf("%w: HTTP 503", transient)

func request(ctx context.Context, u *url.URL, ua string, media bool) (*http.Response, error) {
	res, err := requestOnce(ctx, u, ua, media)
	if err != serviceBusy || media {
		return res, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(time.Second):
		return requestOnce(ctx, u, ua, media)
	}
}

func requestOnce(ctx context.Context, u *url.URL, ua string, media bool) (*http.Response, error) {
	if !allowed(u, media) {
		return nil, unavailable
	}
	req, e := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if e != nil {
		return nil, invalid
	}
	req.Header.Set("User-Agent", ua)
	if media {
		req.Header.Set("Referer", site+"/")
	}
	res, e := client.Do(req)
	if e != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %s network failure", transient, u.Host)
	}
	code := res.StatusCode
	if code == 200 || code >= 300 && code < 400 {
		return res, nil
	}
	res.Body.Close()
	if code == 429 || code == 503 && res.Header.Get("Retry-After") != "" {
		return nil, throttle{retryTime(res.Header.Get("Retry-After"))}
	}
	if media && code == 410 {
		return nil, fmt.Errorf("%w: HTTP %d", expired, code)
	}
	if code == 401 {
		return nil, login
	}
	if err := refusal(int64(code)); err != nil {
		return nil, err
	}
	if code == 503 {
		return nil, serviceBusy
	}
	if code >= 500 {
		return nil, fmt.Errorf("%w: %s HTTP %d", transient, u.Host, code)
	}
	return nil, fmt.Errorf("%s: HTTP %d", u.Host, code)
}

// Ignore title examples in scripts and comments. Only the first page title
// describes the document; a note caption is not a refusal.
const tagEnd = `(?:[^"'>]|"[^"]*"|'[^']*')*>`

var titleToken = regexp.MustCompile(`(?is)<!--.*?-->|<script\b` + tagEnd + `.*?</script\s*>|<style\b` + tagEnd + `.*?</style\s*>|<title\b` + tagEnd + `(.*?)</title\s*>|(</head\s*>|<body\b)|<[a-z]` + tagEnd)

func titleProblem(b []byte) error {
	for {
		loc := titleToken.FindSubmatchIndex(b)
		if loc == nil {
			return nil
		}
		if loc[2] >= 0 {
			switch strings.TrimSpace(html.UnescapeString(string(b[loc[2]:loc[3]]))) {
			case "安全验证":
				return challenge
			case "安全限制":
				return restricted
			}
			return nil
		}
		if loc[4] >= 0 {
			return nil
		}
		b = b[loc[1]:]
	}
}

func redirectProblem(u *url.URL) error {
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	switch host {
	case "www.xiaohongshu.com", "xiaohongshu.com", "m.xiaohongshu.com", "xhslink.cn", "xhslink.com", "ci.xiaohongshu.com":
	default:
		if !strings.HasSuffix(host, ".xhscdn.com") {
			return nil
		}
	}
	if strings.HasPrefix(u.Path, "/website-login/error") {
		if strings.TrimSuffix(u.Path, "/") == "/website-login/error" {
			if q, err := url.ParseQuery(u.RawQuery); err == nil && len(q["error_code"]) == 1 {
				return restriction(q.Get("error_code"))
			}
		}
		return restricted
	}
	for _, prefix := range []string{"/website-login/captcha", "/captcha", "/verify", "/security-verification"} {
		if strings.HasPrefix(u.Path, prefix) {
			return challenge
		}
	}
	if (pageInfo{Path: u.Path}).loginPage() {
		return login
	}
	return nil
}

const pageLimit = 8 << 20

func page(ctx context.Context, u *url.URL, ua string) (string, *url.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, e := request(ctx, u, ua, false)
	if e != nil {
		return "", nil, e
	}
	defer r.Body.Close()
	if next, e := r.Location(); e == nil && r.StatusCode != 200 {
		return "", next, redirectProblem(next)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, pageLimit+1))
	if e != nil {
		return "", nil, fmt.Errorf("%w: incomplete page", transient)
	}
	if len(b) > pageLimit {
		return "", nil, errors.New("incomplete or oversized page")
	}
	if e := titleProblem(b); e != nil {
		return "", nil, e
	}
	if short(u) {
		if m := pointer.FindSubmatch(b); m != nil {
			next, e := u.Parse(unescapeURL(string(m[1])))
			if e == nil {
				return "", next, redirectProblem(next)
			}
		}
		return "", nil, invalid
	}
	return string(b), nil, nil
}
func fetch(ctx context.Context, u *url.URL) (Note, error) {
	ctx, cancel := context.WithTimeout(ctx, 32*time.Second)
	defer cancel()
	u, e := resolve(ctx, u)
	if e != nil {
		return Note{}, e
	}
	return detail(ctx, u)
}
func resolve(ctx context.Context, u *url.URL) (*url.URL, error) {
	for i := 0; short(u) && i < 4; i++ {
		_, next, e := page(ctx, u, mobile)
		if e != nil {
			return nil, e
		}
		if next == nil || !allowed(next, false) {
			return nil, invalid
		}
		u = next
	}
	if short(u) {
		return nil, invalid
	}
	return u, nil
}
func detail(ctx context.Context, u *url.URL) (Note, error) {
	match := notePath.FindStringSubmatch(u.Path)
	if match == nil {
		return Note{}, invalid
	}
	id := match[1]
	var preview Note
	mobileQuery := u.RawQuery
	if q := u.Query(); q.Get("xsec_token") != "" && !q.Has("xsec_source") {
		mobileQuery += "&xsec_source=app_share"
	}
	last := unavailable
	emptyMobile := false
	for _, variant := range []struct{ path, ua, query string }{{"/discovery/item/", mobile, mobileQuery}, {"/explore/", desktop, u.RawQuery}} {
		target := &url.URL{Scheme: "https", Host: "www.xiaohongshu.com", Path: variant.path + id, RawQuery: variant.query}
		for i := 0; i < 3; i++ {
			s, next, e := page(ctx, target, variant.ua)
			if errors.Is(e, limited) || errors.Is(e, restricted) || errors.Is(e, challenge) || errors.Is(e, transient) || ctx.Err() != nil {
				return Note{}, e
			}
			if errors.Is(e, login) {
				if preview.ID != "" {
					return preview, nil
				}
				if variant.ua == desktop && emptyMobile {
					return Note{}, shell
				}
				return Note{}, login
			}
			if e != nil {
				last = e
				break
			}
			if next != nil {
				if next.Query().Get("error_code") == "300031" && last == unavailable {
					last = fmt.Errorf("300031: %w", unavailable)
				}
				if !allowed(next, false) || short(next) || notePath.FindStringSubmatch(next.Path)[1] != id {
					break
				}
				if next.String() == target.String() {
					break
				}
				target = next
				continue
			}
			n := parsePage(s, id)
			if n.ID != "" {
				if !n.Preview && n.hasMedia() {
					return n, nil
				}
				if preview.ID == "" || !n.Preview {
					preview = n
				}
			} else if stateStart.MatchString(s) && strings.Contains(s, "\"noteId\":\""+id+"\"") {
				last = changed
			} else if variant.ua == mobile {
				emptyMobile = true
			}
			break
		}
	}
	if preview.ID != "" {
		return preview, nil
	}
	return Note{}, last
}
