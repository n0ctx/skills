package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/chromedp/cdproto/network"
)

func TestDocumentRefusal(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	for _, v := range []struct {
		scene, want string
		args        []string
	}{
		{"denied", "restricted", []string{"status", "--check"}},
		{"blocked", "rate limited", []string{"search", "咖啡 + 茶"}},
		{"unauthorized", "session_expired", []string{searchURL}},
	} {
		t.Run(v.scene, func(t *testing.T) { cli{t, c.dir}.call("browser:"+v.scene, v.want, v.args...) })
		if v.scene != "unauthorized" {
			c.endPause(v.want)
		}
	}
	c.call("local", "session_expired", searchURL)
}

func TestVerifyGuest(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	c.call("browser:expired", "session_expired", "search", "咖啡 + 茶")
	c.call("browser:verify-guest", "page_timeout", "login", "--verify")
	c.call("local", "session_expired", searchURL)
	c.call("browser:check", "", "login", "--verify")
	c.call("browser:duplicates", "", "search", "咖啡 + 茶", "--limit", "1")
}

func TestDuplicateLimit(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	b := c.call("browser:duplicates", "", "search", "咖啡 + 茶", "--limit", "1")
	var r results
	if json.Unmarshal(b, &r) != nil || len(r.Items) != 1 || r.More {
		t.Fatalf("duplicate not another result: %s", b)
	}
}

func TestInterruptedRefusal(t *testing.T) {
	w := new(searchWatch)
	w.event(&network.EventRequestWillBeSent{RequestID: "req", Request: &network.Request{Method: "POST", URL: site + "/api/sns/web/v2/search/notes"}})
	w.event(&network.EventResponseReceived{RequestID: "req", Response: &network.Response{Status: 401}})
	w.event(&network.EventLoadingFailed{RequestID: "req"})
	if got := w.snapshot(); !got.done || got.status != 401 {
		t.Fatal(got)
	}
}
