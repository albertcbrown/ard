package servecmd

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
)

var dt0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

type wakes struct{ got []string }

func (w *wakes) wake(reason string, names ...string) {
	for _, n := range names {
		w.got = append(w.got, reason+":"+n)
	}
}

func dispMirror(items ...github.Issue) (*mirror.Mirror, *wakes) {
	m := mirror.New(func() time.Time { return dt0 })
	m.Apply(items, dt0)
	m.MarkLoaded()
	w := &wakes{}
	m.Subscribe((&dispatcher{m: m, wake: w.wake}).Handle)
	return m, w
}

func open(n int, ls ...string) github.Issue {
	return github.Issue{Number: n, State: github.StateOpen, Labels: ls, UpdatedAt: dt0}
}

func poll(m *mirror.Mirror, is github.Issue) {
	is.UpdatedAt = dt0.Add(time.Minute)
	m.Apply([]github.Issue{is}, dt0)
}

func TestDispatchApprovedWakesTriage(t *testing.T) {
	m, w := dispMirror(open(1, "ard:pending"), open(2, "ard:worker:engineer:running"), open(3))
	poll(m, open(1, "ard:pending", "ard:approved"))
	poll(m, open(2, "ard:worker:engineer:running", "ard:approved"))
	pr := open(3, "ard:approved")
	pr.IsPR = true
	poll(m, pr)
	if want := []string{"approval:triage"}; !reflect.DeepEqual(w.got, want) {
		t.Fatalf("wakes = %v, want %v", w.got, want)
	}
}

func TestDispatchUnblockedWakesOwner(t *testing.T) {
	m, w := dispMirror(open(1, "ard:pending", "ard:needs-human"), open(2, "ard:worker:engineer:running", "ard:executor:failed"))
	poll(m, open(1, "ard:pending"))
	m.RemoveLabel(2, "ard:executor:failed")
	if want := []string{"unblocked:triage", "unblocked:workers"}; !reflect.DeepEqual(w.got, want) {
		t.Fatalf("wakes = %v, want %v", w.got, want)
	}
}

func TestDispatchReviewDoneWakesMerger(t *testing.T) {
	pr := open(5, "ard:review:sec:running")
	pr.IsPR = true
	m, w := dispMirror(pr)
	m.RemoveLabel(5, "ard:review:sec:running")
	m.AddLabels(5, "ard:review:sec:done")
	if want := []string{"review-done:merger"}; !reflect.DeepEqual(w.got, want) {
		t.Fatalf("wakes = %v, want %v", w.got, want)
	}
}

func TestDispatchBlockerClosedWakesApprovals(t *testing.T) {
	m, w := dispMirror(open(1, "ard:waiting"), open(2), open(3))
	m.SetBlockers(1, []mirror.Edge{{Number: 2}})
	w.got = nil
	m.SetState(3, "closed", "completed", time.Time{}) // nothing waits on 3
	if len(w.got) != 0 {
		t.Fatalf("unrelated close woke %v", w.got)
	}
	m.SetState(2, "closed", "completed", time.Time{})
	if want := []string{"unblocked-deps:approvals"}; !reflect.DeepEqual(w.got, want) {
		t.Fatalf("wakes = %v, want %v", w.got, want)
	}
}

// TestApprovalsReleaseFromMirror: a blocker closing in the mirror releases the
// waiting issue with no BlockedBy call.
func TestApprovalsReleaseFromMirror(t *testing.T) {
	m, _ := dispMirror(open(1, "ard:waiting"), open(2))
	m.SetBlockers(1, []mirror.Edge{{Number: 2, State: "open"}})
	wait := waitingFromMirror(m)
	if got := wait(); len(got) != 1 || got[0].Blockers[0].Closed {
		t.Fatalf("waiting = %+v, want one open blocker", got)
	}
	m.SetState(2, "closed", "completed", time.Time{}) // the edge's stored state stays "open"
	got := wait()
	if len(got) != 1 || !got[0].Blockers[0].Closed || got[0].Blockers[0].Reason != github.ReasonCompleted {
		t.Fatalf("waiting = %+v, want the blocker closed as completed", got)
	}
	var calls []string
	fx := &releaseRec{calls: &calls}
	if err := releaseWaiting(context.Background(), fx, 1); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 5 {
		t.Fatalf("release effects = %v", calls)
	}
	if len(waitingFromMirror(mirror.New(nil))()) != 0 {
		t.Fatal("an unloaded mirror lists nothing")
	}
}

type releaseRec struct{ calls *[]string }

func (r *releaseRec) AddLabels(_ context.Context, _ int, l ...string) error {
	*r.calls = append(*r.calls, "add "+l[0])
	return nil
}
func (r *releaseRec) RemoveLabel(_ context.Context, _ int, l string) error {
	*r.calls = append(*r.calls, "rm "+l)
	return nil
}
func (r *releaseRec) CreateComment(context.Context, int, string) (github.Comment, error) {
	*r.calls = append(*r.calls, "comment")
	return github.Comment{}, nil
}

// TestWaitingWithoutEdgesIsUnknown: a waiting issue whose blocked-by edges
// were never read (or the read failed) is not listed, so it is not released.
func TestWaitingWithoutEdgesIsUnknown(t *testing.T) {
	m, _ := dispMirror(open(1, "ard:waiting"))
	if got := waitingFromMirror(m)(); len(got) != 0 {
		t.Fatalf("waiting = %+v, want none for an issue with no edges", got)
	}
}

func TestChecksGreenWakesMerger(t *testing.T) {
	m, w := dispMirror()
	m.ApplyPRs([]github.PullRequest{
		{Number: 1, HeadSHA: "a", HeadRef: "worker/e-1-x", BaseRef: "main"},
		{Number: 2, HeadSHA: "b", HeadRef: "worker/e-2-x", BaseRef: "main", Draft: true},
		{Number: 3, HeadSHA: "c", HeadRef: "worker/e-3-x", BaseRef: "main"},
	})
	w.got = nil
	m.SetPRDetail(1, nil, mirror.ChecksSummary{Head: "a", State: "pending"})
	m.SetPRDetail(2, nil, mirror.ChecksSummary{Head: "b", State: "pending"})
	m.SetPRDetail(3, nil, mirror.ChecksSummary{Head: "c", State: "pending"})
	w.got = nil
	m.SetPRDetail(1, nil, mirror.ChecksSummary{Head: "a", State: "green"})
	m.SetPRDetail(2, nil, mirror.ChecksSummary{Head: "b", State: "green"})
	m.SetPRDetail(3, nil, mirror.ChecksSummary{Head: "c", State: "red"})
	if want := []string{"checks-green:merger"}; !reflect.DeepEqual(w.got, want) {
		t.Fatalf("wakes = %v, want %v", w.got, want)
	}
}
