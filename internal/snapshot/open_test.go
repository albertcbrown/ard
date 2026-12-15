package snapshot

import (
	"context"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/state"
)

func TestSortNeedsDedupesAndOrders(t *testing.T) {
	in := []NeedsItem{{Code: "failed", Issue: 9}, {Code: "approval", Issue: 3}, {Code: "failed", Issue: 2}, {Code: "failed", Issue: 9}, {Code: "needs-approval"}}
	got := sortNeeds(in)
	want := []NeedsItem{{Code: "approval", Issue: 3}, {Code: "failed", Issue: 2}, {Code: "failed", Issue: 9}, {Code: "needs-approval"}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestOpenIssueAuthorAndPR(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now, CachedIssue{Number: 1, Title: "a", Author: "alice"}, CachedIssue{Number: 2, Title: "b"})
	st := &recentState{jobs: []state.Job{
		{ID: "j1", Issue: 1, Stage: "worker", Role: "engineer", PR: 10, CreatedAt: now.Add(-3 * time.Hour)},
		{ID: "j2", Issue: 1, Stage: "review", Role: "x", PR: 0, CreatedAt: now.Add(-1 * time.Hour)},
		{ID: "j3", Issue: 1, Stage: "worker", Role: "engineer", PR: 12, CreatedAt: now.Add(-2 * time.Hour)},
	}}
	snap := taker(Sources{Mirror: cache, State: st}).Take(context.Background())
	if len(snap.Open) != 2 {
		t.Fatalf("Open = %+v", snap.Open)
	}
	if o := snap.Open[0]; o.Author != "alice" || o.PR != 12 {
		t.Errorf("#1 author %q PR %d, want alice and 12 (newest job with a PR)", o.Author, o.PR)
	}
	if o := snap.Open[1]; o.Author != "" || o.PR != 0 {
		t.Errorf("#2 author %q PR %d, want none and no PR", o.Author, o.PR)
	}
	if got := latestPR(nil, 0); got != 0 {
		t.Errorf("latestPR(nil) = %d", got)
	}
}

func TestClosedIssuesAndOutsideWindow(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now, CachedIssue{Number: 1, Title: "open"})
	closedAt := now.Add(-time.Hour)
	cache.ReplaceClosed([]CachedIssue{{Number: 5, Title: "done", Body: "b", AllLabels: []string{"bug"}, Author: "bob",
		StateReason: "completed", ClosedAt: closedAt}})
	st := &fakeState{stats: map[int]state.IssueJobStats{5: {Total: 2, PR: 31}}}
	snap := taker(Sources{Mirror: cache, State: st}).Take(context.Background())
	c, ok := snap.ClosedIssue(5)
	if !ok || c.Title != "done" || c.Body != "b" || len(c.Labels) != 1 || c.Author != "bob" ||
		c.StateReason != "completed" || !c.ClosedAt.Equal(closedAt) || c.PR != 31 {
		t.Fatalf("ClosedIssue(5) = %+v, %v", c, ok)
	}
	if snap.ClosedWindow != ClosedWindow {
		t.Errorf("window %v", snap.ClosedWindow)
	}
	if snap.OutsideWindow(5) || snap.OutsideWindow(1) {
		t.Error("cached closed and open issues are inside the window")
	}
	if !snap.OutsideWindow(99) {
		t.Error("an unknown issue is outside the window")
	}
}

func TestOpenIssueQueuePosition(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now, CachedIssue{Number: 1, Title: "a"}, CachedIssue{Number: 2, Title: "b"})
	st := &recentState{jobs: []state.Job{
		{ID: "j1", Issue: 1, Stage: "worker", Role: "engineer", PR: 10, CreatedAt: now.Add(-3 * time.Hour)},
	}}
	oc := outControl{o: map[string]controller.TickOutcome{
		"merger": {At: now, Queue: []controller.QueueItem{{Number: 10, Position: 2}}},
	}}
	snap := taker(Sources{Mirror: cache, State: st, Control: oc}).Take(context.Background())
	if snap.Open[0].QueuePos != 2 || snap.Open[1].QueuePos != 0 {
		t.Errorf("QueuePos = %d and %d, want 2 and 0", snap.Open[0].QueuePos, snap.Open[1].QueuePos)
	}
}
