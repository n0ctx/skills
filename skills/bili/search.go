package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dop251/goja"
)

// card is one result. Its ID is a valid argument to bili.
type card struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Date     string `json:"date,omitempty"`
	Duration string `json:"duration,omitempty"`
	Views    int64  `json:"views"`
}

var orders = map[string]string{"general": "", "latest": "pubdate", "plays": "click"}

func searchCommand(ctx context.Context, args []string, w io.Writer) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	limit := fs.Int("limit", 10, "")
	sort := fs.String("sort", "general", "")
	md := fs.Bool("md", false, "")
	words, err := parse(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(w, usage)
		return nil
	}
	if err != nil {
		return err
	}
	order, ok := orders[*sort]
	if len(words) != 1 || strings.TrimSpace(words[0]) == "" || utf8.RuneCountInString(words[0]) > 100 {
		return bad("expected one quoted keyword of at most 100 characters")
	}
	if !ok || *limit < 1 || *limit > 30 {
		return bad("--sort is general, latest or plays; --limit is 1-30")
	}
	cards, err := search(ctx, strings.TrimSpace(words[0]), order)
	if err != nil {
		return err
	}
	cards = cards[:min(*limit, len(cards))]
	if !*md {
		return emit(w, map[string]any{"results": cards})
	}
	for _, c := range cards {
		fmt.Fprintf(w, "- **%s** `%s` · %s · %s · %s · %d views\n", c.Title, c.ID, c.Author, c.Date, c.Duration, c.Views)
	}
	return nil
}

func search(ctx context.Context, keyword, order string) ([]card, error) {
	s, err := openStore()
	if err != nil {
		return nil, err
	}
	q := url.Values{"keyword": {keyword}}
	if order != "" {
		q.Set("order", order)
	}
	key := fmt.Sprintf("search-%x", sha256.Sum256([]byte(q.Encode())))
	var cards []card
	if s.load(key, &cards) {
		return cards, nil
	}
	page, err := s.get(ctx, "https://search.bilibili.com/all?"+q.Encode())
	if err != nil {
		return nil, err
	}
	if cards, err = parseSearch(page, order); err == nil {
		s.save(key, cards)
	}
	return cards, err
}

// The page embeds its results as a script that builds one object. goja runs
// it without any access to files, network or a browser.
const resultsJS = `(()=>{const p=window.__pinia, o=%t;
const r=o?p.searchTypeResponse?.searchTypeResponse?.result:p.searchResponse?.searchAllResponse?.result?.find(x=>x.result_type==='video')?.data;
return JSON.stringify((r||[]).filter(x=>x.bvid&&x.type==='video').map(x=>({id:x.bvid,title:x.title||'',author:x.author||'',
date:Number(x.pubdate)||0,duration:String(x.duration||''),views:Number(x.play)||0})))})()`

var tags = regexp.MustCompile(`</?em[^>]*>`)

func parseSearch(page, order string) ([]card, error) {
	const mark = "window.__pinia="
	i := strings.Index(page, mark)
	if i < 0 {
		return nil, changed
	}
	script, _, ok := strings.Cut(page[i:], "</script>")
	if !ok {
		return nil, changed
	}
	vm := goja.New()
	stop := time.AfterFunc(5*time.Second, func() { vm.Interrupt("timeout") })
	defer stop.Stop()
	out, err := vm.RunString("var window={};" + script + "\n;" + fmt.Sprintf(resultsJS, order != ""))
	if err != nil {
		return nil, changed
	}
	var rows []struct {
		card
		Date int64 `json:"date"`
	}
	if json.Unmarshal([]byte(out.String()), &rows) != nil {
		return nil, changed
	}
	// Bilibili pads even nonsense queries with loose matches, so zero results
	// more likely means a new format than an empty search.
	if len(rows) == 0 {
		return nil, failure{Code: "no_results", Message: "no video results found on the page; Bilibili may have changed its format"}
	}
	cards := make([]card, len(rows))
	for i, r := range rows {
		// Bilibili has answered automated browsers with unsorted, unrelated rows.
		// Its real order drifts a little, as counts and times keep changing.
		if i > 0 && (order == "pubdate" && r.Date > rows[i-1].Date+2*24*3600 || order == "click" && r.Views > rows[i-1].Views*3/2+100) {
			return nil, failure{Code: "not_sorted", Message: "Bilibili did not apply the requested order; use --sort general"}
		}
		r.card.Title = html.UnescapeString(tags.ReplaceAllString(r.Title, ""))
		r.card.Date = date(r.Date)
		cards[i] = r.card
	}
	return cards, nil
}
