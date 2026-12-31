package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAnonymousRefusals(t *testing.T) {
	for _, tc := range []struct {
		code int
		path string
		want error
	}{
		{401, "", login}, {403, "", restricted}, {461, "", challenge}, {471, "", challenge},
		{302, "/login", login}, {302, "/website-login", login}, {302, "/website-login/error", restricted}, {302, "/captcha", challenge}, {302, "/verify", challenge},
	} {
		t.Run(fmt.Sprint(tc.code, tc.path), func(t *testing.T) {
			for _, raw := range []string{signed, "https://xhslink.cn/o/test"} {
				isolate(t)
				calls := 0
				mock(t, func(r *http.Request) (int, string, string) {
					calls++
					if calls > 1 {
						return 200, "", payload
					}
					location := ""
					if tc.path != "" {
						location = site + tc.path
					}
					return tc.code, location, ""
				})
				err := run(context.Background(), []string{raw}, io.Discard)
				if tc.want == login {
					err2 := run(context.Background(), []string{signed, "--refresh"}, io.Discard)
					if !errors.Is(err, limited) || !errors.Is(err2, limited) {
						t.Errorf("%s: login should pause both calls: %v / %v", raw, err, err2)
					}
				} else if !errors.Is(err, tc.want) {
					t.Errorf("%s: got %v, want %v", raw, err, tc.want)
				}
				if calls != 1 {
					t.Errorf("sent %d requests after refusal, want 1 total", calls)
				}
			}
		})
	}
}

func TestAnonymousBlockPage(t *testing.T) {
	for title, want := range map[string]error{"安全限制": restricted, "安全验证": challenge} {
		calls := 0
		mock(t, func(*http.Request) (int, string, string) { calls++; return 200, "", "<title>" + title + "</title>" })
		u, _ := input(signed)
		if _, e := fetch(context.Background(), u); !errors.Is(e, want) || calls != 1 {
			t.Errorf("%s: %v after %d requests", title, e, calls)
		}
	}
}

func TestShortLinkRetarget(t *testing.T) {
	for _, target := range []string{full, full + "?xsec_token=different", signed} {
		c := cache(isolate(t))
		if err := os.MkdirAll(string(c), 0700); err != nil {
			t.Fatal(err)
		}
		u, _ := input("https://xhslink.cn/o/example")
		first, _ := input(signed)
		c.store(Note{ID: id, Text: "old"}, u, first)
		old := time.Now().Add(-time.Hour)
		if err := os.Chtimes(c.key(first), old, old); err != nil {
			t.Fatal(err)
		}
		mock(t, func(r *http.Request) (int, string, string) {
			if short(r.URL) {
				return 302, target, ""
			}
			return 429, "", ""
		})
		for i := 0; i < 2; i++ {
			var b bytes.Buffer
			err := run(context.Background(), []string{u.String()}, &b)
			if target == signed {
				if err != nil || !strings.Contains(b.String(), "stale_at") {
					t.Fatal(err, b.String())
				}
			} else if !errors.Is(err, limited) || b.Len() != 0 {
				t.Errorf("call %d changed target %s reused old token: %v %s", i, target, err, b.String())
			}
		}
	}
}

func TestSignedQueryRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(407))
	for i := 0; i < 128; i++ {
		token := fmt.Sprintf("%x+/=", rng.Uint64())
		q := "xsec_token=" + url.QueryEscape(token) + "&copy=1&notified=yes&source=app"
		for _, raw := range []string{q, strings.ReplaceAll(q, "&", "&amp;")} {
			u, err := input("分享 " + full + "?" + raw + "，复制")
			if err != nil || u.RawQuery != q {
				t.Fatalf("case %d: %v %v; want %s", i, u, err, q)
			}
		}
	}
}
func TestSourceQuery(t *testing.T) {
	const raw = "https://v.xhscdn.com/foo?origin=http://example.org&x=1"
	var a Asset
	a.add(raw, "page")
	if len(a.Sources) != 1 || a.Sources[0].URL != raw {
		t.Fatal(a)
	}
}
func TestStreamOnly(t *testing.T) {
	raw := `{"noteId":"` + id + `","type":"video","video":{"media":{"stream":{"h264":[{"masterUrl":"https://v.xhscdn.com/clip"}]}}}}`
	for _, page := range []string{`{"noteData":{"data":{"note":` + raw + `}}}`, `{"note":{"noteDetailMap":{"alt":{"note":` + raw + `}}}}`} {
		n := parsePage("window.__INITIAL_STATE__="+page, id)
		if n.ID != id || n.Type != "video" || len(n.Video.Sources) != 1 || n.Preview {
			t.Errorf("lost stream-only note: %+v", n)
		}
	}
}
func TestCountAliases(t *testing.T) {
	for i := 0; i < 256; i++ {
		n := parsePage(strings.Replace(payload, `"desc"`, `"interactInfo":{"shareCount":"9","sharedCount":"2"},"desc"`, 1), id)
		if n.Counts["shares"] != "9" {
			t.Fatalf("iteration %d: %v", i, n.Counts)
		}
	}
}

func TestInvalidImageBeforeFetch(t *testing.T) {
	for _, v := range []string{"0", "-1"} {
		isolate(t)
		calls := 0
		mock(t, func(*http.Request) (int, string, string) { calls++; return 200, "", payload })
		err := run(context.Background(), []string{signed, "--image", v, "--out", t.TempDir()}, io.Discard)
		if err == nil || calls != 0 {
			t.Errorf("image %s: %v, %d calls", v, err, calls)
		}
	}
}

func TestParserRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(917))
	for i := 0; i < 256; i++ {
		caption := fmt.Sprintf("雪☃ %x \" undefined new Map([]) \\ \n", rng.Int63())
		data, _ := json.Marshal(caption)
		page := strings.Replace(payload, `"caption"`, string(data), 1)
		if i%2 == 0 {
			page = strings.Replace(page, `"noteData"`, `"other":undefined,"noteData"`, 1)
		}
		if got := parsePage(page, id); got.ID != id || got.Text != caption || got.Preview {
			t.Fatalf("case %d: %v", i, got)
		}
	}
}
