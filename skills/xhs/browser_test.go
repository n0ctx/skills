package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	interception "github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/chromedp"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Only used by the test binary. Intercept every page request before navigation.
// A server-issued persistent test cookie must survive a real browser restart.
func fixturePage(ctx context.Context, dir string, mode pageMode, runPage func(context.Context) error) error {
	testBrowser := chrome{chromedp.Flag("use-mock-keychain", true), chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND"), chromedp.Flag("no-proxy-server", true)}
	if mode == windowLogin {
		mode = backgroundPage
	}
	return testBrowser.open(ctx, dir, mode, func(b context.Context) error {
		chromedp.ListenTarget(b, func(ev any) {
			if r, ok := ev.(*interception.EventRequestPaused); ok {
				go func() {
					u, _ := url.Parse(r.Request.URL)
					body := ""
					typ := "text/html; charset=utf-8"
					headers := []*interception.HeaderEntry{{Name: "Cache-Control", Value: "no-store"}}
					switch u.Path {
					case "/login":
						headers = append(headers, &interception.HeaderEntry{Name: "Set-Cookie", Value: "fixture=local; Max-Age=3600; Path=/; Secure; SameSite=Lax"})
					case "/search_result":
						body = `<div class="filter">filter</div><div class="filter-panel"><div class="filters"><span>排序依据</span><div class="tags" onclick="search(1)">最新</div></div><div class="filters"><span>笔记类型</span><div class="tags" onclick="search(1)">图文</div></div></div><div style="height:3000px"></div><script>function search(page){fetch(page===1?'https://so.xiaohongshu.com/api/sns/web/v2/search/notes':'/api/sns/web/v1/search/notes',{method:'POST',body:JSON.stringify({keyword:new URLSearchParams(location.search).get('keyword'),page})}).then(r=>r.json())}search(1);window.onscroll=()=>search(2)</script>`
					case "/api/sns/web/v1/search/notes", "/api/sns/web/v2/search/notes":
						typ = "application/json"
						headers = append(headers, &interception.HeaderEntry{Name: "Access-Control-Allow-Origin", Value: site})
						body = fixtureResponse
						if len(r.Request.PostDataEntries) > 0 {
							raw, _ := base64.StdEncoding.DecodeString(r.Request.PostDataEntries[0].Bytes)
							if strings.Contains(string(raw), `"page":2`) {
								body = strings.ReplaceAll(strings.ReplaceAll(body, `"has_more":true`, `"has_more":false`), `"items":[`, `"items":[`+fixtureCard+`,`)
								body = strings.Replace(body, id, strings.Repeat("b", 24), 1)
							}
						}
					case "/explore/" + strings.Repeat("b", 24):
						body = `<script>window.__INITIAL_STATE__.note={noteDetailMap:{'bbbbbbbbbbbbbbbbbbbbbbbb':{note:{type:'video',desc:'a clip',video:{media:{stream:{h264:[{masterUrl:'https://v.xhscdn.com/video.mp4'}]}}}}}}}</script>`
					case "/explore/" + id:
						if u.Query().Get("xsec_token") == "private+token=" && u.Query().Get("xsec_source") == "pc_search" {
							body = `<meta property="og:title" content="preview"><meta property="og:image" content="https://v.xhscdn.com/a"><script>setTimeout(()=>window.__INITIAL_STATE__.note={noteDetailMap:{'` + id + `':{note:{}}}},500);setTimeout(()=>window.__INITIAL_STATE__.note={noteDetailMap:{'` + id + `':{note:{noteId:'` + id + `',desc:'private caption',imageList:[{url:'https://v.xhscdn.com/a'}]}}}},4100)</script>`
						}
					}
					if strings.HasPrefix(typ, "text/html") {
						body = `<html><body><script>window.__INITIAL_STATE__={user:{userInfo:{value:document.cookie.includes('fixture=local')?{userId:'fixture-user',guest:false}:{guest:true}}}}</script>` + body + `</body></html>`
					}
					switch u.Path {
					case "/login":
						// The phone confirms and the website fetches the account, but the original page stays a guest.
						body = `<canvas class="qrcode-img" width="128" height="128"></canvas><script>const c=document.querySelector('canvas');c.getContext('2d').fillRect(0,0,128,128);const img=new Image();img.className='qrcode-img';img.src=c.toDataURL();c.replaceWith(img);window.__INITIAL_STATE__={user:{userInfo:{value:{guest:true}}}};if(document.visibilityState==='visible')setTimeout(()=>fetch('/api/sns/web/v2/user/me').then(r=>r.json()),800)</script>`
						if os.Getenv("XHS_FIXTURE_EXPIRE") == "1" {
							body += `<script>setTimeout(()=>document.body.innerText='二维码已过期',500)</script>`
						}
					case "/api/sns/web/v2/user/me":
						typ = "application/json"
						body = `{"success":true,"code":0,"data":{"guest":false,"basic_info":{"user_id":"fixture-user"}}}`
					case "/explore":
						if os.Getenv("XHS_FIXTURE_CONFLICT") == "1" {
							body = `<script>window.__INITIAL_STATE__={user:{userInfo:{value:{guest:true}}}};fetch("/api/sns/web/v2/user/me")</script>`
							break
						}
						delay := 700
						if os.Getenv("XHS_FIXTURE_SLOW") == "1" {
							delay = 5200
						}
						body += `<script>const u=window.__INITIAL_STATE__.user;const account=u.userInfo.value;u.userInfo={value:{guest:true}};setTimeout(()=>{u.userInfo={_value:{guest:account.guest,basic_info:{user_id:account.userId}}}},` + fmt.Sprint(delay) + `)</script>`
					}
					headers = append(headers, &interception.HeaderEntry{Name: "Content-Type", Value: typ})
					_ = chromedp.Run(b, interception.FulfillRequest(r.RequestID, 200).WithResponseHeaders(headers).WithBody(base64.StdEncoding.EncodeToString([]byte(body))))
				}()
			}
		})
		if e := chromedp.Run(b, interception.Enable()); e != nil {
			return e
		}
		timeout := 8 * time.Second
		if os.Getenv("XHS_FIXTURE_CONFLICT") == "1" {
			timeout = 2 * time.Second
		}
		timed, cancel := context.WithTimeout(b, timeout)
		defer cancel()
		return runPage(timed)
	})
}

const fixtureCard = `{"id":"` + id + `","model_type":"note","xsec_token":"private+token=","note_card":{"type":"normal","display_title":"test title","user":{"nickname":"A"},"interact_info":{"liked_count":"12"}}}`
const fixtureResponse = `{"success":true,"code":0,"data":{"items":[` + fixtureCard + `],"has_more":true}}`

func TestBrowserChild(t *testing.T) {
	if os.Getenv("XHS_FIXTURE_PROCESS") != "yes" {
		t.Skip()
	}

	withPage = fixturePage
	mock(t, func(r *http.Request) (int, string, string) {
		if r.URL.Path == "/video.mp4" {
			data, err := os.ReadFile(os.Getenv("XHS_FIXTURE_MOVIE"))
			if err != nil {
				t.Fatal(err)
			}
			return 200, "", string(data)
		}
		if r.URL.Host == "v.xhscdn.com" {
			return 200, "", testPNG(t)
		}
		return 200, "", payload
	})
	for i, v := range os.Args {
		if v == "--" {
			if e := run(context.Background(), os.Args[i+1:], os.Stdout); e != nil {
				fmt.Fprintln(os.Stderr, e)
				os.Exit(1)
			}
			os.Exit(0)
		}
	}
	t.Fatal("no arguments")
}
func TestBrowserSession(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("opt in to isolated Chrome fixture")
	}
	isolate(t)
	d := t.TempDir()
	call := func(args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestBrowserChild$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "XHS_FIXTURE_PROCESS=yes")
		started := time.Now()
		out, e := cmd.CombinedOutput()
		label := args[0]
		if strings.HasPrefix(label, "https:") {
			label = "public share"
		} else if strings.HasPrefix(label, "xhs:") {
			label = "read search result"
		}
		t.Logf("fixture: %s %s (%v)", label, strings.Join(args[1:], " "), time.Since(started).Round(time.Millisecond))
		if e != nil || !json.Valid(out) || bytes.Contains(out, []byte("private+token")) || bytes.Contains(out, []byte("fixture-user")) {
			t.Fatalf("%s: %s %v", args[0], out, e)
		}
		return out
	}
	movie := filepath.Join(d, "fixture.mp4")
	if output, e := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "color=size=64x64:rate=10", "-f", "lavfi", "-i", "anullsrc", "-t", "1", "-c:v", "mpeg4", "-c:a", "aac", movie).CombinedOutput(); e != nil {
		t.Fatalf("fixture video: %v %s", e, output)
	}
	t.Setenv("XHS_FIXTURE_MOVIE", movie)
	call(signed, "--download", "--out", t.TempDir())
	call(signed)
	t.Setenv("XHS_FIXTURE_SLOW", "1")
	call("login")
	t.Setenv("XHS_FIXTURE_SLOW", "")
	call("status", "--check")
	var r results
	if json.Unmarshal(call("search", "咖啡", "--sort", "latest", "--type", "image", "--limit", "2"), &r) != nil || len(r.Items) != 2 {
		t.Fatalf("bad results: %+v", r)
	}
	out := call(r.Items[0].Ref, "--download", "--out", d)
	if !bytes.Contains(out, []byte("private caption")) {
		t.Fatal(string(out))
	}
	paths, _ := filepath.Glob(filepath.Join(d, "*", "*.png"))
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	call(r.Items[0].Ref)
	clip := call(r.Items[1].Ref, "--download", "--frames", "2", "--audio", "--out", d)
	for _, file := range []string{"video.mp4", "frame-01.jpg", "frame-02.jpg", "audio.m4a"} {
		if !bytes.Contains(clip, []byte(file)) {
			t.Fatal(string(clip))
		}
	}
	if !bytes.Contains(call(signed, "--anonymous"), []byte(`"text":"caption"`)) {
		t.Fatal("anonymous")
	}
	a := exec.Command(os.Args[0], "-test.run=^TestBrowserChild$", "--", "status", "--check")
	a.Env = append(os.Environ(), "XHS_FIXTURE_PROCESS=yes")
	if e := a.Start(); e != nil {
		t.Fatal(e)
	}
	call("status", "--check")
	if e := a.Wait(); e != nil {
		t.Fatal(e)
	}
	t.Log("verified two CLI processes, image, video, two frames and M4A")
	call("logout")
	call(signed)
}
