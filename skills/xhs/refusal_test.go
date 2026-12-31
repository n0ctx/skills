package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/network"
)

func TestRefusalVariants(t *testing.T) {
	for _, tc := range []struct {
		where, body string
		want        error
	}{
		{"https://WWW.XIAOHONGSHU.COM/verify", "", challenge},
		{"https://www.xiaohongshu.com:443/login", "", login},
		{"", "<title>&#23433;全验证</title>", challenge},
		{"", `<head><meta content='<body>'><title>安全验证</title></head>`, challenge},
		{"", `<meta content='<title>安全验证</title>'><title>normal</title>` + payload, nil},
		{"", "<title>安全验证</title >", challenge},
		{"", `<script>let text="<title>安全验证</title>"</script><title>normal</title>` + payload, nil},
		{"", `<!-- <title>安全限制</title> -->` + payload, nil},
	} {
		calls := 0
		mock(t, func(*http.Request) (int, string, string) {
			calls++
			if calls > 1 {
				return 200, "", payload
			}
			if tc.where != "" {
				return 302, tc.where, ""
			}
			return 200, "", tc.body
		})
		u, _ := input(signed)
		n, err := fetch(context.Background(), u)
		if !errors.Is(err, tc.want) || calls != 1 || err == nil && n.Text != "caption" {
			t.Errorf("%s %.45s: calls=%d err=%v", tc.where, tc.body, calls, err)
		}
	}
}

func TestMediaChallenge(t *testing.T) {
	for _, code := range []int{461, 471} {
		for _, live := range []bool{false, true} {
			isolate(t)
			calls := 0
			mock(t, func(*http.Request) (int, string, string) {
				calls++
				if calls == 1 {
					return code, "", ""
				}
				return 404, "", ""
			})
			a := picture(imageData{FileID: "notes_pre_post/abcdefgh"})
			a.Live = []Source{{"https://v.xhscdn.com/clip", "stream"}}
			out := t.TempDir()
			_, err := save(context.Background(), Note{ID: id, Type: "image", Images: []Asset{a}}, options{live: live, maxMiB: 1, out: out})
			files, _ := os.ReadDir(out)
			if !errors.Is(err, challenge) || calls != 1 || len(files) != 0 {
				t.Errorf("live=%t code=%d: calls=%d err=%v", live, code, calls, err)
			}
		}
	}
}

func TestMediaRefusalPage(t *testing.T) {
	for _, tc := range []struct {
		status    int
		loc, body string
		want      error
	}{
		{302, "/verify", "", challenge},
		{302, "/login", "", login},
		{302, site + "/verify", "", challenge},
		{302, site + "/login", "", login},
		{200, "", "<html><head><title>安全限制</title></head></html>", restricted},
		{200, "", "<!DOCTYPE html><head>" + strings.Repeat(" ", 600) + "<title>安全验证</title></head>", challenge},
	} {
		isolate(t)
		calls := 0
		mock(t, func(*http.Request) (int, string, string) {
			calls++
			if calls == 1 {
				return tc.status, tc.loc, tc.body
			}
			return 200, "", testPNG(t)
		})
		a := picture(imageData{FileID: "notes_pre_post/abcdefgh"})
		_, err := save(context.Background(), Note{ID: id, Type: "image", Images: []Asset{a}}, options{download: true, maxMiB: 1, out: t.TempDir()})
		if !errors.Is(err, tc.want) || calls != 1 {
			t.Errorf("status %d: calls=%d err=%v", tc.status, calls, err)
		}
	}
}
func TestEarlyRefusal(t *testing.T) {
	for _, extra := range []bool{true, false} {
		w := new(searchWatch)
		w.event(&network.EventRequestWillBeSent{RequestID: "current", Request: &network.Request{Method: "POST", URL: site + "/api/sns/web/v2/search/notes"}})
		if extra {
			w.event(&network.EventResponseReceivedExtraInfo{RequestID: "current", StatusCode: 401})
			w.event(&network.EventLoadingFailed{RequestID: "current"})
		} else {
			w.event(&network.EventResponseReceived{RequestID: "current", Response: &network.Response{Status: 401}})
		}
		if r := w.snapshot(); r.status != 401 || !r.done {
			t.Errorf("extra=%t: %+v", extra, r)
		}
	}
}

func TestInvalidCombinations(t *testing.T) {
	isolate(t)
	calls := 0
	mock(t, func(*http.Request) (int, string, string) { calls++; return 200, "", payload })
	for _, bad := range [][]string{{"--frames", "0"}, {"--image", "1", "--frames", "2"}, {"--live", "--audio"}} {
		if err := run(context.Background(), append([]string{signed}, bad...), io.Discard); err == nil || calls != 0 {
			t.Errorf("%v: %v, %d calls", bad, err, calls)
		}
	}
}

func TestQueryPunctuation(t *testing.T) {
	for _, text := range []string{"https://xhslink.cn/o/abcd:复制", "https://xhslink.cn/o/abcd,copy", "https://xhslink.cn/o/abcd!复制"} {
		if u, err := input(text); err != nil || u.Path != "/o/abcd" {
			t.Errorf("bad path: %v %v", u, err)
		}
	}
	for _, token := range []string{"abc!", "abc.", "abc,", "abc)", "abc'123", "abc@xyz", "abc*xyz"} {
		raw := full + "?xsec_token=" + token
		if u, err := input(raw); err != nil || u.String() != raw {
			t.Errorf("lost punctuation in %q: %v %v", token, u, err)
		}
	}
	q := "xsec_token=a:b&copy=1&notified=yes"
	u, err := input(full + "?" + q)
	if err != nil || u.RawQuery != q {
		t.Errorf("truncated query: %v %v", u, err)
	}
	img := "https://v.xhscdn.com/image?" + q
	n := parsePage(`<meta property="og:title" content="caption"><meta property="og:image" content="`+img+`">`, id)
	if len(n.Images) != 1 || n.Images[0].Sources[0].URL != img {
		t.Errorf("corrupted preview: %+v", n)
	}
}

func TestExactCounts(t *testing.T) {
	for _, num := range []string{"1000000", "9007199254740993"} {
		r, e := parseSearch([]byte(strings.Replace(fixtureResponse, `"12"`, num, 1)))
		if e != nil || len(r.Items) != 1 || r.Items[0].Likes != num {
			t.Errorf("likes %s: %+v %v", num, r, e)
		}
		isolate(t)
		mock(t, func(*http.Request) (int, string, string) {
			return 200, "", strings.Replace(payload, `"desc"`, `"interactInfo":{"likedCount":`+num+`},"desc"`, 1)
		})
		for i := 0; i < 2; i++ {
			var b bytes.Buffer
			if e := run(context.Background(), []string{signed}, &b); e != nil || !strings.Contains(b.String(), `"likes":`+num) {
				t.Errorf("pass %d: %s, %v", i, b.String(), e)
			}
		}
	}
}
