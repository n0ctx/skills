package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type stalledOutput struct{ started, resume chan struct{} }

func (w stalledOutput) Write(p []byte) (int, error) {
	close(w.started)
	<-w.resume
	return len(p), nil
}

func TestOutputLease(t *testing.T) {
	saved(t)
	out := stalledOutput{make(chan struct{}), make(chan struct{})}
	result := make(chan error, 1)
	go func() { result <- authCommand(context.Background(), []string{"status"}, out) }()
	select {
	case <-out.started:
	case err := <-result:
		t.Fatal(err)
	case <-time.After(2 * time.Second):
		t.Fatal("no output")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	err := run(ctx, []string{"status"}, io.Discard)
	close(out.resume)
	if e := <-result; e != nil || err != nil {
		t.Fatal(e, err)
	}
}

func TestFirstLoginLease(t *testing.T) {
	isolate(t)
	s, release, err := openSession(context.Background(), "login")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	_, done, err := openSession(ctx, "")
	done()
	var f failure
	if !errors.As(err, &f) || f.Code != "session_busy" {
		t.Errorf("read skipped first login: %v", err)
	}
	if _, err = os.Stat(s.root.path("current")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestInterruptedSession(t *testing.T) {
	for _, phase := range []string{"first", "replace", "committed", "logout"} {
		t.Run(phase, func(t *testing.T) {
			s := saved(t)
			next := *s
			next.Dir = "profile-200"
			if err := os.Mkdir(string(next.home()), 0700); err != nil {
				t.Fatal(err)
			}
			for _, p := range []string{next.home().path("login.png"), s.root.path(".tmp123")} {
				if err := os.WriteFile(p, []byte("private"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			want := s.Dir
			switch phase {
			case "first", "logout":
				if err := s.root.write(s.root.path("absent"), true); err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(s.root.path("current")); err != nil {
					t.Fatal(err)
				}
				want = ""
			case "committed":
				if err := next.persist(); err != nil {
					t.Fatal(err)
				}
				want = next.Dir
			}
			for range 2 {
				if err := run(context.Background(), []string{"status"}, io.Discard); err != nil {
					t.Fatal(err)
				}
				entries, err := filepath.Glob(s.root.path("profile-*"))
				if err != nil || want == "" && len(entries) != 0 || want != "" && (len(entries) != 1 || entries[0] != s.root.path(want)) {
					t.Fatalf("want %q, found %v", want, entries)
				}
				for _, p := range []string{next.home().path("login.png"), s.root.path(".tmp123")} {
					if _, err := os.Stat(p); !os.IsNotExist(err) {
						t.Fatalf("retained %s", p)
					}
				}
			}
		})
	}
}

func TestRecoveryScope(t *testing.T) {
	s := saved(t)
	backup := s.root.path(".tmp-backup")
	if err := os.Mkdir(backup, 0700); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"status"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(backup); err != nil {
		t.Error("unrelated directory deleted")
	}
	next := *s
	next.Dir = "profile-200"
	next.Checked = time.Time{}
	if err := os.Mkdir(string(next.home()), 0700); err != nil {
		t.Fatal(err)
	}
	if err := next.persist(); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"status"}, io.Discard); err != stateFailure {
		t.Error("accepted incomplete record")
	}
	for _, p := range []string{string(next.home()), string(s.home())} {
		if _, err := os.Stat(p); err != nil {
			t.Error("deleted generation after invalid commit")
		}
	}
}

func TestMissingCommit(t *testing.T) {
	s := saved(t)
	if err := os.Remove(s.root.path("current")); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := run(context.Background(), []string{"status"}, io.Discard); err == nil {
			t.Errorf("missing commit: %v", err)
		}
		if _, err := os.Stat(string(s.home())); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(context.Background(), []string{"logout"}, io.Discard); err != nil {
		t.Fatal(err)
	}
}

func TestCanceledLogout(t *testing.T) {
	s := saved(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run(ctx, []string{"logout"}, io.Discard); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled logout: %v", err)
	}
	if _, err := os.Stat(s.root.path("current")); err != nil {
		t.Fatal(err)
	}
}

func TestStorageNotBusy(t *testing.T) {
	s := saved(t)
	path := s.root.path("lookup.lock")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"status"}, io.Discard); err != stateFailure {
		t.Fatal(err)
	}
}
