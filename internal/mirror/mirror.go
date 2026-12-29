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
	"github.com/albertcbrown/ard/internal/labels"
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
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ClosedAt    time.Time
	BlockedBy   []Edge
	// BlockersKnown is true once the blocked-by edges were read (even if
	// there are none), so a loop may trust BlockedBy without a live call.
	BlockersKnown bool
	// Pull request fields, filled by the PR poller (ApplyPRs, SetPRDetail).
	HeadSHA   string
	Draft     bool
	HeadRef   string
	BaseRef   string
	Merged    bool
	Mergeable string // mergeable state; "" when unknown
	Reviews   []ReviewSummary
	Checks    ChecksSummary
	// DetailUpdatedAt is the item's UpdatedAt when Reviews and Checks were
	// read; zero when they never were.
	DetailUpdatedAt time.Time
}

// ReviewSummary is one review without its body (untrusted and large).
type ReviewSummary struct {
	Author, State, CommitSHA string
}

// ChecksSummary is the judged state of the checks on Head: "green", "red",
// "pending" or "none" ("" before the first read).
type ChecksSummary struct {
	Head    string
	State   string
	Pending []string
	ReadAt  time.Time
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
	subs     []func(Event)
	pending  []Event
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
		CreatedAt: is.CreatedAt,
		UpdatedAt: is.UpdatedAt,
	}
	if is.ClosedAt != nil {
		it.ClosedAt = *is.ClosedAt
	}
	return it
}

// Issue converts the item back to a github.Issue (fields the mirror keeps).
func (it Item) Issue() github.Issue {
	is := github.Issue{
		Number: it.Number, Title: it.Title, Author: it.Author, Body: it.Body,
		State: github.State(it.State), StateReason: github.StateReason(it.StateReason),
		Labels:    append([]string(nil), it.Labels...),
		Assignees: append([]string(nil), it.Assignees...),
		IsPR:      it.IsPR, CreatedAt: it.CreatedAt, UpdatedAt: it.UpdatedAt,
	}
	if !it.ClosedAt.IsZero() {
		c := it.ClosedAt
		is.ClosedAt = &c
	}
	return is
}

func (it Item) clone() Item {
	it.Labels = append([]string(nil), it.Labels...)
	it.Assignees = append([]string(nil), it.Assignees...)
	it.BlockedBy = append([]Edge(nil), it.BlockedBy...)
	it.Reviews = append([]ReviewSummary(nil), it.Reviews...)
	it.Checks.Pending = append([]string(nil), it.Checks.Pending...)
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
	old, had := m.items[is.Number]
	if had {
		// Same or older data never replaces the item: a write-through keeps
		// the old updated_at, and a poll must not revert it. Newer wins.
		if !is.UpdatedAt.After(old.UpdatedAt) {
			return
		}
		it.BlockedBy, it.BlockersKnown = old.BlockedBy, old.BlockersKnown
		it.HeadSHA, it.Draft, it.HeadRef, it.BaseRef = old.HeadSHA, old.Draft, old.HeadRef, old.BaseRef
		it.Merged, it.Mergeable, it.Reviews = old.Merged, old.Mergeable, old.Reviews
		it.Checks, it.DetailUpdatedAt = old.Checks, old.DetailUpdatedAt
	}
	m.items[is.Number] = it
	m.note(old, had, it)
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
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, is := range items {
		m.upsert(is)
	}
	m.prune(now)
}

