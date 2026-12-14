// Package mirror keeps an in-memory copy of the repository's issues and pull
// requests, filled by a poller and read by the command center, so the UI never
// calls GitHub.
package mirror

import (
	"sort"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/albertcbrown/ard/internal/github"
)

const (
	// MaxBodyBytes caps a stored body (16 KB), cut on a rune boundary.
	MaxBodyBytes = 16 * 1024
	// ClosedKeep is how long a closed item stays in the mirror.
	ClosedKeep = 7 * 24 * time.Hour
	// maxEdges bounds a stored blocked-by list.
	maxEdges = 20
)

// Edge is one "blocked by" dependency. Repo is "" for this repository.
type Edge struct {
	Repo   string
	Number int
	State  string // "open", "closed" or ""
	Reason string // close reason
}

// Item is one issue or pull request. Title, Author, Body and labels are raw,
// untrusted text.
type Item struct {
	Number      int
	IsPR        bool
	Title       string
	Author      string
	Body        string // capped at MaxBodyBytes
	State       string // "open" or "closed"
	StateReason string
	Labels      []string
	Assignees   []string
	UpdatedAt   time.Time
	ClosedAt    time.Time
	BlockedBy   []Edge
	HeadSHA     string // PRs; filled in a later part
	Draft       bool   // PRs; filled in a later part
}

// Counts are request counters for the dashboard.
type Counts struct {
	REST, NotModified, Resyncs int64
}

// Mirror is the store. It is safe for concurrent use; every read returns
// copies.
type Mirror struct {
	now func() time.Time

	mu       sync.RWMutex
	items    map[int]Item
	lastPoll time.Time
	loaded   bool
	counts   Counts
}

// New returns an empty mirror; now is the clock (time.Now when nil).
func New(now func() time.Time) *Mirror {
	if now == nil {
		now = time.Now
	}
	return &Mirror{now: now, items: map[int]Item{}}
}

// CutBody cuts s to MaxBodyBytes on a rune boundary.
func CutBody(s string) string {
	if len(s) <= MaxBodyBytes {
		return s
	}
	n := MaxBodyBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func fromIssue(is github.Issue) Item {
	it := Item{
		Number: is.Number, IsPR: is.IsPR, Title: is.Title, Author: is.Author,
		Body: CutBody(is.Body), State: string(is.State), StateReason: string(is.StateReason),
		Labels:    append([]string(nil), is.Labels...),
		Assignees: append([]string(nil), is.Assignees...),
		UpdatedAt: is.UpdatedAt,
	}
	if is.ClosedAt != nil {
		it.ClosedAt = *is.ClosedAt
	}
	return it
}

func (it Item) clone() Item {
	it.Labels = append([]string(nil), it.Labels...)
	it.Assignees = append([]string(nil), it.Assignees...)
	it.BlockedBy = append([]Edge(nil), it.BlockedBy...)
	return it
}

// closedAt is when a closed item closed: ClosedAt, else UpdatedAt.
func (it Item) closedAt() time.Time {
	if !it.ClosedAt.IsZero() {
		return it.ClosedAt
	}
	return it.UpdatedAt
}

// upsert stores is, keeping the blockers and PR fields already known.
// The caller holds m.mu.
func (m *Mirror) upsert(is github.Issue) {
	if is.Number <= 0 {
		return
	}
	it := fromIssue(is)
	if old, ok := m.items[is.Number]; ok {
		it.BlockedBy = old.BlockedBy
		it.HeadSHA, it.Draft = old.HeadSHA, old.Draft
	}
	m.items[is.Number] = it
}

// prune drops closed items older than ClosedKeep. The caller holds m.mu.
func (m *Mirror) prune(now time.Time) {
	for n, it := range m.items {
		if it.State == string(github.StateClosed) && now.Sub(it.closedAt()) > ClosedKeep {
			delete(m.items, n)
		}
	}
}

// Apply upserts items (a delta) and prunes expired closed items.
func (m *Mirror) Apply(items []github.Issue, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, is := range items {
		m.upsert(is)
	}
	m.prune(now)
}

// Replace upserts a full listing and drops every item absent from it.
func (m *Mirror) Replace(items []github.Issue, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	seen := make(map[int]bool, len(items))
	for _, is := range items {
		seen[is.Number] = true
		m.upsert(is)
	}
	for n := range m.items {
		if !seen[n] {
			delete(m.items, n)
		}
	}
	m.prune(now)
}

// Drop removes item n (deleted or transferred).
func (m *Mirror) Drop(n int) {
	m.mu.Lock()
	delete(m.items, n)
	m.mu.Unlock()
}

// Get returns item n.
func (m *Mirror) Get(n int) (Item, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	it, ok := m.items[n]
	return it.clone(), ok
}

func (m *Mirror) list(state string) []Item {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Item
	for _, it := range m.items {
		if (it.State == string(github.StateClosed)) == (state == string(github.StateClosed)) {
			out = append(out, it.clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}

// Open returns the open issues and pull requests by number.
func (m *Mirror) Open() []Item { return m.list("open") }

// Closed returns the closed items kept in the mirror by number.
func (m *Mirror) Closed() []Item { return m.list("closed") }

// SetBlockers replaces the blocked-by edges of item n (none clears them).
func (m *Mirror) SetBlockers(n int, edges []Edge) {
	if len(edges) > maxEdges {
		edges = edges[:maxEdges]
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if it, ok := m.items[n]; ok {
		it.BlockedBy = append([]Edge(nil), edges...)
		m.items[n] = it
	}
}

// MarkPoll records a successful poll at t.
func (m *Mirror) MarkPoll(t time.Time) {
	m.mu.Lock()
	m.lastPoll = t
	m.mu.Unlock()
}

// LastPoll is the time of the last successful poll; zero before the first.
func (m *Mirror) LastPoll() time.Time {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastPoll
}

// MarkLoaded records that the first full listing completed.
func (m *Mirror) MarkLoaded() {
	m.mu.Lock()
	m.loaded = true
	m.mu.Unlock()
}

// Loaded reports whether the first full listing completed.
func (m *Mirror) Loaded() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.loaded
}

// Count adds to the request counters.
func (m *Mirror) Count(rest, notModified, resyncs int64) {
	m.mu.Lock()
	m.counts.REST += rest
	m.counts.NotModified += notModified
	m.counts.Resyncs += resyncs
	m.mu.Unlock()
}

// Counts returns the request counters.
func (m *Mirror) Counts() Counts {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.counts
}
