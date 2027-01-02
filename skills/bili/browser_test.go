package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/chromedp/chromedp"
)

// TestSubtitlesInChrome runs real Chrome against a local copy of the site's
// shape. Each case replaces one reply; refusals come without CORS headers.
func TestSubtitlesInChrome(t *testing.T) {
	type reply struct {
		path   string
		status int
		body   string
	}
	const player, nav, file = "/x/player/wbi/v2", "/x/web-interface/nav", "/bfs/ai_subtitle/prod/12x"
	cases := []struct {
		name string
		reply
		want string // subtitle status, or "refused"
	}{
		{"normal", reply{}, "ok"},
		{"none", reply{player, 200, `{"code":0,"data":{"aid":1,"cid":2,"subtitle":{"subtitles":[]}}}`}, "none"},
		{"other video", reply{player, 200, `{"code":0,"data":{"aid":1,"cid":2,"subtitle":{"subtitles":[{"lan":"ai-zh","subtitle_url":"//aisubtitle.hdslb.com/bfs/ai_subtitle/prod/99x"}]}}}`}, "unavailable"},
		{"no list", reply{player, 200, `{"code":0,"data":{"aid":1,"cid":2}}`}, "unavailable"},
		{"signed out", reply{nav, 200, `{"code":-101,"data":{"isLogin":false}}`}, "login_required"},
		{"nav risk", reply{nav, 200, `{"code":-352,"data":{}}`}, "refused"},
		{"player risk", reply{player, 200, `{"code":-412}`}, "refused"},
		{"page 403", reply{"/video/", 403, ""}, "refused"},
		{"page 412", reply{"/video/", 412, ""}, "refused"},
		{"nav 403", reply{nav, 403, ""}, "refused"},
		{"player 412", reply{player, 412, ""}, "refused"},
		{"player 429", reply{player, 429, ""}, "refused"},
		{"file 403", reply{file, 403, ""}, "refused"},
		{"file 429", reply{file, 429, ""}, "refused"},
		{"image 403", reply{"/x.png", 403, ""}, "ok"},
	}
	id := func(i int) string { return fmt.Sprintf("BV1xx411c7%02d", i) }
	var mu sync.Mutex
	pages, reports := map[string]int{}, 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "history") || strings.Contains(r.URL.Path, "click-interface") {
			mu.Lock()
			reports++
			mu.Unlock()
		}
		var c reply
		key := r.URL.Query().Get("case")
		if strings.HasPrefix(r.URL.Path, "/video/") {
			key = strings.Split(r.URL.Path, "/")[2]
			mu.Lock()
			pages[key]++
			mu.Unlock()
		}
		for i := range cases {
			if id(i) == key {
				c = cases[i].reply
			}
		}
		if c.path != "" && strings.HasPrefix(r.URL.Path, c.path) {
			if c.status == 200 {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}
			w.WriteHeader(c.status)
			fmt.Fprint(w, c.body)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		switch {
		case strings.HasPrefix(r.URL.Path, "/video/"):
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<img src="https://i0.hdslb.com/x.png?case=%[1]s"><script>window.__INITIAL_STATE__={videoData:{aid:1,bvid:"%[1]s",pages:[{cid:2}]}};
for(const p of ["x/web-interface/nav","x/player/wbi/v2","x/click-interface/web/heartbeat","x/v2/history/report"])fetch("https://api.bilibili.com/"+p+"?case=%[1]s").catch(()=>{})</script>`, key)
		case r.URL.Path == nav:
			fmt.Fprint(w, `{"code":0,"data":{"isLogin":true}}`)
		case r.URL.Path == player:
			fmt.Fprintf(w, `{"code":0,"data":{"aid":1,"cid":2,"subtitle":{"subtitles":[{"lan":"ai-zh","subtitle_url":"//aisubtitle.hdslb.com%s?case=%s"}]}}}`, file, key)
		case r.URL.Path == file:
			fmt.Fprint(w, `{"body":[{"from":0,"to":2,"content":"hello"}]}`)
		}
	}))
	defer srv.Close()
	old := extraChrome
	defer func() { extraChrome = old }()
	extraChrome = []chromedp.ExecAllocatorOption{chromedp.Flag("use-mock-keychain", true), chromedp.Flag("ignore-certificate-errors", true),
		chromedp.Flag("host-resolver-rules", "MAP * "+srv.Listener.Addr().String())}
	oldKeychain := keychainOpen
	keychainOpen = func(context.Context) bool { return true } // Chrome uses a mock one here
	defer func() { keychainOpen = oldKeychain }()
	slots := make(chan struct{}, 4)
	t.Run("cases", func(t *testing.T) {
		for i, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				slots <- struct{}{}
				defer func() { <-slots }()
				st, err := newStore(t.TempDir(), nil)
				if err != nil {
					t.Fatal(err)
				}
				sess := &session{dir: t.TempDir(), SignedIn: true}
				r, err := st.loadSubtitles(context.Background(), sess, &Video{ID: id(i), Part: 1, Duration: 10}, "")
				if err != nil && code(err) != "refused" {
					t.Fatal(err)
				}
				got := r.Subtitles.Status
				if err != nil {
					got = "refused"
				}
				mu.Lock()
				loads := pages[id(i)]
				mu.Unlock()
				if got != c.want || loads != 1 {
					if r.Subtitles.Message == noChrome.Message {
						t.Skip("Chrome not installed")
					}
					t.Fatalf("got %q after %d loads, want %q: %+v %v", got, loads, c.want, r.Subtitles, err)
				}
				if g, err := st.gate(); err != nil || (g.Reason != "") != (c.want == "refused") {
					t.Fatalf("gate %+v %v", g, err)
				}
				_ = os.RemoveAll(sess.dir)
			})
		}
	})
	if reports != 0 {
		t.Errorf("%d watch-history reports reached the site", reports)
	}
}
