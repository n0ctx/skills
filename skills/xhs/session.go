package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type failure struct {
	Code    string `json:"code"`
	Message string `json:"error"`
}

func (e failure) Error() string { return e.Message }

var (
	noSession      = failure{"login_required", "run xhs login first"}
	invalidSession = failure{"session_expired", "site reports a signed-out session; run xhs login"}
	restricted     = failure{"restricted", "access restricted by Xiaohongshu; stop and check the official site before retrying"}
	challenge      = failure{"verification_required", "complete verification in the official Xiaohongshu app or website; use xhs login --verify to open the dedicated window"}
	webFailure     = failure{"network_error", "website unavailable or browser closed; session not cleared"}
	formatFailure  = failure{"upstream_changed", "unrecognized website response; no results inferred"}
	stateFailure   = failure{"session_storage", "cannot safely access xhs session storage; check permissions or use --anonymous"}
	wrongAccount   = failure{"account_changed", "account does not match this session; run xhs login"}
	staleRef       = failure{"invalid_reference", "reference unavailable in this session; search again"}
)

// All profile access, including cleanup, is serialized across processes. The lock
// stays outside the replaceable directory. No browser or writer outlives its lease.
type session struct {
	Dir      string    `json:"dir"`
	Identity string    `json:"identity"`
	Checked  time.Time `json:"checked"`
	Health   string    `json:"health"`
	root     cache
}

func (s *session) home() cache     { return cache(s.root.path(s.Dir)) }
func (s *session) profile() string { return s.home().path("browser") }
func (s *session) persist() error {
	if s.root.write(s.root.path("current"), s) != nil {
		return stateFailure
	}
	return nil
}

var generation = regexp.MustCompile(`^profile-[0-9]+$`)
var digest = regexp.MustCompile(`^[0-9a-f]{64}$`)

