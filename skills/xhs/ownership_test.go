package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestWrappedIdentityEvidence(t *testing.T) {
	for _, cause := range []error{wrongAccount, invalidSession} {
		t.Run(cause.Error(), func(t *testing.T) {
			s := saved(t)
			if err := s.observe(fmt.Errorf("page: %w", cause)); err != nil {
				t.Fatal(err)
			}
			_, done, err := openSession(context.Background(), "")
			defer done()
			if !errors.Is(err, cause) {
				t.Fatalf("reopened after %v: %v", cause, err)
			}
		})
	}
}

func TestLegacyReference(t *testing.T) {
	s := saved(t)
	dir := cache(s.home().path("refs"))
	if err := os.Mkdir(string(dir), 0700); err != nil {
		t.Fatal(err)
	}
	const key = "0123456789abcdef0123456789abcdef"
	if err := dir.write(dir.path(key), full); err != nil {
		t.Fatal(err)
	}
	u, err := s.reference("xhs:" + key)
	if err != nil || u.String() != full {
		t.Fatal(u, err)
	}
}
