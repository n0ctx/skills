package main

import (
	"context"
	"os"
	"testing"
)

func TestIdentityEvidence(t *testing.T) {
	for _, body := range []string{`{}`, `{"code":0,"success":true,"data":{"guest":true,"user_id":"guest"}}`, `{"code":0,"success":true,"data":{"user_id":"missing-guest"}}`, `{"code":0,"success":true,"data":{"guest":false,"user_id":"one","basic_info":{"user_id":"two"}}}`, `{"code":-100,"success":true,"data":{"guest":false,"user_id":"one"}}`} {
		if accountIdentity([]byte(body)) != "" {
			t.Fatal("accepted ambiguous account evidence")
		}
	}
}
func TestReopenedGuest(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("isolated Chrome fixture")
	}
	s := saved(t)
	t.Setenv("XHS_FIXTURE_CONFLICT", "1")
	old := withPage
	defer func() { withPage = old }()
	withPage = fixturePage
	s.Identity = fingerprint("fixture-user")
	_, e := s.account(context.Background(), backgroundPage, "/explore", nil)
	if f, ok := e.(failure); !ok || f.Code != "page_timeout" {
		t.Fatalf("guest conflict: %v", e)
	}
}
