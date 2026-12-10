package limits

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/state"
)

const (
	readingsKey = "limits.readings"
	missedKey   = "limits.missed"
)

// maxReadings bounds the persisted readings: a new window type is ignored
// once the book holds this many.
const maxReadings = 16

// Reading is the latest observed usage of one subscription window.
// Book.Gate (policy.go) gates agent jobs on it (#63).
type Reading struct {
	Window      string    `json:"window"`
	Utilization float64   `json:"utilization"` // as the stream reports it
	Status      string    `json:"status"`
	ResetsAt    time.Time `json:"resets_at"`
	ObservedAt  time.Time `json:"observed_at"`
}

// loadReadings reads the persisted readings; called by Open.
func (b *Book) loadReadings(ctx context.Context) error {
	v, err := b.meta.Meta(ctx, readingsKey)
	switch {
	case errors.Is(err, state.ErrNotFound):
		return nil
	case err != nil:
		return fmt.Errorf("open limits readings: %w", err)
	}
	var got map[string]Reading
	if err := json.Unmarshal([]byte(v), &got); err != nil {
		b.log.Warn("limits.corrupt", "key", readingsKey, "error", err)
	} else if got != nil {
		b.readings = got
	}
	return nil
}

// loadMissed reads the persisted missed-reading counter; called by Open. A
// corrupt value logs limits.corrupt and counts as 0.
func (b *Book) loadMissed(ctx context.Context) error {
	v, err := b.meta.Meta(ctx, missedKey)
	switch {
	case errors.Is(err, state.ErrNotFound):
		return nil
	case err != nil:
		return fmt.Errorf("open limits missed count: %w", err)
	}
	n, perr := strconv.Atoi(v)
	if perr != nil || n < 0 {
		b.log.Warn("limits.corrupt", "key", missedKey)
		return nil
	}
	b.missed = n
	return nil
}

// Missed counts one OAuth agent step that carried no usage reading. It is
// persisted before memory changes; a later Observe with readings resets it.
func (b *Book) Missed(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.missed >= maxMissed {
		return nil
	}
	if err := b.meta.SetMeta(ctx, missedKey, strconv.Itoa(b.missed+1)); err != nil {
		return fmt.Errorf("persist limits missed count: %w", err)
	}
	b.missed++
	return nil
}

// MissedCount is the number of consecutive OAuth steps with no reading.
func (b *Book) MissedCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.missed
}

// maxMissed bounds the counter.
const maxMissed = 1 << 20

// Observe records the latest reading of each window in ws, stamped with the
// book's clock, and persists them. A window whose reading is unchanged is
// skipped, so observing the same step twice neither logs nor writes twice.
// A new window type is ignored once the book holds 16. An empty ws is a no-op. On a persist error memory is unchanged.
func (b *Book) Observe(ctx context.Context, ws []agent.Window) error {
	if len(ws) == 0 {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.missed != 0 {
		if err := b.meta.SetMeta(ctx, missedKey, "0"); err != nil {
			return fmt.Errorf("reset limits missed count: %w", err)
		}
		b.missed = 0
	}
	now := b.now().UTC()
	next := make(map[string]Reading, len(b.readings)+len(ws))
	for k, r := range b.readings {
		next[k] = r
	}
	var changed []Reading
	for _, w := range ws {
		r := Reading{Window: w.Type, Utilization: w.Utilization, Status: w.Status, ResetsAt: w.ResetsAt.UTC(), ObservedAt: now}
		old, ok := next[w.Type]
		if !ok && len(next) >= maxReadings {
			continue
		}
		if ok && old.Utilization == r.Utilization && old.Status == r.Status && old.ResetsAt.Equal(r.ResetsAt) {
			continue
		}
		next[w.Type] = r
		changed = append(changed, r)
	}
	if len(changed) == 0 {
		return nil
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return fmt.Errorf("encode limits readings: %w", err)
	}
	if err := b.meta.SetMeta(ctx, readingsKey, string(raw)); err != nil {
		return fmt.Errorf("persist limits readings: %w", err)
	}
	b.readings = next
	for _, r := range changed {
		b.log.Info("limits.reading", "window", r.Window, "utilization", r.Utilization, "status", r.Status, "resets_at", r.ResetsAt)
	}
	return nil
}

// Readings returns a copy of the latest reading per window, sorted by window.
func (b *Book) Readings() []Reading {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Reading, 0, len(b.readings))
	for _, r := range b.readings {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Window < out[j].Window })
	return out
}