func fingerprint(id string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(id))) }
func openSession(ctx context.Context, action string) (*session, func(), error) {
	noop := func() {}
	base, e := os.UserConfigDir()
	if e != nil {
		return nil, noop, stateFailure
	}
	root := cache(filepath.Join(base, "xhs", "auth"))
	current := root.path("current")
	if action == "" {
		if _, e = os.Lstat(current); os.IsNotExist(e) {
			return nil, noop, nil
		}
	}
	if e = privateDir(string(root)); e != nil {
		return nil, noop, stateFailure
	}
	wait, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	release, e := root.lock(wait)
	if e != nil {
		return nil, noop, failure{"session_busy", "session unavailable; finish other xhs operations first"}
	}
	s := &session{root: root}
	if action == "logout" {
		return s, release, nil
	}
	b, e := os.ReadFile(current)
	if os.IsNotExist(e) {
		if action != "" {
			return s, release, nil
		}
		release()
		return nil, noop, nil
	}
	if e != nil || json.Unmarshal(b, s) != nil || !generation.MatchString(s.Dir) || !digest.MatchString(s.Identity) {
		release()
		return nil, noop, stateFailure
	}
	if st, err := os.Lstat(string(s.home())); err != nil || !st.IsDir() {
		release()
		return nil, noop, stateFailure
	}
	switch s.Health {
	case "verified", "unknown", "expired", "changed":
	default:
		release()
		return nil, noop, stateFailure
	}
	if action == "" && (s.Health == "changed" || s.Health == "expired") {
		release()
		if s.Health == "changed" {
			return nil, noop, wrongAccount
		}
		return nil, noop, invalidSession
	}
	return s, release, nil
}
func (s *session) clean() error {
	entries, e := os.ReadDir(string(s.root))
	if e != nil {
		return stateFailure
	}
	for _, f := range entries {
		if (generation.MatchString(f.Name()) && f.Name() != s.Dir) || strings.HasPrefix(f.Name(), ".tmp") {
			if os.RemoveAll(s.root.path(f.Name())) != nil {
				return stateFailure
			}
		}
	}
	return nil
}
func (s *session) account(ctx context.Context, visible bool, path string) (string, error) {
	var id string
	e := withPage(ctx, s.profile(), visible, func(b context.Context) error {
		if e := visit(b, site+path); e != nil {
			return e
		}
		return waitPage(b, func(p pageInfo) (bool, error) {
			if visible && p.Block == "verify" {
				return false, nil
			}
			if e := p.problem(); e != nil {
				return false, e
			}
			if p.User != "" && !p.Guest && (!p.loginPage() || visible && p.Path == "/login") {
				id = fingerprint(p.User)
				return true, nil
			}
			if !visible && p.loginPage() {
				return false, failure{"login_redirect", "login redirect; session validity unknown, check the official site"}
			}
			if !visible && p.Guest {
				return false, invalidSession
			}
			return false, nil
		})
	})
	if e == nil && s.Identity != "" && id != s.Identity {
		return "", wrongAccount
	}
	return id, e
}
func (s *session) signIn(ctx context.Context) error {
	d, e := os.MkdirTemp(string(s.root), "profile-")
	if e != nil {
		return stateFailure
	}
	next := session{root: s.root, Dir: filepath.Base(d)}
	defer func() {
		if s.Dir != next.Dir {
			_ = os.RemoveAll(d)
		}
	}()
	id, e := next.account(ctx, true, "/login")
	if e != nil {
		return e
	}
	next.Identity = id
	// A QR confirmation is not a login. Reopen the exact profile and verify identity.
	if _, e = next.account(ctx, false, "/explore"); e != nil {
		return e
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	next.Checked = time.Now().UTC()
	next.Health = "verified"
	if e = next.persist(); e != nil {
		return e
	}
	*s = next
	return s.clean()
}

// Only definitive identity evidence changes the assessment on an ordinary read.
func (s *session) recordAccess(e error) error {
	if e == nil || errors.Is(e, invalidSession) || errors.Is(e, wrongAccount) {
		if err := s.observe(e); err != nil {
			return err
		}
	}
	return e
}
func (s *session) observe(e error) error {
	health := "unknown"
	if s.Health == "expired" || s.Health == "changed" {
		health = s.Health
	}
	switch e {
	case nil:
		health = "verified"
	case invalidSession:
		health = "expired"
	case wrongAccount:
		health = "changed"
	}
	s.Checked = time.Now().UTC()
	s.Health = health
	return s.persist()
}
func authCommand(ctx context.Context, args []string, w io.Writer) error {
	cmd := args[0]
	verify := cmd == "login" && len(args) == 2 && args[1] == "--verify"
	check := cmd == "status" && len(args) == 2 && args[1] == "--check"
	if len(args) != 1 && !verify && !check {
		if len(args) == 2 && args[1] == "--help" {
			fmt.Fprintln(w, authHelp)
			return nil
		}
		return errors.New(authHelp)
	}
	s, release, e := openSession(ctx, cmd)
	if e != nil {
		return e
	}
	defer release()
	if cmd == "logout" {
		if e = os.Remove(s.root.path("current")); e != nil && !os.IsNotExist(e) {
			return stateFailure
		}
		s.Dir = ""
		if e = s.clean(); e != nil {
			return stateFailure
		}
	}
	if cmd == "login" || check {
		ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
		defer cancel()
		if cmd == "login" && !verify {
			e = s.signIn(ctx)
		} else if s.Dir == "" {
			if verify {
				return noSession
			}
		} else {
			_, e = s.account(ctx, verify, "/explore")
			if err := s.observe(e); err != nil {
				return err
			}
		}
		if e != nil {
			return e
		}
	}
	result := map[string]any{"session": "absent"}
	if s.Dir != "" {
		result = map[string]any{"session": "saved", "health": s.Health, "checked_at": s.Checked}
	}
	return json.NewEncoder(w).Encode(result)
}

const authHelp = `xhs login [--verify]   scan in a dedicated Chrome window; --verify opens the existing session
xhs status [--check]   last known health; --check verifies online
xhs logout             clear local login, references and private cache`
