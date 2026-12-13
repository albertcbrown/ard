package snapshot

import (
	"context"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/state"
)

func TestIssueStatus(t *testing.T) {
	for _, tc := range []struct {
		name string
		f    statusFacts
		want string
	}{
		{"running wins", statusFacts{Running: true, Labels: []string{"ard:hold"}}, StatusRunning},
		{"failed label", statusFacts{Labels: []string{"ard:executor:failed"}}, StatusFailed},
		{"failed job", statusFacts{Failed: true}, StatusFailed},
		{"needs-human label", statusFacts{Labels: []string{"ard:needs-human"}}, StatusNeedsYou},
		{"awaiting approval", statusFacts{NeedsYou: true}, StatusNeedsYou},
		{"held", statusFacts{Labels: []string{"ard:hold"}}, StatusHeld},
		{"waiting", statusFacts{Labels: []string{"ard:waiting"}}, StatusWaiting},
		{"pending", statusFacts{Labels: []string{"ard:pending"}}, StatusPending},
		{"none", statusFacts{Labels: []string{"ard:p1"}}, StatusNone},
		{"no labels", statusFacts{}, StatusNone},
	} {
		if got := issueStatus(tc.f); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestClosedStatus(t *testing.T) {
	c := func(reason string, lbl ...string) CachedIssue { return CachedIssue{StateReason: reason, Labels: lbl} }
	for _, tc := range []struct {
		is   CachedIssue
		jobs int
		want string
	}{
		{c("completed", "ard:done"), 0, StatusDone},
		{c("completed"), 2, StatusDone},
		{c("completed"), 0, StatusClosed},
		{c("not_planned", "ard:done"), 3, StatusClosed},
	} {
		if got := closedStatus(tc.is, tc.jobs); got != tc.want {
			t.Errorf("%+v jobs=%d: %q, want %q", tc.is, tc.jobs, got, tc.want)
		}
	}
}

func TestIssueList(t *testing.T) {
	at := time.Date(2026, 3, 10, 0, 30, 0, 0, time.UTC)
	ic := NewIssueCache()
	ic.Replace(at, []CachedIssue{
		{Number: 1, Title: "a", Body: "body", Labels: []string{"ard:pending"}, AllLabels: []string{"bug", "ard:pending"}, Assignees: []string{"alice"}, UpdatedAt: at},
		{Number: 2, Title: "b", Labels: []string{"ard:hold"}, AllLabels: []string{"ard:hold"}},
	})
	ic.ReplaceClosed([]CachedIssue{
		{Number: 3, Title: "c", StateReason: "completed", Labels: []string{"ard:done"}, ClosedAt: at.Add(-time.Hour)},
		{Number: 4, Title: "d", StateReason: "not_planned", ClosedAt: at.Add(-time.Hour)},
	})
	fs := &fakeState{
		stats: map[int]state.IssueJobStats{1: {Total: 2, FirstAt: at}, 3: {Total: 1, FirstAt: at}},
		issue: map[int]map[string]state.JobUsage{1: {"a": {CostUSD: f64(1.25)}, "b": {CostUSD: f64(0.25)}}, 4: {"x": {}}},
	}
	snap := New(Sources{State: fs, Issues: ic, Now: func() time.Time { return at }}).Take(context.Background())
	if len(snap.IssueList) != 4 {
		t.Fatalf("list = %+v", snap.IssueList)
	}
	by := map[int]ListedIssue{}
	for _, l := range snap.IssueList {
		by[l.Number] = l
	}
	if l := by[1]; l.Status != StatusPending || l.CostUSD == nil || *l.CostUSD != 1.5 || len(l.Assignees) != 1 || len(l.Labels) != 2 || l.Closed || l.Body != "body" {
		t.Errorf("#1 = %+v", l)
	}
	if l := by[2]; l.Status != StatusHeld || l.CostUSD != nil {
		t.Errorf("#2 = %+v", l)
	}
	if l := by[3]; l.Status != StatusDone || !l.Closed {
		t.Errorf("#3 = %+v", l)
	}
	if l := by[4]; l.Status != StatusClosed || l.CostUSD != nil {
		t.Errorf("#4 = %+v (no usage cost must stay nil)", l)
	}
}
