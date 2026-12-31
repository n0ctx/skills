package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	interception "github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/chromedp"
)

// Run real page JS and the production CDP listeners, including pre-hydration
// guest frames. No ContinueRequest: even a missing fixture stays offline.
func fixturePage(ctx context.Context, dir string, mode pageMode, runPage func(context.Context) error) error {
	testBrowser := chrome{chromedp.Flag("use-mock-keychain", true), chromedp.Flag("password-store", "basic"), chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND"), chromedp.Flag("no-proxy-server", true)}
	launchMode := mode
	if mode == windowLogin {
		launchMode = backgroundPage
	}
	scene := os.Getenv("XHS_SCENE")
	return testBrowser.open(ctx, dir, launchMode, func(b context.Context) error {
		if strings.HasPrefix(scene, "batch") {
			info := chromedp.FromContext(b)
			marker := fmt.Sprintf("%d %s\n", info.Browser.Process().Pid, info.Target.TargetID)
			file, err := os.OpenFile("batch-pages", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			_, err = file.WriteString(marker)
			file.Close()
			if err != nil {
				return err
			}
		}
		mismatch := make(chan error, 1)
		chromedp.ListenTarget(b, func(ev any) {
			if r, ok := ev.(*interception.EventRequestPaused); ok {
				go func() {
					body, status := browserReply(scene, mode, r)
					if status == 0 {
						select {
						case mismatch <- errors.New(body):
						default:
						}
						body, status = "<title>安全限制</title>", 400
					}
					typ := "text/html; charset=utf-8"
					headers := []*interception.HeaderEntry{{Name: "Cache-Control", Value: "no-store"}}
					u, _ := url.Parse(r.Request.URL)
					if status == 302 {
						headers = append(headers, &interception.HeaderEntry{Name: "Location", Value: body})
						body = ""
					}
					if scene == "service-busy" && status == 503 {
						headers = append(headers, &interception.HeaderEntry{Name: "Retry-After", Value: "3600"})
					}
					if u.Path == "/login" {
						headers = append(headers, &interception.HeaderEntry{Name: "Set-Cookie", Value: "fixture=local; Max-Age=3600; Path=/; Secure; SameSite=Lax"})
					}
					if strings.HasPrefix(u.Path, "/api/") {
						typ = "application/json"
						headers = append(headers, &interception.HeaderEntry{Name: "Access-Control-Allow-Origin", Value: "https://www.xiaohongshu.com"})
					}
					headers = append(headers, &interception.HeaderEntry{Name: "Content-Type", Value: typ})
					_ = chromedp.Run(b, interception.FulfillRequest(r.RequestID, status).WithResponseHeaders(headers).WithBody(base64.StdEncoding.EncodeToString([]byte(body))))
				}()
			}
		})
		if err := chromedp.Run(b, interception.Enable()); err != nil {
			return err
		}
		timeout := 8 * time.Second
		if scene == "verify-guest" {
			timeout = 3 * time.Second
		}
		if os.Getenv("XHS_FIXTURE_CONFLICT") == "1" || scene == "moved" || scene == "guest" || scene == "denied" || scene == "blocked" || scene == "unauthorized" {
			timeout = 2 * time.Second
		}
		timed, cancel := context.WithTimeout(b, timeout)
		defer cancel()
		err := runPage(timed)
		select {
		case problem := <-mismatch:
			return problem
		default:
			return err
		}
	})
}

func browserReply(scene string, mode pageMode, r *interception.EventRequestPaused) (string, int64) {
	u, _ := url.Parse(r.Request.URL)
	if u.Scheme != "https" || u.Host != "www.xiaohongshu.com" && u.Host != "so.xiaohongshu.com" {
		return "", 404
	}
	if strings.HasPrefix(scene, "redirect:") && (u.Path == "/search_result" || u.Path == "/explore") {
		return "/website-login/error?error_code=" + strings.TrimPrefix(scene, "redirect:") + "&error_msg=never-log-message&uuid=never-log-id&keyword=never-log-query", 302
	}
	switch u.Path {
	case "/website-login/error":
		if u.Query().Get("deny") == "1" {
			return "", 403
		}
		return "<title>安全限制</title>", 200
	case "/login":
		if mode != remoteLogin {
			return "offline replay: only headless login should request the standalone login page", 0
		}
		body := sample("login.html")
		if os.Getenv("XHS_FIXTURE_EXPIRE") == "1" {
			body += `<script>setTimeout(()=>document.body.innerText='二维码已过期',500)</script>`
		}
		return body, 200
	case "/api/sns/web/v2/user/me":
		if (scene == "double" || scene == "device") && u.Query().Has("first") {
			return `{"code":0,"success":true,"data":{"guest":true,"user_id":"never-log-user"}}`, 200
		}
		return sample("me.json"), 200
	case "/api/sns/web/v1/login/qrcode/status":
		return `{"token":"never-log-payload"}`, 200
	case "/api/sns/web/v1/search/notes", "/api/sns/web/v2/search/notes":
		if scene == "empty" {
			return `{"code":0,"success":true,"data":{"items":[],"has_more":false}}`, 200
		}
		if scene == "duplicates" {
			return `{"code":0,"success":true,"data":{"items":[` + fixtureCard + `,` + fixtureCard + `],"has_more":false}}`, 200
		}
		if scene == "unknown-refusal" {
			return `{"code":319999,"data":false}`, 200
		}
		if scene == "guest-refusal" {
			return `{"code":300012,"success":false,"data":"not a result page"}`, 200
		}
		if scene == "expired" {
			return "{}", 401
		}
		if scene == "restricted" {
			return "{}", 403
		}
		if scene == "drift" {
			return `{"code":0,"success":true,"data":{"items":[{"model_type":"note","id":"1234567890abcdef12345678","card_v3":{}}],"has_more":false}}`, 200
		}
		if len(r.Request.PostDataEntries) != 1 {
			return "", 400
		}
		raw, _ := base64.StdEncoding.DecodeString(r.Request.PostDataEntries[0].Bytes)
		var q struct {
			Keyword        string
			Page           int
			Latest, Images bool
		}
		if json.Unmarshal(raw, &q) != nil || q.Keyword != "咖啡 + 茶" {
			return "", 400
		}
		if !q.Latest || !q.Images {
			return sample("video.json"), 200
		}
		if q.Page == 2 {
			return sample("page2.json"), 200
		}
		return sample("page1.json"), 200
	}
	if scene == "denied" {
		return "<title>Denied</title>", 403
	}
	if scene == "service-busy" {
		return "<title>Busy</title>", 503
	}
	if scene == "blocked" {
		return "<title>Wait</title>", 429
	}
	if scene == "unauthorized" {
		return "<title>Unauthorized</title>", 401
	}
	account := "fixture-user"
	delay := 0
	var body string
	switch u.Path {
	case "/explore":
		if scene == "verify-guest" {
			return sample("login.html"), 200
		}
		if os.Getenv("XHS_FIXTURE_CONFLICT") == "1" {
			return `<script>window.__INITIAL_STATE__={user:{userInfo:{value:{guest:true}}}};fetch("/api/sns/web/v2/user/me")</script>`, 200
		}
		if mode == windowLogin {
			// The homepage shows a single login dialog to a new visitor.
			// Only the simulated confirmation persists the fixture cookie.
			body = `<dialog>登录</dialog><script>
 if (!document.cookie.includes('fixture=local')) {
   const dialog = document.querySelector('dialog')
   dialog.showModal()
   setTimeout(async () => {
     const me = await fetch('/api/sns/web/v2/user/me').then(r => r.json())
     if (!me.success || me.data.guest) return
     document.cookie = 'fixture=local; Max-Age=3600; Path=/; Secure; SameSite=Lax'
     user.userInfo = {value:me.data}
     dialog.close()
   }, 800)
 }
 </script>`
		}
		if mode == windowLogin && (scene == "double" || scene == "device") {
			body = sample("double-login.html")
			if scene == "device" {
				body = strings.Replace(body, "dialog.showModal() }, 700)", "dialog.className='r-captcha-modal'; dialog.showModal() }, 700)", 1)
			}
		}
		if scene == "mismatch" {
			account = "unrelated"
		}
		if scene == "slow" {
			delay = 5200
		}
	case "/search_result":
		body = sample("search.html")
		if scene == "moved" {
			body = strings.ReplaceAll(body, "/v2/search/notes", "/v3/search/notes")
		}
		if scene == "filters" {
			delay = 650
		}
	case "/explore/1234567890abcdef12345678":
		if problem := referenceMismatch(u, "private+token=", "pc_search"); problem != "" {
			return problem, 0
		}
		if scene == "verify" {
			return "<title>安全验证</title>", 200
		}
		delay = 650
		body = sample("detail.html")
		if scene == "changed" {
			account = "unrelated"
		}
	case "/explore/bbbbbbbbbbbbbbbbbbbbbbbb":
		if scene == "batch-stop" {
			return "", 403
		}
		if problem := referenceMismatch(u, "clip/token", "fixture_video"); problem != "" {
			return problem, 0
		}
		if scene == "verify" {
			return "<title>安全验证</title>", 200
		}
		body = sample("clip.html")
	default:
		return "", 404
	}
	if scene == "guest" || scene == "guest-refusal" {
		return `<script>window.__INITIAL_STATE__={user:{userInfo:{value:{guest:true,userId:"fixture-user"}}}}</script>` + body, 200
	}
	return fmt.Sprintf(`<script>
 const user = {userInfo:{value:{guest:true}}}
 window.__INITIAL_STATE__ = {user}
 if (document.cookie.includes('fixture=local')) {
   setTimeout(()=>user.userInfo={_value:{guest:false,basic_info:{user_id:%q}}},%d)
 }
 </script>`, account, delay) + body, 200
}

// A replay mismatch is a test failure, not a simulated site restriction.
func referenceMismatch(u *url.URL, token, source string) string {
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "offline replay: malformed reference query"
	}
	if q.Get("xsec_token") != token || len(q["xsec_token"]) != 1 {
		return "offline replay: selected reference lost or changed its token"
	}
	if q.Get("xsec_source") != source || len(q["xsec_source"]) != 1 {
		return "offline replay: selected reference lost or changed xsec_source"
	}
	return ""
}

func TestBrowserSession(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("run sh verify.sh for the offline Chrome replay")
	}
	c := newCLI(t)
	mustVerify := func(b []byte) {
		t.Helper()
		if !bytes.Contains(b, []byte(`"health":"verified"`)) || !bytes.Contains(b, []byte(`"session":"saved"`)) {
			t.Fatalf("login not verified: %s", b)
		}
	}
	mustVerify(c.call("browser:slow", "", "login"))
	mustVerify(c.call("browser:check", "", "status", "--check"))
	mustVerify(c.call("local", "", "status"))
	const query = "咖啡 + 茶"
	cards := func(scene string, flags ...string) []struct{ Ref, Title, Author, Type, Likes string } {
		t.Helper()
		b := c.call("browser:"+scene, "", append([]string{"search", query}, flags...)...)
		var result struct {
			Items []struct{ Ref, Title, Author, Type, Likes string }
			More  *bool `json:"has_more"`
		}
		if json.Unmarshal(b, &result) != nil || result.More == nil || *result.More || len(result.Items) == 0 {
			t.Fatalf("wrong page: %s", b)
		}
		for _, h := range result.Items {
			if !regexp.MustCompile(`^xhs:[0-9a-f]{32}$`).MatchString(h.Ref) {
				t.Fatalf("not a local reference: %s", b)
			}
		}
		return result.Items
	}
	hits := cards("filters", "--sort", "latest", "--type", "image", "--limit", "2")
	if len(hits) != 2 || hits[0].Title != "雨天咖啡" || hits[0].Author != "甲" || hits[0].Type != "image" || hits[0].Likes != "1.2万" || hits[1].Title != "晴天咖啡" || hits[1].Likes != "8" || hits[0].Ref == hits[1].Ref {
		t.Fatalf("filtered pages: %+v", hits)
	}
	ref := hits[0].Ref
	if again := cards("filters", "--sort", "latest", "--type", "image", "--limit", "2"); again[0].Ref != ref {
		t.Error("identical signed target allocated another reference")
	}
	expectNote(t, c.call("browser:detail", "", ref), "private caption", 1)
	// Use the same signed URL across both caches, not two token variants.
	expectNote(t, c.call("public", "", searchURL, "--anonymous"), "public caption", 2)
	expectNote(t, c.call("cache", "", searchURL), "private caption", 1)
	c.call("local", "invalid_reference", ref, "--anonymous")
	b := c.call("image", "", ref, "--download", "--out", c.dir)
	expectNote(t, b, "private caption", 1)
	checkFiles(t, b, c.dir, map[string]string{"image-01.png": testPNG(t)})
	c.call("browser:verify", "verification_required", ref, "--refresh")
	c.endPause("verification_required")
	c.call("browser:drift", "upstream_changed", "search", query)
	c.call("browser:moved", "search_not_observed", "search", query)
	c.call("browser:guest", "search_unconfirmed", "search", query)
	c.call("browser:restricted", "restricted", "search", query)
	c.endPause("restricted")
	c.call("browser:guest-refusal", "restricted", "search", query)
	c.endPause("restricted")
	c.call("browser:mismatch", "account_changed", "login")
	mustVerify(c.call("local", "", "status"))
	expectNote(t, c.call("cache", "", ref), "private caption", 1)

	clips := cards("video")
	if len(clips) != 1 || clips[0].Type != "video" || clips[0].Title != "短片" {
		t.Fatalf("video card: %+v", clips)
	}
	video := clips[0].Ref
	c.call("browser:guest", "page_timeout", video)
	mustVerify(c.call("local", "", "status"))
	c.call("browser:verify", "verification_required", video)
	c.endPause("verification_required")
	detail := c.call("browser:clip", "", video)
	if !bytes.Contains(detail, []byte(`"text":"a clip"`)) {
		t.Fatalf("wrong video: %s", detail)
	}
	checkMovie(t, c, video)
	func() {
		a := c.command("browser:check", "status", "--check")
		if e := a.Start(); e != nil {
			t.Fatal(e)
		}
		defer func() {
			if e := a.Wait(); e != nil {
				t.Error("concurrent check:", e)
			}
		}()
		mustVerify(c.call("browser:check", "", "status", "--check"))
	}()
	c.call("browser:expired", "session_expired", "search", query, "--refresh")
	c.call("local", "session_expired", ref)
	mustVerify(c.call("browser:replace", "", "login"))
	c.call("local", "invalid_reference", ref)
	c.call("browser:verify", "verification_required", searchURL)
	c.endPause("verification_required")
	c.call("browser:changed", "account_changed", searchURL)
	c.call("local", "account_changed", "search", query)
	c.call("local", "", "logout")
	c.call("local", "invalid_reference", ref)
	c.call("local", "login_required", "search", query)
	expectNote(t, c.call("cache", "", searchURL), "public caption", 2)
}

