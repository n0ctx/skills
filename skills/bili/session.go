package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// session records the last known sign-in state. Only Chrome holds credentials.
type session struct {
	dir      string
	SignedIn bool      `json:"signed_in"`
	Checked  time.Time `json:"checked_at"`
}

var sessionDir = func() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "bili"), err
}

func openSession() (*session, error) {
	dir, err := sessionDir()
	if err != nil {
		return nil, err
	}
	s := &session{dir: dir}
	b, err := os.ReadFile(s.file())
	if os.IsNotExist(err) {
		return s, nil
	}
	if err == nil {
		err = json.Unmarshal(b, s)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read %s; run bili logout, then bili login: %w", s.file(), err)
	}
	return s, nil
}

func (s *session) file() string    { return filepath.Join(s.dir, "session.json") }
func (s *session) profile() string { return filepath.Join(s.dir, "chrome") }

func (s *session) record(signedIn bool) error {
	s.SignedIn, s.Checked = signedIn, time.Now().UTC().Truncate(time.Second)
	return writeJSON(s.file(), s)
}

// keychainOpen reports whether Chrome can decrypt its cookies here. With the
// macOS keychain locked, as it usually is over SSH, Chrome deletes the cookies
// it cannot read, which would destroy the sign-in.
var keychainOpen = func(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return runtime.GOOS != "darwin" || exec.CommandContext(ctx, "/usr/bin/security", "show-keychain-info").Run() == nil
}

var keychainLocked = failure{Code: "keychain_locked", Message: "the macOS keychain is locked in this session, which is usual over SSH; run bili from the computer's own desktop session. The saved sign-in was not touched"}

func loginCommand(ctx context.Context, w io.Writer) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	dir, err := sessionDir()
	if err != nil {
		return err
	}
	s := &session{dir: dir}
	if err := os.MkdirAll(s.profile(), 0700); err != nil {
		return err
	}
	err = st.admit(ctx, func() error {
		fmt.Fprintln(os.Stderr, "Sign in in the Bilibili window on this computer. It closes by itself; waiting up to 10 minutes.")
		return openTab(ctx, s.profile(), true, 10*time.Minute, func(t *tab) error {
			if err := t.open("https://passport.bilibili.com/login"); err != nil {
				return err
			}
			for {
				t.mu.Lock()
				t.replies["nav"] = nil // the login page first reports a signed-out account
				t.mu.Unlock()
				yes, err := t.signedIn(10 * time.Second)
				if err != nil && !errors.Is(err, errQuiet) {
					return err
				}
				if yes {
					return sleep(ctx, 2*time.Second) // let Chrome save the session
				}
			}
		})
	})
	if err != nil {
		if (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) && ctx.Err() == nil {
			return failure{Code: "login_incomplete", Message: "sign-in was not completed; run bili login again"}
		}
		return err
	}
	if err := s.record(true); err != nil {
		return err
	}
	return emit(w, s)
}

func statusCommand(w io.Writer) error {
	s, err := openSession()
	if err != nil {
		return err
	}
	st, err := openStore()
	if err != nil {
		return err
	}
	g, err := st.gate()
	if err != nil {
		return err
	}
	out := map[string]any{"signed_in": s.SignedIn}
	if !s.Checked.IsZero() {
		out["checked_at"] = s.Checked
	}
	if g.Reason != "" && time.Now().Before(g.Next) {
		out["refused"], out["retry_after"] = g.Reason, g.Next.UTC().Format(time.RFC3339)
	}
	return emit(w, out)
}

func logoutCommand(ctx context.Context, w io.Writer) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	dir, err := sessionDir()
	if err != nil {
		return err
	}
	s := &session{dir: dir}
	unlock, err := st.lock(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if err := errors.Join(os.RemoveAll(s.profile()), os.RemoveAll(s.file())); err != nil {
		return err
	}
	return emit(w, map[string]any{"signed_in": false})
}
