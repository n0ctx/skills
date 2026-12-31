package main

import (
	"github.com/chromedp/cdproto/network"
	"testing"
)

func TestNoteSearchEndpoint(t *testing.T) {
	const v2 = "/api/sns/web/v2/search/notes"
	for _, raw := range []string{"https://edith.xiaohongshu.com/api/sns/web/v1/search/notes", site + v2, "https://so.xiaohongshu.com" + v2 + "?source=test"} {
		if !noteSearchEndpoint(raw) {
			t.Error(raw)
		}
	}
	for _, raw := range []string{"https://other.xiaohongshu.com" + v2, "http://so.xiaohongshu.com" + v2, "https://notxiaohongshu.com" + v2, "https://www.xiaohongshu.com.example.org" + v2, "https://example.org/?url=" + site + v2, site + ":444" + v2, site + v2 + "/related", site + "/api/sns/web/v2/search/users", "https://example.org@www.xiaohongshu.com" + v2, site + "/api/sns/web/v2/search%2Fnotes"} {
		if noteSearchEndpoint(raw) {
			t.Error(raw)
		}
	}
}
func TestSearchResponseOrder(t *testing.T) {
	w := new(searchWatch)
	send := func(id network.RequestID, method, raw string) {
		w.event(&network.EventRequestWillBeSent{RequestID: id, Request: &network.Request{Method: method, URL: raw}})
	}
	const target = "https://so.xiaohongshu.com/api/sns/web/v2/search/notes"
	send("old", "POST", site+"/api/sns/web/v1/search/notes")
	send("new", "POST", target)
	send("preflight", "OPTIONS", target)
	send("related", "POST", target+"/related")
	w.event(&network.EventLoadingFinished{RequestID: "old"})
	if got := w.snapshot(); got.id != "new" || got.done {
		t.Fatal(got)
	}
	w.event(&network.EventResponseReceived{RequestID: "new", Response: &network.Response{Status: 200}})
	w.event(&network.EventLoadingFinished{RequestID: "new"})
	if got := w.snapshot(); got.status != 200 || !got.done {
		t.Fatal(got)
	}
}
