package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const freshFor = 10 * time.Minute
const retainFor = 24 * time.Hour

type record struct {
	Alias  string `json:",omitempty"`
	Note   Note
	Images []Asset
	Video  Asset
}

type cache string

func (c cache) path(name string) string { return filepath.Join(string(c), name) }
func (c cache) key(u *url.URL) string {
	key := u.String()
	if m := notePath.FindStringSubmatch(u.Path); !short(u) && m != nil {
		// Equivalent signed links share a record; never grant an unsigned lookup a signed result.
		if token := u.Query().Get("xsec_token"); token != "" {
			key = m[1] + ":" + token
		}
	}
	return c.path(fmt.Sprintf("%x.json", sha256.Sum256([]byte(key))))
}

func (c cache) load(u *url.URL) (Note, time.Time) {
	return c.lookup(c.key(u), u, short(u))
}
func (c cache) lookup(p string, u *url.URL, follow bool) (Note, time.Time) {
	f, e := os.Open(p)
	if e != nil {
		return Note{}, time.Time{}
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() > 8<<20 || time.Since(st.ModTime()) < 0 || time.Since(st.ModTime()) >= retainFor {
		return Note{}, time.Time{}
	}
	var r record
	dec := json.NewDecoder(f)
	dec.UseNumber()
	if dec.Decode(&r) != nil {
		return Note{}, time.Time{}
	}
	if follow && len(r.Alias) == 64 {
		if _, e := hex.DecodeString(r.Alias); e == nil {
			return c.lookup(c.path(r.Alias+".json"), u, false)
		}
	}
	if r.Note.ID == "" || r.Note.Preview {
		return Note{}, time.Time{}
	}
	if m := notePath.FindStringSubmatch(u.Path); !short(u) && m != nil && m[1] != r.Note.ID {
		return Note{}, time.Time{}
	}
	r.Note.Images = r.Images
	r.Note.Video = r.Video
	return r.Note, st.ModTime()
}
func (c cache) write(path string, v any) error {
	f, e := os.CreateTemp(string(c), ".tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(v)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func (c cache) alias(original, resolved *url.URL) {
	key := filepath.Base(c.key(resolved))
	c.write(c.key(original), record{Alias: key[:64]})
}

// Bind the short link before fetching detail. Even a failed refresh must
// not allow a later fallback to another token's copy.
func (c cache) rebind(original, resolved *url.URL, refresh bool) (Note, time.Time) {
	if resolved.Query().Get("xsec_token") != "" {
		c.alias(original, resolved)
		if !refresh {
			return c.load(resolved)
		}
	} else {
		key := c.key(original)
		direct, at := c.lookup(key, resolved, false)
		if direct.ID == "" {
			_ = os.Remove(key)
		}
		if !refresh {
			return direct, at
		}
	}
	return Note{}, time.Time{}
}

func (c cache) store(n Note, original, resolved *url.URL) {
	if n.Preview {
		return
	}
	r := record{Note: n, Images: n.Images, Video: n.Video}
	if short(original) && resolved.Query().Get("xsec_token") != "" {
		c.write(c.key(resolved), r)
		c.alias(original, resolved)
	} else {
		c.write(c.key(original), r)
	}
	entries, _ := os.ReadDir(string(c))
	for _, entry := range entries {
		if len(entry.Name()) == 69 && filepath.Ext(entry.Name()) == ".json" {
			if st, e := entry.Info(); e == nil && time.Since(st.ModTime()) >= retainFor {
				_ = os.Remove(c.path(entry.Name()))
			}
		}
	}
}

// Serialize cold web lookups across CLI processes, not downloads or warm reads.
func (c cache) lock(ctx context.Context) (func(), error) {
	return lockFile(ctx, c.path("lookup.lock"))
}
func lockFile(ctx context.Context, path string) (func(), error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		unlock, e := tryLock(path)
		if e != nil || unlock != nil {
			return unlock, e
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(60 * time.Millisecond):
		}
	}
}

type gate struct {
	Next              time.Time
	Pause             time.Time
	Empty             time.Time
	EmptyKey, EmptyID string
	Reason            string
}
type paused struct{ gate }

func (p paused) Error() string {
	return fmt.Sprintf("%s; retry after %s", p.Reason, p.Pause.UTC().Format(time.RFC3339))
}
func (p paused) Unwrap() error { return limited }
func (g *gate) observe(e error, now time.Time, key, id string) {
	g.Next = now.Add(time.Second)
	var t throttle
	switch {
	case errors.As(e, &t):
		g.Pause = t.until
		g.Reason = "rate limited"
	case errors.Is(e, login):
		g.Pause = now.Add(time.Minute)
		g.Reason = "login redirect"
	case errors.Is(e, shell):
		// A single empty page can be note-specific. Consecutive empty pages
		// followed by login redirects are a reason to slow down globally.
		if g.EmptyID != id && !g.Empty.IsZero() && now.Sub(g.Empty) < 90*time.Second {
			g.Pause = now.Add(time.Minute)
			g.Reason = "repeated empty pages and login redirects"
		}
		g.Empty = now
		g.EmptyKey = key
		g.EmptyID = id
	case e == nil:
		g.Empty = time.Time{}
	}
}

// A zero cutoff permits normal cache hits and stale fallback. Otherwise
// only publications newer than the requesting operation may be reused.
func fresh(at time.Time, ttl time.Duration, after time.Time) bool {
	age := time.Since(at)
	return age >= 0 && age < ttl && at.After(after)
}

func (s *session) readNote(ctx context.Context, u *url.URL, after time.Time) (Note, bool, error) {
	base, err := os.UserCacheDir()
	c := cache(filepath.Join(base, "xhs", "v2"))
	if s != nil {
		c = cache(s.home().path("notes"))
		if os.MkdirAll(string(c), 0700) != nil {
			return Note{}, false, stateFailure
		}
	} else if err != nil || os.MkdirAll(string(c), 0700) != nil {
		return Note{}, false, trafficFailure
	}
	refresh := !after.IsZero()
	if !refresh {
		if n, at := c.load(u); fresh(at, freshFor, after) {
			return n, true, nil
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	unlock, e := c.lock(ctx)
	if e != nil {
		return Note{}, false, e
	}
	defer unlock()
	old, at := c.load(u)
	if fresh(at, freshFor, after) {
		return old, true, nil
	}
	if refresh {
		old = Note{}
	}
	var g gate
	state := c.path("web-state")
	if st, e := os.Lstat(state); e == nil {
		if !st.Mode().IsRegular() || st.Size() > 4096 {
			return Note{}, false, trafficFailure
		}
		b, err := os.ReadFile(state)
		if err != nil || json.Unmarshal(b, &g) != nil {
			return Note{}, false, trafficFailure
		}
	} else if !os.IsNotExist(e) {
		return Note{}, false, trafficFailure
	}
	fallback := func(e error) (Note, bool, error) {
		// Short-link and gate refusals can happen before Chrome opens a tab.
		if ctx.Value(batchKey{}) != nil && errors.Is(e, limited) {
			return Note{}, false, e
		}
		if old.ID != "" && ctx.Err() == nil && (errors.Is(e, limited) || errors.Is(e, transient) || errors.Is(e, context.DeadlineExceeded) || errors.Is(e, login) || errors.Is(e, shell)) {
			old.StaleAt = at.UTC().Format(time.RFC3339)
			return old, true, nil
		}
		return Note{}, false, e
	}
	if time.Now().Before(g.Pause) {
		switch g.Reason {
		case "login redirect", "rate limited", "interrupted lookup", "repeated empty pages and login redirects":
		default:
			return Note{}, false, trafficFailure
		}
		return fallback(paused{g})
	}
	key := filepath.Base(c.key(u))
	if g.EmptyKey == key && time.Since(g.Empty) < time.Minute {
		return fallback(shell)
	}
	if delay := time.Until(g.Next); delay > 0 {
		select {
		case <-ctx.Done():
			return Note{}, false, ctx.Err()
		case <-time.After(min(delay, time.Second)):
		}
	}
	var n Note
	var resolved *url.URL
	var reused bool
	e = withTraffic(ctx, false, func() error {
		if err := c.write(state, g); err != nil {
			return trafficFailure
		}
		network, stop := context.WithTimeout(ctx, 32*time.Second)
		defer stop()
		var e error
		resolved, e = resolve(network, u)
		var id string
		if e == nil {
			id = notePath.FindStringSubmatch(resolved.Path)[1]
			if short(u) {
				old, at = c.rebind(u, resolved, refresh)
				if fresh(at, freshFor, after) {
					n, reused = old, true
				}
			}
			if !reused {
				if s == nil {
					n, e = detail(network, resolved)
				} else {
					n, e = s.detail(network, resolved)
				}
			}
		}
		g.observe(e, time.Now(), key, id)
		if c.write(state, g) != nil {
			return errors.Join(trafficFailure, e)
		}
		return e
	})
	if e != nil {
		if errors.Is(e, trafficFailure) {
			return Note{}, false, e
		}
		if g.Pause.After(time.Now()) {
			return fallback(paused{g})
		}
		return fallback(e)
	}
	if reused {
		return n, true, nil
	}
	c.store(n, u, resolved)
	return n, false, nil
}
