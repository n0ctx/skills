package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"time"

	"github.com/chromedp/chromedp"
)

const batchHelp = "xhs batch 'REF_OR_SHARE' 'REF_OR_SHARE' ...   read 2–10 notes with one saved login; JSON array, stops on error"

func batchCommand(ctx context.Context, args []string, w io.Writer) error {
	if len(args) < 2 || len(args) > 10 {
		return errors.New(batchHelp)
	}
	rows, err := readBatch(ctx, args)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(rows)
}

// Pin one saved session for the entire batch. Do not hold its lease
// while writing to a pipe, and do not start Chrome for warm cache hits.
func readBatch(ctx context.Context, args []string) ([]result, error) {
	s, release, err := openSession(ctx, "")
	if err != nil {
		return nil, err
	}
	defer release()
	if s == nil {
		return nil, noSession
	}
	inputs := make([]*url.URL, len(args))
	for i, raw := range args {
		inputs[i], err = s.resolveInput(raw)
		if err != nil {
			return nil, err
		}
	}
	scope := &browserBatch{owner: ctx, profile: s.profile()}
	defer scope.close()
	ctx = context.WithValue(ctx, batchKey{}, scope)
	rows := make([]result, 0, len(inputs))
	for _, u := range inputs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, _, err := s.readNote(ctx, u, time.Time{})
		if err != nil {
			return nil, err
		}
		// A stale cache fallback may have consumed the page error. Never
		// continue after a refusal or an unconfirmed tab shutdown.
		if scope.stop != nil {
			return nil, scope.stop
		}
		rows = append(rows, project(n, nil, false))
	}
	return rows, nil
}

type batchKey struct{}
type browserBatch struct {
	owner   context.Context
	profile string
	process *browserProcess
	stop    error
}

func (b *browserBatch) close() {
	if b.process != nil {
		b.process.close()
	}
}

// Only the blank parent tab survives a read. A fresh child gets its own
// listeners, cancellation and navigation, under the normal per-note budget.
func (b *browserBatch) page(ctx context.Context, extra chrome, profile string, f func(context.Context) error) (err error) {
	if profile != b.profile {
		return wrongAccount
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if b.process == nil {
		life, cancel := context.WithCancel(b.owner)
		detach := context.AfterFunc(ctx, cancel)
		proc, err := extra.start(life, profile, backgroundPage)
		stopped := detach()
		if err != nil {
			cancel()
			return err
		}
		b.process = &browserProcess{ctx: proc.ctx, close: func() { defer cancel(); proc.close() }}
		if !stopped {
			return ctx.Err()
		}
	}
	tab, closeTab := chromedp.NewContext(b.process.ctx)
	defer closeTab()
	defer func() {
		// Never reuse a browser if we cannot confirm tab cleanup. Preserve
		// the original error so a refusal still reaches the traffic gate.
		err = b.finishPage(err, chromedp.Cancel(tab))
	}()
	action, cancel := tabContext(tab, ctx)
	defer cancel()
	if err := chromedp.Run(action); err != nil {
		return webFailure
	}
	return runPageAction(action, backgroundPage, f)
}

func (b *browserBatch) finishPage(pageErr, closeErr error) error {
	if closeErr != nil {
		if pageErr == nil {
			pageErr = webFailure
		}
		b.stop = pageErr
	} else if errors.Is(pageErr, limited) {
		b.stop = pageErr
	}
	return pageErr
}

// Keep the caller's deadline distinct from an explicit cancellation.
// The tab inherits Chrome's values, not the per-note network context.
func tabContext(tab, request context.Context) (context.Context, context.CancelFunc) {
	var action context.Context
	var cancel context.CancelFunc
	if deadline, ok := request.Deadline(); ok {
		action, cancel = context.WithDeadline(tab, deadline)
	} else {
		action, cancel = context.WithCancel(tab)
	}
	detach := context.AfterFunc(request, func() {
		if request.Err() == context.Canceled {
			cancel()
		}
	})
	return action, func() { detach(); cancel() }
}
