package main

import (
	"context"
	"encoding/json"
	"errors"
	cinput "github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"net/url"
	"sync"
)

// Observe only the site's own note-search responses. A later request supersedes
// earlier completions (including errors and empty pages).
type searchReply struct {
	id     network.RequestID
	status int64
	done   bool
}
type searchWatch struct {
	mu     sync.Mutex
	latest searchReply
}

func (w *searchWatch) snapshot() searchReply { w.mu.Lock(); defer w.mu.Unlock(); return w.latest }

// Observe only the website's HTTPS note search, never a URL mentioned in a query.
// Both the dedicated search service and older web clients are supported.
func noteSearchEndpoint(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Host {
	case "so.xiaohongshu.com", "www.xiaohongshu.com", "edith.xiaohongshu.com":
	default:
		return false
	}
	switch u.EscapedPath() {
	case "/api/sns/web/v1/search/notes", "/api/sns/web/v2/search/notes":
		return true
	}
	return false
}
func (w *searchWatch) event(event any) {
	w.mu.Lock()
	defer w.mu.Unlock()
	r := &w.latest
	switch v := event.(type) {
	case *network.EventRequestWillBeSent:
		if v.Request.Method == "POST" && noteSearchEndpoint(v.Request.URL) {
			*r = searchReply{id: v.RequestID}
		}
	case *network.EventResponseReceived:
		if r.id == v.RequestID && !r.done {
			r.status = v.Response.Status
			r.done = refusal(r.status) != nil
		}
	case *network.EventResponseReceivedExtraInfo:
		// On CORS failures Chrome may deliver only the extra headers.
		if r.id == v.RequestID && refusal(v.StatusCode) != nil {
			r.status = v.StatusCode
			r.done = true
		}
	case *network.EventLoadingFinished:
		if r.id == v.RequestID {
			r.done = true
		}
	case *network.EventLoadingFailed:
		if r.id == v.RequestID {
			if refusal(r.status) == nil {
				r.status = 0
			}
			r.done = true
		}
	}
}
func (s *session) nextPage(b context.Context, w *searchWatch, keyword string, pageNo int, previous network.RequestID) (collected, error) {
	var out collected
	var parsed network.RequestID
	e := waitPage(b, func(p pageInfo) (bool, error) {
		if e := s.check(p); e != nil {
			return false, e
		}
		r := w.snapshot()
		if !r.done || r.id == previous {
			return false, nil
		}
		if err := refusal(r.status); err != nil {
			return false, err
		}
		switch r.status {
		case 0:
			return false, webFailure
		case 200:
		default:
			if r.status >= 500 {
				return false, webFailure
			}
			return false, formatFailure
		}
		// Refusals can arrive in an HTTP 200 before account hydration.
		// Parse each completed request once, but never publish guest results.
		if parsed == r.id {
			return !p.Guest && p.User != "", nil
		}
		var req struct {
			Keyword string
			Page    int
		}
		var body []byte
		e := chromedp.Run(b, chromedp.ActionFunc(func(ctx context.Context) error {
			data, err := network.GetRequestPostData(r.id).Do(ctx)
			if err != nil || json.Unmarshal([]byte(data), &req) != nil || req.Keyword != keyword || req.Page != pageNo {
				return formatFailure
			}
			body, err = network.GetResponseBody(r.id).Do(ctx)
			return err
		}))
		if w.snapshot().id != r.id {
			return false, nil
		}
		if e != nil {
			return false, formatFailure
		}
		out, e = parseSearch(body)
		parsed = r.id
		return !p.Guest && p.User != "", e
	})
	var f failure
	if errors.As(e, &f) && f.Code == "page_timeout" {
		r := w.snapshot()
		switch {
		case r.id == previous:
			return collected{}, failure{"search_not_observed", "no matching note search request observed; check for website changes"}
		case !r.done:
			return collected{}, failure{"search_timeout", "note search did not finish; session not cleared"}
		default:
			return collected{}, failure{"search_unconfirmed", "search completed but page or account could not be confirmed"}
		}
	}
	if e != nil {
		return collected{}, e
	}
	return out, nil
}
func filterPage(b context.Context, group, label string) error {
	var xy []float64
	e := chromedp.Run(b, chromedp.Evaluate(`(()=>{const r=document.querySelector('div.filter')?.getBoundingClientRect();return r?[r.x+r.width/2,r.y+r.height/2]:[]})()`, &xy))
	if e != nil || len(xy) != 2 || chromedp.Run(b, chromedp.MouseEvent(cinput.MouseMoved, xy[0], xy[1])) != nil {
		return formatFailure
	}
	// Both literals come exclusively from the CLI's closed set of supported filters.
	js := `(()=>{for(const row of document.querySelectorAll('div.filter-panel div.filters')){if(row.querySelector(':scope > span')?.innerText.trim()!=='` + group + `')continue;for(const el of row.querySelectorAll('div.tags')){if(el.innerText.trim()==='` + label + `'&&el.getClientRects().length){el.click();return true}}}return false})()`
	if chromedp.Run(b, chromedp.Poll(js, nil, chromedp.WithPollingTimeout(4e9))) != nil {
		return failure{"filter_failed", "could not apply search filter"}
	}
	return nil
}
func (s *session) collect(b context.Context, q query) (collected, error) {
	w := new(searchWatch)
	chromedp.ListenTarget(b, w.event)
	out := collected{Items: []candidate{}}
	if chromedp.Run(b, network.Enable()) != nil {
		return out, webFailure
	}
	if e := visit(b, site+"/search_result?source=web_explore_feed&keyword="+url.QueryEscape(q.keyword)); e != nil {
		return out, e
	}
	part, e := s.nextPage(b, w, q.keyword, 1, "")
	if e != nil {
		return out, e
	}
	for _, f := range [][2]string{{"排序依据", orderLabels[q.sort]}, {"笔记类型", typeLabels[q.kind]}} {
		if f[1] == "" {
			continue
		}
		prev := w.snapshot().id
		if e = filterPage(b, f[0], f[1]); e != nil {
			return out, e
		}
		part, e = s.nextPage(b, w, q.keyword, 1, prev)
		if e != nil {
			return out, e
		}
	}
	seen := map[string]bool{}
	for pageNo := 1; ; pageNo++ {
		before := len(out.Items)
		for _, h := range part.Items {
			if seen[h.id] {
				continue
			}
			if q.kind != "all" && q.kind != h.Type {
				return out, formatFailure
			}
			if len(out.Items) == q.limit {
				out.More = true
				return out, nil
			}
			seen[h.id] = true
			out.Items = append(out.Items, h)
		}
		if len(out.Items) == q.limit {
			out.More = part.More
			return out, nil
		}
		if !part.More {
			return out, nil
		}
		if before == len(out.Items) || pageNo >= 5 {
			return out, failure{"incomplete_search", "search did not progress or reached the page limit; narrow the query"}
		}
		prev := w.snapshot().id
		if chromedp.Run(b, chromedp.Evaluate(`window.scrollTo(0,document.documentElement.scrollHeight)`, nil)) != nil {
			return out, webFailure
		}
		part, e = s.nextPage(b, w, q.keyword, pageNo+1, prev)
		if e != nil {
			return out, e
		}
	}
}