func checkFiles(t *testing.T, b []byte, root string, want map[string]string) {
	t.Helper()
	var result struct{ Files []struct{ Path string } }
	if json.Unmarshal(b, &result) != nil || len(result.Files) != len(want) {
		t.Fatalf("wrong files: %s", b)
	}
	for _, file := range result.Files {
		name := filepath.Base(file.Path)
		content, ok := want[name]
		data, err := os.ReadFile(file.Path)
		if !ok || err != nil || filepath.Dir(filepath.Dir(file.Path)) != root || len(data) == 0 || content != "" && string(data) != content {
			t.Fatalf("wrong or incomplete %s (%d bytes): %v", name, len(data), err)
		}
		delete(want, name)
		switch filepath.Ext(name) {
		case ".jpg":
			im, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil || im.Bounds().Dx() != 64 || im.Bounds().Dy() != 64 {
				t.Fatalf("bad frame %s: %v", name, err)
			}
		case ".m4a":
			out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_name", "-of", "csv=p=0", file.Path).Output()
			if err != nil || strings.TrimSpace(string(out)) != "aac" {
				t.Fatalf("audio: %s %v", out, err)
			}
		}
	}
}

func checkMovie(t *testing.T, c cli, ref string) {
	movie := filepath.Join(c.dir, "fixture.mp4")
	if output, e := exec.Command("ffmpeg", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=size=64x64:rate=10", "-f", "lavfi", "-i", "anullsrc", "-t", "1", "-c:v", "mpeg4", "-c:a", "aac", movie).CombinedOutput(); e != nil {
		t.Fatalf("fixture video: %v %s", e, output)
	}
	b := c.call("movie", "", ref, "--download", "--frames", "2", "--audio", "--out", c.dir)
	checkFiles(t, b, c.dir, map[string]string{"video.mp4": readReplayFile(movie), "frame-01.jpg": "", "frame-02.jpg": "", "audio.m4a": ""})
}
