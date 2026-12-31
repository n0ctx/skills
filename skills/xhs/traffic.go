package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Lock order: session (if any), note cache (if any), traffic. No browser,
// cache or session lock may be acquired by a traffic callback.
type trafficState struct {
	Outcome  string    `json:"outcome"`
	Until    time.Time `json:"until"`
	SiteCode string    `json:"site_code,omitempty"`
}

var trafficFailure = failure{"traffic_storage", "cannot safely read or save request state; check local xhs/traffic storage before retrying"}

func trafficDir() (cache, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", trafficFailure
	}
	return cache(filepath.Join(base, "xhs", "traffic")), nil
}

func (c cache) traffic() (trafficState, error) {
	var s trafficState
	path := c.path("state")
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil || !st.Mode().IsRegular() || st.Size() > 1024 {
		return s, trafficFailure
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &s) != nil || s.Until.IsZero() {
		return trafficState{}, trafficFailure
	}
	switch s.Outcome {
	case "active", "spacing", "interrupted", "limited", "verification", "restricted":
		if s.Outcome != "restricted" || !validSiteCode.MatchString(s.SiteCode) {
			s.SiteCode = ""
		}
		return s, nil
	}
	return trafficState{}, trafficFailure
}

func (s trafficState) wait(ctx context.Context, verify bool) error {
	d := time.Until(s.Until)
	if d <= 0 {
		return ctx.Err()
	}
	switch s.Outcome {
	case "verification":
		if verify {
			return ctx.Err()
		}
		return challenge
	case "restricted":
		return restriction(s.SiteCode)
	case "limited":
		return throttle{s.Until}
	case "interrupted":
		return failure{"interrupted_request", "previous request outcome unknown; wait until " + s.Until.UTC().Format(time.RFC3339)}
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func outcome(err error, now time.Time) trafficState {
	var t throttle
	var f failure
	switch {
	case errors.As(err, &t):
		return trafficState{Outcome: "limited", Until: t.until}
	case errors.Is(err, limited):
		return trafficState{Outcome: "limited", Until: now.Add(defaultPause)}
	case errors.Is(err, challenge):
		return trafficState{Outcome: "verification", Until: now.Add(10 * time.Minute)}
	case errors.Is(err, restricted) || errors.As(err, &f) && f.Code == "search_refused":
		var r siteRestriction
		errors.As(err, &r)
		return trafficState{Outcome: "restricted", Until: now.Add(10 * time.Minute), SiteCode: r.SiteCode}
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return trafficState{Outcome: "interrupted", Until: now.Add(2 * time.Minute)}
	}
	return trafficState{Outcome: "spacing", Until: now.Add(time.Second)}
}

func withTraffic(ctx context.Context, verify bool, do func() error) error {
	c, err := trafficDir()
	if err != nil || privateDir(string(c)) != nil {
		return trafficFailure
	}
	wait, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	unlock, err := c.lock(wait)
	if err != nil {
		if wait.Err() != nil {
			return wait.Err()
		}
		return trafficFailure
	}
	defer unlock()
	prev, err := c.traffic()
	if err != nil {
		return err
	}
	path := c.path("state")
	// An active marker under an exclusive lock belongs to a dead owner.
	// Its start time cannot bound when the last request left the machine.
	if prev.Outcome == "active" {
		prev = trafficState{Outcome: "interrupted", Until: time.Now().UTC().Add(2 * time.Minute)}
		if c.write(path, prev) != nil {
			return trafficFailure
		}
	}
	if err = prev.wait(wait, verify); err != nil {
		return err
	}
	pending := trafficState{Outcome: "active", Until: time.Now().UTC()}
	if prev.Outcome == "verification" && prev.Until.After(pending.Until) {
		pending = prev
	}
	if c.write(path, pending) != nil {
		return trafficFailure
	}
	err = do()
	next := outcome(err, time.Now().UTC())
	next.Until = next.Until.UTC()
	if verify && err != nil && prev.Outcome == "verification" && prev.Until.After(next.Until) {
		// A failed attempt cannot clear verification early. A new rate
		// limit or interrupted operation must also block manual retries.
		if next.Outcome == "spacing" {
			next = prev
		} else {
			next.Until = prev.Until
		}
	}
	if c.write(path, next) != nil {
		return errors.Join(trafficFailure, err)
	}
	return err
}
