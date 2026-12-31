package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const searchHelp = `xhs search 'KEYWORD' [--limit 1..50] [--sort general|latest|likes] [--type all|image|video] [--md] [--refresh]
Requires xhs login. Returns up to 10 notes by default. Read a result with xhs 'REF'.`

type query struct {
	keyword, sort, kind string
	limit               int
	md                  bool
	after               time.Time
}
type card struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Type   string `json:"type"`
	Likes  string `json:"likes,omitempty"`
}

// Only publication can turn a collected target into a public reference.
type candidate struct {
	id, target string
	card
}
type collected struct {
	Items []candidate
	More  bool
}
type hit struct {
	Ref string `json:"ref"`
	card
}
type results struct {
	Items []hit `json:"items"`
	More  bool  `json:"has_more"`
}

var orderLabels = map[string]string{"general": "", "latest": "最新", "likes": "最多点赞"}
var typeLabels = map[string]string{"all": "", "image": "图文", "video": "视频"}

func searchCommand(ctx context.Context, args []string, w io.Writer) error {
	started := time.Now()
	var q query
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.IntVar(&q.limit, "limit", 10, "")
	fs.StringVar(&q.sort, "sort", "general", "")
	fs.StringVar(&q.kind, "type", "all", "")
	refresh := fs.Bool("refresh", false, "")
	fs.BoolVar(&q.md, "md", false, "")
	var anon bool
	fs.BoolVar(&anon, "anonymous", false, "")
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		args = append(args[1:], args[0])
	}
	e := fs.Parse(args)
	if *refresh {
		q.after = started
	}
	if errors.Is(e, flag.ErrHelp) {
		fmt.Fprintln(w, searchHelp)
		return nil
	}
	_, sortOK := orderLabels[q.sort]
	_, typeOK := typeLabels[q.kind]
	q.keyword = strings.TrimSpace(fs.Arg(0))
	if e != nil || !sortOK || !typeOK || fs.NArg() != 1 || q.keyword == "" || q.limit < 1 || q.limit > 50 {
		return errors.New(searchHelp)
	}
	if anon {
		return errors.New("search requires a login; omit --anonymous")
	}
	s, release, e := openSession(ctx, "")
	defer release()
	if e != nil {
		return e
	}
	if s == nil {
		return noSession
	}
	r, e := s.search(ctx, q)
	if e != nil {
		return e
	}
	release()
	if !q.md {
		return json.NewEncoder(w).Encode(r)
	}
	if len(r.Items) == 0 {
		fmt.Fprintln(w, "No results.")
	}
	for _, h := range r.Items {
		fmt.Fprintf(w, "- %s · %s · %s", strings.Join(strings.Fields(h.Title), " "), strings.Join(strings.Fields(h.Author), " "), h.Type)
		if h.Likes != "" {
			fmt.Fprintf(w, " · %s likes", h.Likes)
		}
		fmt.Fprintf(w, " · `%s`\n", h.Ref)
	}
	return nil
}

// One short-lived snapshot per profile; never persist keywords or signed
// targets here. The session lease covers both lookup and publication.
type searchSnapshot struct {
	Key    string
	At     time.Time
	Result results
}

func (s *session) cachedSearch(path, key string, q query) (results, bool) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 1<<20 {
		return results{}, false
	}
	b, err := os.ReadFile(path)
	var snap searchSnapshot
	if err != nil || json.Unmarshal(b, &snap) != nil || snap.Key != key {
		return results{}, false
	}
	if !fresh(snap.At, 30*time.Second, q.after) {
		return results{}, false
	}
	r := snap.Result
	if r.Items == nil || len(r.Items) > q.limit || len(r.Items) == 0 && r.More {
		return results{}, false
	}
	for _, h := range r.Items {
		if _, err := s.reference(h.Ref); err != nil {
			return results{}, false
		}
	}
	return r, true
}

func (s *session) search(ctx context.Context, q query) (results, error) {
	key := fingerprint(fmt.Sprintf("%d:%s:%s:%s", q.limit, q.sort, q.kind, q.keyword))
	path := s.home().path("last-search")
	if r, ok := s.cachedSearch(path, key, q); ok {
		return r, nil
	}
	var page collected
	e := withTraffic(ctx, false, func() error {
		return s.readPage(ctx, func(b context.Context) error {
			var err error
			page, err = s.collect(b, q)
			return err
		})
	})
	if e != nil {
		return results{}, e
	}
	return s.publishSearch(path, key, page)
}

