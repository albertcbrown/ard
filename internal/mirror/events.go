package mirror

import "slices"

// Event kinds.
const (
	KindLabels  = "labels"  // labels were added or removed
	KindState   = "state"   // the item closed or reopened
	KindBlocker = "blocker" // the blocked-by edges changed
	KindNew     = "new"     // the item entered the mirror after the first load
	KindPR      = "pr"      // a pull request's head, draft state, checks or reviews changed
)

// Event is one change to an item, from a poll delta or a write-through.
type Event struct {
	Number         int
	Kind           string
	Added, Removed []string // labels, for KindLabels and KindNew
	State, Reason  string   // the new state and its reason, for KindState
	IsPR           bool
	// For KindPR: the new head, the checks state before and after (on the
	// same head; "" when the head changed), and whether the reviews changed.
	Head                 string
	ChecksFrom, ChecksTo string
	ReviewsChanged       bool
}

// Subscribe registers fn to receive every change event. Events are delivered
// after the mirror's lock is released, on the goroutine that made the change,
// so fn may read the mirror but must not block. No event is sent before the
// first full listing completes.
func (m *Mirror) Subscribe(fn func(Event)) {
	if fn == nil {
		return
	}
	m.mu.Lock()
	m.subs = append(m.subs, fn)
	m.mu.Unlock()
}

// note records the events that turn old into cur. The caller holds m.mu and
// must call flush after releasing it.
func (m *Mirror) note(old Item, had bool, cur Item) {
	if !m.loaded || len(m.subs) == 0 {
		return
	}
	if !had {
		m.pending = append(m.pending, Event{Number: cur.Number, Kind: KindNew, Added: slices.Clone(cur.Labels), State: cur.State, Reason: cur.StateReason, IsPR: cur.IsPR})
		return
	}
	var added, removed []string
	for _, l := range cur.Labels {
		if !hasString(old.Labels, l) {
			added = append(added, l)
		}
	}
	for _, l := range old.Labels {
		if !hasString(cur.Labels, l) {
			removed = append(removed, l)
		}
	}
	if len(added) > 0 || len(removed) > 0 {
		m.pending = append(m.pending, Event{Number: cur.Number, Kind: KindLabels, Added: added, Removed: removed, IsPR: cur.IsPR})
	}
	if old.State != cur.State || old.StateReason != cur.StateReason {
		m.pending = append(m.pending, Event{Number: cur.Number, Kind: KindState, State: cur.State, Reason: cur.StateReason, IsPR: cur.IsPR})
	}
	if cur.IsPR {
		m.notePR(old, cur)
	}
	if !sameEdges(old.BlockedBy, cur.BlockedBy) {
		m.pending = append(m.pending, Event{Number: cur.Number, Kind: KindBlocker, IsPR: cur.IsPR})
	}
}

func sameEdges(a, b []Edge) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		if !slices.Contains(b, x) {
			return false
		}
	}
	return true
}

// flush delivers the pending events. It must be called without m.mu held.
func (m *Mirror) flush() {
	m.mu.Lock()
	evs, subs := m.pending, slices.Clone(m.subs)
	m.pending = nil
	m.mu.Unlock()
	for _, ev := range evs {
		for _, fn := range subs {
			fn(ev)
		}
	}
}

// notePR records a KindPR event when a pull request's head, draft state,
// check state (on an unchanged head) or review set changed.
func (m *Mirror) notePR(old, cur Item) {
	ev := Event{Number: cur.Number, Kind: KindPR, IsPR: true, Head: cur.HeadSHA}
	changed := old.HeadSHA != cur.HeadSHA || old.Draft != cur.Draft
	if (old.Checks.Head == cur.Checks.Head || old.Checks.State == "") && old.Checks.State != cur.Checks.State {
		ev.ChecksFrom, ev.ChecksTo = old.Checks.State, cur.Checks.State
		changed = true
	}
	if !slices.Equal(old.Reviews, cur.Reviews) {
		ev.ReviewsChanged = true
		changed = true
	}
	if changed {
		m.pending = append(m.pending, ev)
	}
}