// Replace upserts a full listing and drops every item absent from it.
func (m *Mirror) Replace(items []github.Issue, now time.Time) {
	defer m.flush()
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

// ApplyPRs stores the head, refs, draft and mergeable state of open pull
// requests, creating an item the delta poll has not seen yet. An existing
// item keeps its labels, state and updated_at: the delta poll owns them.
func (m *Mirror) ApplyPRs(prs []github.PullRequest) {
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, pr := range prs {
		if pr.Number <= 0 {
			continue
		}
		it, had := m.items[pr.Number]
		old := it.clone()
		if !had {
			it = Item{Number: pr.Number, IsPR: true, Title: pr.Title, Author: pr.Author,
				Body: CutBody(pr.Body), State: string(github.StateOpen), Labels: append([]string(nil), pr.Labels...)}
		}
		it.IsPR = true
		it.HeadSHA, it.Draft, it.HeadRef, it.BaseRef = pr.HeadSHA, pr.Draft, pr.HeadRef, pr.BaseRef
		it.Merged, it.Mergeable = pr.Merged, pr.MergeableState
		m.items[pr.Number] = it
		m.note(old, had, it)
	}
}

// SetPRDetail stores the reviews and the check summary read for PR n, and
// remembers the updated_at they were read at.
func (m *Mirror) SetPRDetail(n int, reviews []ReviewSummary, checks ChecksSummary) {
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[n]
	if !ok {
		return
	}
	old := it.clone()
	it.Reviews = append([]ReviewSummary(nil), reviews...)
	it.Checks = checks
	it.Checks.Pending = append([]string(nil), checks.Pending...)
	it.DetailUpdatedAt = it.UpdatedAt
	m.items[n] = it
	m.note(old, true, it)
}

// PRs returns the open pull request items by number.
func (m *Mirror) PRs() []Item {
	var out []Item
	for _, it := range m.Open() {
		if it.IsPR {
			out = append(out, it)
		}
	}
	return out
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
	defer m.flush()
	if len(edges) > maxEdges {
		edges = edges[:maxEdges]
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if it, ok := m.items[n]; ok {
		old := it.clone()
		it.BlockedBy = append([]Edge(nil), edges...)
		it.BlockersKnown = true
		m.items[n] = it
		m.note(old, true, it)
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

// AddLabels adds the labels item n lacks. It does nothing when n is absent.
// The writer methods below are the write-through API: they never touch the
// poll time or the counters.
func (m *Mirror) AddLabels(n int, labels ...string) {
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[n]
	if !ok {
		return
	}
	old := it.clone()
	for _, l := range labels {
		if !hasString(it.Labels, l) {
			it.Labels = append(it.Labels, l)
		}
	}
	m.items[n] = it
	m.note(old, true, it)
}

// RemoveLabel removes label from item n.
func (m *Mirror) RemoveLabel(n int, label string) {
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[n]
	if !ok {
		return
	}
	old := it.clone()
	out := make([]string, 0, len(it.Labels))
	for _, l := range it.Labels {
		if l != label {
			out = append(out, l)
		}
	}
	it.Labels = out
	m.items[n] = it
	m.note(old, true, it)
}

// SetState closes (state "closed", with reason) or reopens item n. ts is the
// close time; the clock is used when it is zero.
func (m *Mirror) SetState(n int, state, reason string, ts time.Time) {
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[n]
	if !ok {
		return
	}
	old := it.clone()
	if state == string(github.StateClosed) {
		if ts.IsZero() {
			ts = m.now()
		}
		it.State, it.StateReason, it.ClosedAt = state, reason, ts
	} else {
		it.State, it.StateReason, it.ClosedAt = string(github.StateOpen), "", time.Time{}
	}
	m.items[n] = it
	m.note(old, true, it)
}

// AddBlocker appends edge e to item n unless the same edge exists.
func (m *Mirror) AddBlocker(n int, e Edge) {
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[n]
	if !ok || len(it.BlockedBy) >= maxEdges {
		return
	}
	for _, o := range it.BlockedBy {
		if o.Repo == e.Repo && o.Number == e.Number {
			return
		}
	}
	old := it.clone()
	it.BlockedBy = append(it.BlockedBy, e)
	m.items[n] = it
	m.note(old, true, it)
}

// RemoveBlocker drops edge e from item n. It does nothing when n or the edge is absent.
func (m *Mirror) RemoveBlocker(n int, e Edge) {
	defer m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[n]
	if !ok {
		return
	}
	var keep []Edge
	for _, o := range it.BlockedBy {
		if o.Repo == e.Repo && o.Number == e.Number {
			continue
		}
		keep = append(keep, o)
	}
	if len(keep) == len(it.BlockedBy) {
		return
	}
	old := it.clone()
	it.BlockedBy = keep
	m.items[n] = it
	m.note(old, true, it)
}

// SetUpdatedAt moves item n's updated_at forward to t; it never moves back.
func (m *Mirror) SetUpdatedAt(n int, t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if it, ok := m.items[n]; ok && t.After(it.UpdatedAt) {
		it.UpdatedAt = t
		m.items[n] = it
	}
}

func hasString(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// Filter selects candidates. PR picks pull requests instead of issues.
type Filter struct {
	PR      bool
	Has     []string // every one must be present
	Without []string // none may be present
}

// Candidates returns the open items that match f, highest priority first
// (labels.Priority), then by number ascending. It returns nothing until the first
// full listing completed.
func (m *Mirror) Candidates(f Filter) []Item {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.loaded {
		return nil
	}
	var out []Item
	for _, it := range m.items {
		if it.State != string(github.StateOpen) || it.IsPR != f.PR {
			continue
		}
		ok := true
		for _, l := range f.Has {
			ok = ok && hasString(it.Labels, l)
		}
		for _, l := range f.Without {
			ok = ok && !hasString(it.Labels, l)
		}
		if ok {
			out = append(out, it.clone())
		}
	}
	sort.Slice(out, func(i, j int) bool {
		pi, pj := labels.Priority(out[i].Labels), labels.Priority(out[j].Labels)
		if pi != pj {
			return pi < pj
		}
		return out[i].Number < out[j].Number
	})
	return out
}

// All returns copies of every issue (open and closed, not pull requests),
// sorted by number. Callers check Loaded.
func (m *Mirror) All() []Item {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Item
	for _, it := range m.items {
		if !it.IsPR {
			out = append(out, it.clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}
