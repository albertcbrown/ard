package effects

import (
	"context"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
)

// MirrorSink is the part of the mirror the write-through decorator updates.
// *mirror.Mirror satisfies it.
type MirrorSink interface {
	AddLabels(n int, labels ...string)
	RemoveLabel(n int, label string)
	SetState(n int, state, reason string, ts time.Time)
	AddBlocker(n int, e mirror.Edge)
	RemoveBlocker(n int, e mirror.Edge)
	Get(n int) (mirror.Item, bool)
}

// Change describes one write applied to the mirror. Kind is "labels",
// "state" or "blocker".
type Change struct {
	Number         int
	Kind           string
	Added, Removed []string
	State, Reason  string
}

// ChangeHook receives each Change after it is applied. Part 4 (change
// events) plugs in here; it is nil today and nothing is emitted.
type ChangeHook func(Change)

// Mirrored applies each accepted label, state or blocker write to the mirror.
type Mirrored struct {
	Effects
	sink MirrorSink
	hook ChangeHook
}

// WithMirror wraps fx so that each write GitHub accepts is applied to sink.
// It returns fx unchanged in dry-run mode or when sink is nil, so dry-run can
// never touch the mirror.
func WithMirror(fx Effects, sink MirrorSink, hook ChangeHook) Effects {
	if fx == nil || fx.DryRun() || sink == nil {
		return fx
	}
	return &Mirrored{Effects: fx, sink: sink, hook: hook}
}

func (m *Mirrored) emit(c Change) {
	if m.hook != nil {
		m.hook(c)
	}
}

// The writer methods return no response, so the mirror keeps the item's
// updated_at; the next delta poll reconciles (newer GitHub data wins).

// AddLabels adds labels on GitHub, then in the mirror.
func (m *Mirrored) AddLabels(ctx context.Context, n int, labels ...string) error {
	if err := m.Effects.AddLabels(ctx, n, labels...); err != nil {
		return err
	}
	m.sink.AddLabels(n, labels...)
	m.emit(Change{Number: n, Kind: "labels", Added: append([]string(nil), labels...)})
	return nil
}

// RemoveLabel removes a label on GitHub, then in the mirror.
func (m *Mirrored) RemoveLabel(ctx context.Context, n int, label string) error {
	if err := m.Effects.RemoveLabel(ctx, n, label); err != nil {
		return err
	}
	m.sink.RemoveLabel(n, label)
	m.emit(Change{Number: n, Kind: "labels", Removed: []string{label}})
	return nil
}

// UpdateIssue updates GitHub, then mirrors a state change. Title and body
// changes are not mirrored.
func (m *Mirrored) UpdateIssue(ctx context.Context, n int, u github.IssueUpdate) error {
	if err := m.Effects.UpdateIssue(ctx, n, u); err != nil {
		return err
	}
	if u.State != nil {
		reason := ""
		if u.StateReason != nil {
			reason = string(*u.StateReason)
		}
		m.sink.SetState(n, string(*u.State), reason, time.Time{})
		st := string(*u.State)
		if st == string(github.StateClosed) {
			m.emit(Change{Number: n, Kind: "state", State: st, Reason: reason})
		} else {
			m.emit(Change{Number: n, Kind: "state", State: st})
		}
	}
	return nil
}

// UpdateIssueBody replaces the body on GitHub; the body is not mirrored. It
// goes straight to the inner value, so nothing is applied twice.
func (m *Mirrored) UpdateIssueBody(ctx context.Context, n int, body string) error {
	return m.Effects.UpdateIssueBody(ctx, n, body)
}

// DeleteBlockedBy removes the edge on GitHub, then from the mirror.
func (m *Mirrored) DeleteBlockedBy(ctx context.Context, n, blocker int) error {
	if err := m.Effects.DeleteBlockedBy(ctx, n, blocker); err != nil {
		return err
	}
	m.sink.RemoveBlocker(n, mirror.Edge{Number: blocker})
	m.emit(Change{Number: n, Kind: "blocker"})
	return nil
}

// AddBlockedBy adds the edge on GitHub, then in the mirror.
func (m *Mirrored) AddBlockedBy(ctx context.Context, n, blocker int) error {
	if err := m.Effects.AddBlockedBy(ctx, n, blocker); err != nil {
		return err
	}
	e := mirror.Edge{Number: blocker}
	if b, ok := m.sink.Get(blocker); ok {
		e.State, e.Reason = b.State, b.StateReason
	}
	m.sink.AddBlocker(n, e)
	m.emit(Change{Number: n, Kind: "blocker"})
	return nil
}