func (s *session) publishSearch(path, key string, page collected) (results, error) {
	r := results{Items: make([]hit, 0, len(page.Items)), More: page.More}
	refs := s.references()
	if os.MkdirAll(string(refs), 0700) != nil {
		return results{}, stateFailure
	}
	for _, h := range page.Items {
		// Repeated searches for the exact same signed target share a file.
		// Never rebind an older reference when the site rotates its token.
		name := fingerprint(s.Dir + "\x00" + h.target)[:32]
		if refs.write(refs.path(name), h.target) != nil {
			return results{}, stateFailure
		}
		r.Items = append(r.Items, hit{Ref: "xhs:" + name, card: h.card})
	}

	if s.home().write(path, searchSnapshot{key, time.Now(), r}) != nil {
		return results{}, stateFailure
	}
	return r, nil
}

func (s *session) references() cache { return cache(s.home().path("refs")) }

var refPattern = regexp.MustCompile(`^xhs:[a-f0-9]{32}$`)

func (s *session) resolveInput(raw string) (*url.URL, error) {
	if refPattern.MatchString(raw) {
		return s.reference(raw)
	}
	return input(raw)
}

// Older releases used random names. Resolve both formats by their stored
// mapping, never by recomputing a name or substituting a newer token.
func (s *session) reference(ref string) (*url.URL, error) {
	if s == nil || !refPattern.MatchString(ref) {
		return nil, staleRef
	}
	b, e := os.ReadFile(s.references().path(ref[4:]))
	var raw string
	if e != nil || json.Unmarshal(b, &raw) != nil {
		return nil, staleRef
	}
	u, e := url.Parse(raw)
	if e != nil || !allowed(u, false) || short(u) {
		return nil, staleRef
	}
	return u, nil
}

type searchItem struct {
	ID     string `json:"id"`
	Model  string `json:"model_type"`
	Token  string `json:"xsec_token"`
	Source string `json:"xsec_source"`
	Card   struct {
		ID     string                    `json:"note_id"`
		Token  string                    `json:"xsec_token"`
		Source string                    `json:"xsec_source"`
		Type   string                    `json:"type"`
		Title  string                    `json:"display_title"`
		User   struct{ Nickname string } `json:"user"`
		Counts struct {
			Likes any `json:"liked_count"`
		} `json:"interact_info"`
	} `json:"note_card"`
}

var noteID = regexp.MustCompile(`^[a-f0-9]{24}$`)

func parseSearch(body []byte) (collected, error) {
	var envelope struct{ Code *int }
	var out collected
	if json.Unmarshal(body, &envelope) != nil || envelope.Code == nil {
		return out, formatFailure
	}
	switch code := *envelope.Code; code {
	case -100, -101:
		return out, failure{"login_required", "search rejected the session; check xhs status --check before signing in again"}
	case 0:
	default:
		if code > 0 {
			return out, restriction(fmt.Sprint(code))
		}
		return out, failure{"search_refused", "search refused by Xiaohongshu; stop before retrying"}
	}
	var v struct {
		Success bool
		Data    *struct {
			Items []searchItem
			More  *bool `json:"has_more"`
		}
	}
	if decodeCounts(body, &v) != nil || !v.Success || v.Data == nil || v.Data.More == nil {
		return out, formatFailure
	}
	out.More = *v.Data.More
	for _, item := range v.Data.Items {
		if item.Model != "note" && item.Model != "" {
			continue
		}
		c := item.Card
		id := item.ID
		if id == "" {
			id = c.ID
		}
		if !noteID.MatchString(id) || c.ID != "" && c.ID != id {
			return out, formatFailure
		}
		token, source := item.Token, item.Source
		if token == "" {
			token = c.Token
		}
		if token == "" {
			return out, formatFailure
		}
		if source == "" {
			source = c.Source
		}
		if source == "" {
			source = "pc_search"
		}
		h := candidate{card: card{Title: c.Title, Author: c.User.Nickname, Type: c.Type}, id: id, target: site + "/explore/" + id + "?" + url.Values{"xsec_token": {token}, "xsec_source": {source}}.Encode()}
		switch h.Type {
		case "normal", "image":
			h.Type = "image"
		case "video":
		default:
			return out, formatFailure
		}
		switch n := c.Counts.Likes.(type) {
		case string:
			h.Likes = n
		case json.Number:
			h.Likes = n.String()
		}
		out.Items = append(out.Items, h)
	}
	if len(out.Items) == 0 && (out.More || len(v.Data.Items) > 0) {
		return out, formatFailure
	}
	return out, nil
}
