package main

import (
	"encoding/json"
	"os"
	"strings"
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

func TestRestrictionReason(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	for _, v := range []struct {
		scene, code string
		check       bool
	}{
		{"redirect:300012", "300012", false},
		{"redirect:300012", "300012", true},
		{"redirect:300012&deny=1", "300012", false},
		{"redirect:319999", "319999", false},
		{"redirect:300012x", "", false},
		{"redirect:300012&error_code=42", "", true},
		{"guest-refusal", "300012", false},
		{"unknown-refusal", "319999", false},
		{"restricted", "", false},
	} {
		args := []string{"search", "咖啡 + 茶"}
		if v.check {
			args = []string{"status", "--check"}
		}
		first := c.call("browser:"+v.scene, "restricted", args...)
		next := c.call("local", "restricted", "search", "different query")
		status := c.call("local", "", "status")
		var s struct{ Traffic json.RawMessage }
		if json.Unmarshal(status, &s) != nil {
			t.Fatal("invalid status")
		}
		for _, b := range [][]byte{first, next, s.Traffic} {
			var r struct {
				SiteCode      string `json:"site_code"`
				Reason, Error string
			}
			if json.Unmarshal(b, &r) != nil || r.SiteCode != v.code || strings.Contains(string(b), "never-log") || strings.Contains(string(b), "/website-login/error") {
				t.Errorf("%s: %s", v.scene, b)
			}
			if v.code == "300012" {
				if r.Reason != "ip_at_risk" || !strings.Contains(r.Error, "network") || !strings.Contains(r.Error, "login") {
					t.Errorf("%s missing IP guidance: %s", v.scene, b)
				}
			} else if r.Reason != "" || strings.Contains(r.Error, "IP") {
				t.Errorf("false IP diagnosis: %s", b)
			}
		}
		c.call("reset", "", "status")
	}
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
