package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	agent     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36"
	freshFor  = 10 * time.Minute
	pause     = 10 * time.Minute
	spacing   = time.Second
	pageLimit = 8 << 20
)

// store holds the page cache and the request gate shared by all bili processes.
type store struct {
	dir    string
	client *http.Client
}

func newStore(dir string, rt http.RoundTripper) (*store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &store{dir, &http.Client{Transport: rt, Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

var openStore = func() (*store, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	return newStore(filepath.Join(base, "bili"), http.DefaultTransport)
}

func (s *store) path(name string) string { return filepath.Join(s.dir, name+".json") }

func (s *store) write(name string, v any) error { return writeJSON(s.path(name), v) }

// writeJSON replaces a file in one step, so readers never see half of it.
func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (s *store) load(name string, v any) bool {
	st, err := os.Stat(s.path(name))
	if err != nil || time.Since(st.ModTime()) > freshFor {
		return false
	}
	b, err := os.ReadFile(s.path(name))
	return err == nil && json.Unmarshal(b, v) == nil
}

// save is best effort and drops expired entries so the cache stays small.
func (s *store) save(name string, v any) {
	_ = s.write(name, v)
	old, _ := filepath.Glob(filepath.Join(s.dir, "*.json"))
	for _, p := range old {
		if st, err := os.Stat(p); err == nil && p != s.path(gateName) && time.Since(st.ModTime()) > freshFor {
			_ = os.Remove(p)
		}
	}
}

const gateName = "gate"

type gate struct {
	Next   time.Time `json:"next"`
	Reason string    `json:"reason,omitempty"`
}

func refused(g gate) error {
	return failure{Code: "refused", Message: "Bilibili refused access (" + g.Reason + "); stop and do not retry another way", Until: g.Next.UTC().Format(time.RFC3339)}
}

func (s *store) lock(ctx context.Context) (unlock func(), err error) {
	f, err := os.OpenFile(filepath.Join(s.dir, "gate.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	for end := time.Now().Add(45 * time.Second); syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil; {
		err := sleep(ctx, 100*time.Millisecond)
		if err == nil && time.Now().After(end) {
			err = failure{Code: "busy", Message: "another bili command is still running"}
		}
		if err != nil {
			f.Close()
			return nil, err
		}
	}
	return func() { f.Close() }, nil
}

func (s *store) gate() (g gate, err error) {
	b, err := os.ReadFile(s.path(gateName))
	if os.IsNotExist(err) {
		return g, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &g)
	}
	if err != nil {
		err = fmt.Errorf("cannot read request state %s: %w", s.path(gateName), err)
	}
	return g, err
}

// admit runs one site operation at a time across processes. A refusal blocks
// every later operation until the pause ends.
func (s *store) admit(ctx context.Context, do func() error) error {
	unlock, err := s.lock(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	g, err := s.gate()
	if err != nil {
		return err
	}
	if wait := time.Until(g.Next); wait > 0 {
		if g.Reason != "" {
			return refused(g)
		}
		if err := sleep(ctx, min(wait, spacing)); err != nil {
			return err
		}
	}
	err = do()
	g = gate{Next: time.Now().Add(spacing)}
	var r refusal
	if errors.As(err, &r) {
		g = gate{Next: time.Now().Add(pause), Reason: string(r)}
		err = refused(g)
	}
	return errors.Join(err, s.write(gateName, g))
}

type refusal string

func (r refusal) Error() string { return string(r) }

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func (s *store) fetch(ctx context.Context, raw string) (body, location string, err error) {
	err = s.admit(ctx, func() error {
		req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", agent)
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
		res, err := s.client.Do(req)
		if err != nil {
			return failure{Code: "network", Message: "cannot reach Bilibili: " + errors.Unwrap(err).Error()}
		}
		defer res.Body.Close()
		switch res.StatusCode {
		case 412, 429, 403:
			return refusal(fmt.Sprintf("HTTP %d", res.StatusCode))
		case 404:
			return failure{Code: "unavailable", Message: "video or link does not exist"}
		case 301, 302, 303, 307, 308:
			to, err := res.Location()
			if err != nil {
				return changed
			}
			location = to.String()
			return nil
		case 200:
		default:
			return failure{Code: "network", Message: fmt.Sprintf("Bilibili returned HTTP %d", res.StatusCode)}
		}
		b, err := io.ReadAll(io.LimitReader(res.Body, pageLimit+1))
		if err != nil {
			return failure{Code: "network", Message: "page transfer was interrupted"}
		}
		if len(b) > pageLimit {
			return changed
		}
		body = string(b)
		return nil
	})
	return
}

func (s *store) get(ctx context.Context, raw string) (string, error) {
	for range 3 {
		body, to, err := s.fetch(ctx, raw)
		if err != nil || to == "" {
			return body, err
		}
		u, err := url.Parse(to)
		if err != nil || u.Scheme != "https" || (u.Host != "www.bilibili.com" && u.Host != "search.bilibili.com") {
			return "", failure{Code: "unsupported", Message: "page redirected outside ordinary videos"}
		}
		if strings.HasPrefix(u.Path, "/bangumi/") || strings.HasPrefix(u.Path, "/cheese/") {
			return "", failure{Code: "unsupported", Message: "series and courses are not supported"}
		}
		raw = to
	}
	return "", changed
}

func (s *store) location(ctx context.Context, raw string) (string, error) {
	_, to, err := s.fetch(ctx, raw)
	if err == nil && to == "" {
		err = failure{Code: "unavailable", Message: "short link has expired or is invalid"}
	}
	return to, err
}
