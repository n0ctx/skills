//go:build live

package main

import (
	"context"
	"os"
	"testing"
)

func TestLiveShare(t *testing.T) {
	raw := os.Getenv("XHS_TEST_URL")
	if raw == "" {
		t.Skip("set XHS_TEST_URL to a known public share")
	}
	u, e := input(raw)
	if e != nil {
		t.Fatal(e)
	}
	client.Transport = originalHTTP
	t.Cleanup(func() { client.Transport = httpBlock })
	n, e := fetch(context.Background(), u)
	if e != nil {
		t.Fatal(e)
	}
	if n.Preview || n.Author == "" || n.Text == "" && n.Title == "" {
		t.Fatal("missing public note fields")
	}
	for _, v := range project(n, nil, true).URLs {
		if v == "" {
			t.Fatal("missing media URL")
		}
	}
	if len(n.Images) == 0 && len(n.Video.Sources) == 0 {
		t.Fatal("no media")
	}
}
