package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

const defaultPause = 2 * time.Minute

type throttle struct{ until time.Time }

func (t throttle) Error() string {
	return "rate limited; retry after " + t.until.UTC().Format(time.RFC3339)
}
func (t throttle) Unwrap() error { return limited }
func retryTime(s string) time.Time {
	now := time.Now()
	s = strings.TrimSpace(s)
	if secs, e := strconv.ParseUint(s, 10, 32); e == nil && secs > 0 {
		return now.Add(time.Duration(secs) * time.Second)
	}
	if at, e := http.ParseTime(s); e == nil && at.After(now) {
		return at
	}
	return now.Add(defaultPause)
}

// Both a navigation and a search POST can return a refusal before the
// website renders any account or challenge UI.
func refusal(status int64) error {
	switch status {
	case 401:
		return invalidSession
	case 403:
		return restricted
	case 429:
		return limited
	case 461, 471:
		return challenge
	}
	return nil
}

// Both transports stop immediately on site-wide refusals. A 401 needs
// context: a public login redirect, a page, and a background API differ.
func responseStop(status int64, delay string) error {
	err := refusal(status)
	switch {
	case err == limited || status == 503 && delay != "":
		return throttle{retryTime(delay)}
	case err == invalidSession:
		return nil
	default:
		return err
	}
}
