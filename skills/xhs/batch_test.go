package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const clipURL = site + "/explore/bbbbbbbbbbbbbbbbbbbbbbbb?xsec_token=clip%2Ftoken&xsec_source=fixture_video"

func TestBatchCleanupFailure(t *testing.T) {
	for _, tc := range []struct{ page, close, want error }{
		{nil, webFailure, webFailure},
		{restricted, webFailure, restricted},
		{limited, webFailure, limited},
		{limited, nil, limited},
		{nil, nil, nil},
	} {
		b := new(browserBatch)
		if got := b.finishPage(tc.page, tc.close); got != tc.want || b.stop != tc.want {
			t.Fatalf("page=%v close=%v: got %v, stop %v", tc.page, tc.close, got, b.stop)
		}
	}
}

func TestTabBudget(t *testing.T) {
	for _, want := range []error{context.DeadlineExceeded, context.Canceled} {
		request, stop := context.WithTimeout(context.Background(), 50*time.Millisecond)
		tab, closeTab := context.WithCancel(context.Background())
		action, done := tabContext(tab, request)
		if want == context.Canceled {
			stop()
		}
		select {
		case <-action.Done():
			if action.Err() != want || tab.Err() != nil {
				t.Errorf("action %v, tab %v; want %v", action.Err(), tab.Err(), want)
			}
		case <-time.After(time.Second):
			t.Error("tab ignored request budget")
		}
		done()
		stop()
		closeTab()
	}
}

func TestBatchReuse(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	c.call("local", "invalid_reference", "batch", searchURL, "xhs:00000000000000000000000000000000")
	cold := c.call("browser:batch", "", "batch", searchURL, clipURL)
	pages, err := os.ReadFile(filepath.Join(c.dir, "batch-pages"))
	ids := strings.Fields(string(pages))
	if err != nil || len(ids) != 4 || ids[0] != ids[2] || ids[1] == ids[3] {
		t.Fatalf("expected one browser, two targets: %s %v", pages, err)
	}
	var rows []json.RawMessage
	if json.Unmarshal(cold, &rows) != nil || len(rows) != 2 || !bytes.Contains(rows[1], []byte("bbbbbbbbbbbbbbbbbbbbbbbb")) {
		t.Fatalf("unexpected batch %s", cold)
	}
	expectNote(t, rows[0], "private caption", 1)
	if warm := c.call("local", "", "batch", searchURL, clipURL); !bytes.Equal(warm, cold) {
		t.Fatal("cache changed output")
	}
	c.call("local", "", "logout")
}

func TestBatchStop(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("offline Chrome")
	}
	c := newCLI(t)
	c.call("browser:check", "", "login")
	c.call("browser:batch-stop", "restricted", "batch", searchURL, clipURL, site+"/explore/cccccccccccccccccccccccc")
	pages, err := os.ReadFile(filepath.Join(c.dir, "batch-pages"))
	if err != nil || len(strings.Fields(string(pages))) != 4 {
		t.Fatalf("expected stop on second page: %s %v", pages, err)
	}
	c.call("local", "restricted", clipURL)
	c.call("local", "", "logout")
}
