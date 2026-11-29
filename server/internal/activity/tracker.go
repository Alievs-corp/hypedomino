package activity

import (
	"context"
	"sync"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/matchreward"
)

const finalFlushTimeout = 5 * time.Second

type Visit struct {
	Day     time.Time
	Account string
}

type Recorder interface {
	Record(ctx context.Context, visits []Visit) error
}

type Tracker struct {
	recorder Recorder
	now      func() time.Time

	mu      sync.Mutex
	day     time.Time
	seen    map[string]struct{}
	pending []Visit
}

func NewTracker(recorder Recorder, now func() time.Time) *Tracker {
	return &Tracker{recorder: recorder, now: now, seen: map[string]struct{}{}}
}

func (t *Tracker) Active(account string) {
	day := matchreward.EconomyDay(t.now())
	t.mu.Lock()
	defer t.mu.Unlock()
	if !day.Equal(t.day) {
		t.day = day
		t.seen = map[string]struct{}{}
	}
	if _, seen := t.seen[account]; seen {
		return
	}
	t.seen[account] = struct{}{}
	t.pending = append(t.pending, Visit{Day: day, Account: account})
}

func (t *Tracker) Flush(ctx context.Context) error {
	t.mu.Lock()
	visits := t.pending
	t.pending = nil
	t.mu.Unlock()
	if len(visits) == 0 {
		return nil
	}
	err := t.recorder.Record(ctx, visits)
	if err != nil {
		t.mu.Lock()
		t.pending = append(visits, t.pending...)
		t.mu.Unlock()
	}
	return err
}

func (t *Tracker) Run(ctx context.Context, every time.Duration, failed func(error)) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if err := t.Flush(ctx); err != nil && ctx.Err() == nil {
				failed(err)
			}
		case <-ctx.Done():
			final, cancel := context.WithTimeout(context.WithoutCancel(ctx), finalFlushTimeout)
			if err := t.Flush(final); err != nil {
				failed(err)
			}
			cancel()
			return
		}
	}
}
