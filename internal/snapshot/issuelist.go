package snapshot

import (
	"context"
	"fmt"
	"time"

	"github.com/albertcbrown/ard/internal/labels"
)

// Status words of the issue list (view 6).
const (
	StatusRunning  = "running"
	StatusPending  = "pending"
	StatusWaiting  = "waiting"
	StatusNeedsYou = "needs-you"
	StatusFailed   = "failed"
	StatusHeld     = "held"
	StatusDone     = "done"
	StatusClosed   = "closed"
	StatusNone     = "-"
)

// ListedIssue is one row of the issue list: an open issue or one closed in
// the cache window. Title, Body, Labels and Assignees are raw and untrusted;
// the UI cleans them.
type ListedIssue struct {
	Number    int
	Title     string
	Body      string
	Labels    []string // every label
	Assignees []string
	Status    string // one of the Status words
	CostUSD   *float64
	Closed    bool
	UpdatedAt time.Time
}

// ClosedIssue is a recently closed issue from the closed cache, with what the
// detail page shows. Title, Body, Labels, Author and StateReason are raw and
// untrusted; the UI cleans them. PR is 0 when no job of the issue had one.
type ClosedIssue struct {
	Number      int
	Title, Body string
	Labels      []string
	Author      string
	StateReason string
	ClosedAt    time.Time
	PR          int
	Blockers    []Blocker
}

// ClosedIssue returns the cached closed issue n.
func (s Snapshot) ClosedIssue(n int) (ClosedIssue, bool) {
	for _, c := range s.ClosedIssues {
		if c.Number == n {
			return c, true
		}
	}
	return ClosedIssue{}, false
}

// OutsideWindow reports whether issue n is in neither the open set nor the
// closed cache, so its facts are beyond the cache window.
func (s Snapshot) OutsideWindow(n int) bool {
	if _, ok := s.ClosedIssue(n); ok {
		return false
	}
	for _, o := range s.Open {
		if o.Number == n {
			return false
		}
	}
	return true
}

// statusFacts are the inputs of issueStatus for one open issue.
type statusFacts struct {
	Labels   []string // ard: labels
	Running  bool     // a job of the issue is running now
	Failed   bool     // the latest job failed and nothing retried it
	NeedsYou bool     // the issue is in the needs-you list (awaiting approval, needs-human)
}

// issueStatus maps an open issue to its status word. The order is the order
// of attention: a running job wins, then failure, then what only a person can
// clear, then holds and waits, then the intake queue.
func issueStatus(f statusFacts) string {
	switch {
	case f.Running:
		return StatusRunning
	case f.Failed || has(f.Labels, labels.ExecutorFailed):
		return StatusFailed
	case f.NeedsYou || has(f.Labels, labels.NeedsHuman) || has(f.Labels, labels.NeedsApproval):
		return StatusNeedsYou
	case has(f.Labels, labels.Hold):
		return StatusHeld
	case has(f.Labels, labels.Waiting):
		return StatusWaiting
	case has(f.Labels, labels.Pending):
		return StatusPending
	}
	return StatusNone
}

// closedStatus is "done" for an issue ard worked on that closed as completed,
// else "closed".
func closedStatus(c CachedIssue, jobs int) string {
	if c.StateReason == "completed" && (len(c.Labels) > 0 || jobs > 0) {
		return StatusDone
	}
	return StatusClosed
}

// fillIssueList builds snap.IssueList from the cache. It runs after
// deriveOpen, whose NeedsYou list and Open blocks it reads. Cost comes from
// the job records; without a state source it stays nil.
func (t *Taker) fillIssueList(ctx context.Context, snap *Snapshot, now time.Time, fail func(string, error)) {
	if t.s.Issues == nil {
		return
	}
	open, _ := t.s.Issues.View(now)
	running := map[int]bool{}
	for _, r := range snap.Running {
		if r.Issue > 0 {
			running[r.Issue] = true
		}
	}
	needs, failed := map[int]bool{}, map[int]bool{}
	for _, n := range snap.NeedsYou {
		switch n.Code {
		case "failed":
			failed[n.Issue] = true
		case "approval", "needs-human":
			needs[n.Issue] = true
		}
	}
	cost := func(n int, live bool) (*float64, int, int) {
		if t.s.State == nil {
			return nil, 0, 0
		}
		st, err := t.s.State.IssueJobStats(ctx, n)
		if err != nil {
			fail(fmt.Sprintf("job stats #%d", n), err)
			return nil, 0, 0
		}
		key := fmt.Sprintf("closed:%d@%d", st.Total, st.FirstAt.UnixNano())
		return t.issueCost(ctx, n, key, !live, fail), st.Total, st.PR
	}
	list := make([]ListedIssue, 0, len(open))
	for _, c := range open {
		cu, _, _ := cost(c.Number, running[c.Number])
		list = append(list, ListedIssue{Number: c.Number, Title: c.Title, Body: c.Body, Labels: c.AllLabels, Assignees: c.Assignees,
			Status:  issueStatus(statusFacts{Labels: c.Labels, Running: running[c.Number], Failed: failed[c.Number], NeedsYou: needs[c.Number]}),
			CostUSD: cu, UpdatedAt: c.UpdatedAt})
	}
	var closedIssues []ClosedIssue
	for _, c := range t.s.Issues.Closed() {
		cu, jobs, pr := cost(c.Number, false)
		if pr == 0 {
			pr = c.PR
		}
		closedIssues = append(closedIssues, ClosedIssue{Number: c.Number, Title: c.Title, Body: c.Body, Labels: c.AllLabels,
			Author: c.Author, StateReason: c.StateReason, ClosedAt: c.ClosedAt, PR: pr, Blockers: c.Blockers})
		up := c.UpdatedAt
		if up.IsZero() {
			up = c.ClosedAt
		}
		list = append(list, ListedIssue{Number: c.Number, Title: c.Title, Body: c.Body, Labels: c.AllLabels, Assignees: c.Assignees,
			Status: closedStatus(c, jobs), CostUSD: cu, Closed: true, UpdatedAt: up})
	}
	snap.IssueList = list
	snap.ClosedIssues = closedIssues
	snap.ClosedWindow, snap.ClosedCap = ClosedWindow, IssueCacheCap
}
