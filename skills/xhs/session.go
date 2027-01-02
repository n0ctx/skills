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
	"runtime"
	"sync"
	"time"
)

type failure struct {
	Code    string `json:"code"`
	Message string `json:"error"`
}

func (e failure) Error() string { return e.Message }

// Only a bounded numeric code crosses the site boundary. Rebuild all
// guidance locally, including when reading a pause from another process.
var validSiteCode = regexp.MustCompile(`^[0-9]{1,10}$`)

type siteRestriction struct {
	failure
	SiteCode string `json:"site_code"`
	Reason   string `json:"reason,omitempty"`
}

func (r siteRestriction) Unwrap() error { return restricted }

func restriction(code string) error {
	if !validSiteCode.MatchString(code) {
		return restricted
	}
	r := siteRestriction{failure: restricted, SiteCode: code}
	if code == "300012" {
		r.Reason = "ip_at_risk"
		r.Message = "Xiaohongshu flagged this network (IP at risk). This does not mean your login has expired. Check the network before retrying."
	}
	return r
}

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
var sessionTemp = regexp.MustCompile(`^\.tmp[0-9]+$`)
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
		// Once auth exists, even the absence of current must be read under lock.
		if _, e = os.Lstat(string(root)); os.IsNotExist(e) {
			return nil, noop, nil
		}
	}
	if e = privateDir(string(root)); e != nil {
		return nil, noop, stateFailure
	}
	wait, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	release, e := root.lock(wait)
	if e == nil && runtime.GOOS == "darwin" {
		// The CLI may have died before its browser. Wait for its inherited
		// lease before using or deleting any generation, including on logout.
		e = root.waitBrowsers(wait)
		if e != nil {
			release()
		}
	}
	if e != nil {
		if errors.Is(e, context.Canceled) {
			return nil, noop, ctx.Err()
		}
		if !errors.Is(e, context.DeadlineExceeded) {
			return nil, noop, stateFailure
		}
		return nil, noop, failure{"session_busy", "session unavailable; finish other xhs operations first"}
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, noop, err
	}
	// Callers can release before writing to a potentially blocked pipe
	// while still deferring the same cleanup for every error path.
	release = sync.OnceFunc(release)
	s := &session{root: root}
	if action == "logout" {
		return s, release, nil
	}
	st, e := os.Lstat(current)
	if os.IsNotExist(e) {
		if err := s.clean(); err != nil {
			release()
			return nil, noop, err
		}
		if action != "" {
			return s, release, nil
		}
		release()
		return nil, noop, nil
	}
	if e != nil || !st.Mode().IsRegular() || st.Size() > 4096 {
		release()
		return nil, noop, stateFailure
	}
	b, e := os.ReadFile(current)
	if e != nil || json.Unmarshal(b, s) != nil || !generation.MatchString(s.Dir) || !digest.MatchString(s.Identity) || s.Checked.IsZero() {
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
	// Only a fully validated commit can authorize removal of old generations.
	if err := s.clean(); err != nil {
		release()
		return nil, noop, err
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
func (root cache) waitBrowsers(ctx context.Context) error {
	entries, err := os.ReadDir(string(root))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !generation.MatchString(entry.Name()) {
			continue
		}
		path := filepath.Join(string(root), entry.Name(), "browser.lock")
		if st, err := os.Lstat(path); os.IsNotExist(err) {
			continue
		} else if err != nil || !st.Mode().IsRegular() {
			return stateFailure
		}
		unlock, err := lockFile(ctx, path)
		if err != nil {
			return err
		}
		unlock()
	}
	return nil
}
func (s *session) clean() error {
	if s.Dir != "" {
		if err := os.Remove(s.home().path("login.png")); err != nil && !os.IsNotExist(err) {
			return stateFailure
		}
	}
	// A missing pointer alone is not evidence of logout. Only an explicit
	// absence marker authorizes deleting profiles without a valid current.
	marker := s.root.path("absent")
	st, err := os.Lstat(marker)
	marked := err == nil && st.Mode().IsRegular() && st.Size() <= 16
	var logout bool
	if marked {
		b, e := os.ReadFile(marker)
		logout = e == nil && string(b) == "\"logout\"\n"
		marked = logout || e == nil && string(b) == "true\n"
	}
	if !marked && !os.IsNotExist(err) {
		return stateFailure
	}
	entries, e := os.ReadDir(string(s.root))
	if e != nil {
		return stateFailure
	}
	for _, f := range entries {
		orphan := f.IsDir() && generation.MatchString(f.Name()) && f.Name() != s.Dir
		if orphan && s.Dir == "" && !marked {
			return failure{"session_storage", "session metadata missing; restore it or run xhs logout to discard local profiles"}
		}
		if orphan || f.Type().IsRegular() && sessionTemp.MatchString(f.Name()) {
			if os.RemoveAll(s.root.path(f.Name())) != nil {
				return stateFailure
			}
		}
	}
	// A failed first login also has an absence marker; retain its evidence.
	if logout && s.Dir == "" {
		path := s.root.path(traceFile)
		if st, err := os.Lstat(path); err == nil && !st.IsDir() {
			if os.Remove(path) != nil {
				return stateFailure
			}
		} else if err != nil && !os.IsNotExist(err) {
			return stateFailure
		}
	}
	if marked && os.Remove(marker) != nil {
		return stateFailure
	}
	return nil
}
func (s *session) login(ctx context.Context, mode pageMode, verify bool) (err error) {
	if verify && s.Dir == "" {
		return noSession
	}
	if !keychainOpen(ctx) { // before replacing the last login's trace
		if err := ctx.Err(); err != nil {
			return err
		}
		return keychainLocked
	}
	trace := newLoginTrace(s.root, mode, verify)
	defer func() {
		if err != nil && ctx.Err() != nil {
			trace.finish(ctx.Err())
			return
		}
		trace.finish(err)
	}()
	if verify {
		_, err = s.account(ctx, mode, "/explore", trace)
		if e := s.observe(err); e != nil {
			return errors.Join(e, err)
		}
		return err
	}
	return s.signIn(ctx, mode, trace)
}

func (s *session) signIn(ctx context.Context, mode pageMode, trace *loginTrace) error {
	if s.Dir == "" && s.root.write(s.root.path("absent"), true) != nil {
		return stateFailure
	}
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
	scan, cancel := context.WithTimeout(ctx, 8*time.Minute)
	// Use the homepage's own login dialog instead of sending the user
	// through a standalone login followed by a second prompt on the feed.
	entry := "/explore"
	if mode == remoteLogin {
		entry = "/login" // The headless QR reader expects the dedicated page.
	}
	id, e := next.account(scan, mode, entry, trace)
	cancel()
	if errors.Is(scan.Err(), context.DeadlineExceeded) {
		return failure{"login_timeout", "no confirmed account was detected before the login window timed out"}
	}
	if e != nil {
		return e
	}
	next.Identity = id
	// A QR confirmation is not a login. Reopen the exact profile and verify identity.
	trace.mark("reopen")
	if _, e = next.account(ctx, backgroundPage, "/explore", trace); e != nil {
		return e
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if e = next.observe(nil); e != nil {
		return e
	}
	trace.mark("save")
	*s = next
	if s.clean() != nil {
		return failure{"session_storage", "login saved but previous data cleanup failed; check permissions and run xhs status"}
	}
	return nil
}

// Ordinary reads only change health on definitive evidence. Login and
// explicit checks record the time of inconclusive attempts as well.
func (s *session) readPage(ctx context.Context, read func(context.Context) error) error {
	e := withPage(ctx, s.profile(), backgroundPage, read)
	if accessHealth(e) != "" {
		if err := s.observe(e); err != nil {
			return err
		}
	}
	return e
}

func accessHealth(e error) string {
	switch {
	case e == nil:
		return "verified"
	case errors.Is(e, invalidSession):
		return "expired"
	case errors.Is(e, wrongAccount):
		return "changed"
	}
	return ""
}

func (s *session) observe(e error) error {
	if errors.Is(e, keychainLocked) {
		return nil // nothing was checked
	}
	health := accessHealth(e)
	if health == "" {
		health = "unknown"
		if s.Health == "expired" || s.Health == "changed" {
			health = s.Health
		}
	}
	s.Checked = time.Now().UTC()
	s.Health = health
	return s.persist()
}
func authCommand(ctx context.Context, args []string, w io.Writer) error {
	cmd := args[0]
	if cmd == "login" && len(args) == 2 && args[1] == "--diagnostics" {
		return showLoginTrace(w)
	}
	headless := cmd == "login" && len(args) == 2 && args[1] == "--headless"
	verify := cmd == "login" && len(args) == 2 && args[1] == "--verify"
	check := cmd == "status" && len(args) == 2 && args[1] == "--check"
	if len(args) != 1 && !verify && !check && !headless {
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
		if s.root.write(s.root.path("absent"), "logout") != nil {
			return stateFailure
		}
		if e = os.Remove(s.root.path("current")); e != nil && !os.IsNotExist(e) {
			return stateFailure
		}
		s.Dir = ""
		if e = s.clean(); e != nil {
			return failure{"session_storage", "logged out but local data cleanup failed; check permissions and run xhs logout again"}
		}

	}
	if cmd == "login" || check {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		if cmd == "login" || s.Dir != "" {
			e = withTraffic(ctx, verify, func() error {
				if cmd == "login" {
					mode := windowLogin
					if headless {
						mode = remoteLogin
					}
					return s.login(ctx, mode, verify)
				}
				_, e = s.account(ctx, backgroundPage, "/explore", nil)
				if err := s.observe(e); err != nil {
					return errors.Join(err, e)
				}
				return e
			})
		}
		if e != nil {
			return e
		}
	}
	release()
	result := map[string]any{"session": "absent"}
	if s.Dir != "" {
		result = map[string]any{"session": "saved", "health": s.Health, "checked_at": s.Checked}
	}
	if cmd == "status" {
		c, err := trafficDir()
		if err != nil {
			return err
		}
		state, err := c.traffic()
		if err != nil {
			return err
		}
		if state.Outcome == "active" {
			result["traffic"] = map[string]string{"outcome": "active_or_interrupted"}
		} else if state.Until.After(time.Now()) && state.Outcome != "spacing" {
			result["traffic"] = state
			if r, ok := restriction(state.SiteCode).(siteRestriction); ok {
				result["traffic"] = struct {
					Outcome string    `json:"outcome"`
					Until   time.Time `json:"until"`
					siteRestriction
				}{state.Outcome, state.Until, r}
			}
		}
	}
	return json.NewEncoder(w).Encode(result)
}

const authHelp = `xhs login [--headless] sign in on the Xiaohongshu homepage in Chrome; --headless shows a private QR file path on stderr
xhs login --diagnostics  show the latest local login timeline without contacting the site
xhs login --verify     open the existing session for manual verification
xhs status [--check]   last known health; --check verifies online
xhs logout             clear local login, references and private cache`
