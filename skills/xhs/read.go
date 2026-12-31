package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"time"
)

// Pin the original URL and profile, not a lease. No lock survives into
// a media transfer, and an anonymous retry cannot pick up a new login.
type noteRead struct {
	source  *url.URL
	profile string
	note    Note
	cached  bool
}

func (o options) loadNote(ctx context.Context, raw string, anonymous bool, previous *noteRead) (noteRead, error) {
	var s *session
	var e error
	if !anonymous && (previous == nil || previous.profile != "") {
		var release func()
		s, release, e = openSession(ctx, "")
		if e != nil {
			return noteRead{}, e
		}
		defer release()
	}
	var r noteRead
	if s != nil {
		r.profile = s.Dir
	}
	var after time.Time
	if previous != nil {
		if previous.profile != r.profile {
			return noteRead{}, staleRef
		}
		r.source = previous.source
		// A 410 invalidates even a result published during this command.
		after = time.Now()
	} else {
		r.source, e = s.resolveInput(raw)
		if e != nil {
			return noteRead{}, e
		}
		for _, bin := range []string{"ffmpeg", "ffprobe"} {
			if o.frames > 0 || o.audio && bin == "ffmpeg" {
				if _, e := exec.LookPath(bin); e != nil {
					return noteRead{}, fmt.Errorf("install %s or omit extraction flags", bin)
				}
			}
		}

		after = o.after
	}
	r.note, r.cached, e = s.readNote(ctx, r.source, after)
	return r, e
}

func (o options) read(ctx context.Context, raw string, anonymous bool) (result, error) {
	r, err := o.loadNote(ctx, raw, anonymous, nil)
	if err != nil {
		return result{}, err
	}
	var files []File
	if o.download || o.audio || o.frames > 0 || o.live || o.image != 0 {
		files, err = save(ctx, r.note, o)
		if errors.Is(err, expired) && r.cached && r.note.StaleAt == "" && ctx.Err() == nil {
			r, err = o.loadNote(ctx, raw, anonymous, &r)
			if err == nil {
				files, err = save(ctx, r.note, o)
			}
		}
		if err != nil {
			return result{}, err
		}
	}
	return project(r.note, files, o.urls), nil
}
