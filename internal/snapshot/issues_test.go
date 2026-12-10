package snapshot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/state"
)

func TestIssueCacheBounded(t *testing.T) {
	c := NewIssueCache()
	var in []CachedIssue
	for i := 1; i <= IssueCacheCap+50; i++ {
		in = append(in, CachedIssue{Number: i, Title: "t"})
	}
	c.Add(now, in...)
	got, asOf := c.View(now)
	if len(got) != IssueCacheCap {
		t.Fatalf("len = %d, want %d", len(got), IssueCacheCap)
	}
	if got[0].Number != 51 {
		t.Fatalf("lowest kept = %d, want 51", got[0].Number)
	}
	if !asOf.Equal(now) {
		t.Fatalf("asOf = %v", asOf)
	}
}

func TestIssueCacheTitleBoundedAndExpiry(t *testing.T) {
	c := NewIssueCache()
	c.Add(now, CachedIssue{Number: 1, Title: strings.Repeat("x", 5000)}, CachedIssue{Number: 0})
	got, _ := c.View(now)
	if len(got) != 1 || len([]rune(got[0].Title)) != maxTitleRunes {
		t.Fatalf("got %+v", got)
	}
	if got, _ := c.View(now.Add(2 * time.Hour)); len(got) != 0 {
		t.Fatalf("stale entry kept: %+v", got)
	}
	c.Add(now, CachedIssue{Number: 2})
	c.Remove(2)
	if got, _ := c.View(now); len(got) != 0 {
		t.Fatalf("removed entry kept: %+v", got)
	}
}

func TestIssueCacheKeepsAndBoundsBody(t *testing.T) {
	c := NewIssueCache()
	c.Add(now, CachedIssue{Number: 1, Body: "hello"}, CachedIssue{Number: 2, Body: strings.Repeat("y", 40000)})
	got, _ := c.View(now)
	if got[0].Body != "hello" || len([]rune(got[1].Body)) != maxBodyRunes {
		t.Fatalf("bodies: %d %d", len(got[0].Body), len(got[1].Body))
	}
}

type outControl struct {
	fakeControl
	o map[string]controller.TickOutcome
}

func (f outControl) Outcomes() map[string]controller.TickOutcome { return f.o }

func TestTakeOpenIssuesBlockingAndNeedsYou(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now,
		CachedIssue{Number: 1, Title: "held one", Labels: []string{"ard:hold"}},
		CachedIssue{Number: 2, Title: "stuck", Labels: []string{"ard:needs-human"}},
		CachedIssue{Number: 3, Title: "fine", Body: "details"})
	st := &fakeState{}
	ring := NewRing(10)
	for i := 0; i < 2; i++ { // the warning is logged once per role; shown once
		ring.Append(Event{Time: now, Msg: HostUntrustedMsg})
	}
	oc := outControl{o: map[string]controller.TickOutcome{
		"merger": {At: now, Items: []controller.SkipItem{{Number: 9, Reason: "needs_approval"}, {Number: 10, Reason: "reviews_stale"}}},
	}}
	snap := taker(Sources{Issues: cache, State: st, Control: oc, Ring: ring, Approvals: fakeQueue{{Issue: 5, Title: "plan", Role: "engineer"}}}).Take(context.Background())

	if len(snap.Open) != 3 || snap.Open[0].Block == nil || snap.Open[0].Block.Code != BlockHeld || snap.Open[2].Block != nil {
		t.Fatalf("Open = %+v", snap.Open)
	}
	if snap.Open[2].Body != "details" {
		t.Fatalf("Body not copied: %+v", snap.Open[2])
	}
	if !snap.OpenAsOf.Equal(now) {
		t.Fatalf("OpenAsOf = %v", snap.OpenAsOf)
	}
	if len(snap.PRHolds) != 2 || snap.PRHolds[1].Block.Code != BlockReviewsStale {
		t.Fatalf("PRHolds = %+v", snap.PRHolds)
	}
	count := map[string]int{}
	for _, n := range snap.NeedsYou {
		count[n.Code]++
	}
	want := map[string]int{"needs-human": 1, "approval": 1, "needs-approval": 1, "host-untrusted": 1}
	for k, v := range want {
		if count[k] != v {
			t.Errorf("NeedsYou %s = %d, want %d (%+v)", k, count[k], v, snap.NeedsYou)
		}
	}
	// The warning stands after it rolls out of the ring.
	tk := taker(Sources{Ring: ring})
	tk.Take(context.Background())
	ring2 := NewRing(10)
	tk.s.Ring = ring2
	n := 0
	for _, it := range tk.Take(context.Background()).NeedsYou {
		if it.Code == "host-untrusted" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("sticky warning shown %d times", n)
	}
}

type recentState struct {
	fakeState
	jobs []state.Job
}

func (f *recentState) RecentJobs(context.Context, int) ([]state.Job, error) { return f.jobs, nil }

func TestTakeTimelineAndFailedNeedsYou(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now, CachedIssue{Number: 7, Title: "x", Labels: []string{"ard:tests:failed"}})
	st := &recentState{jobs: []state.Job{{ID: "j1", Issue: 7, Stage: "worker", Role: "engineer", Status: state.StatusFailed,
		FailReason: "tests failed", CreatedAt: now.Add(-time.Hour), EndedAt: now.Add(-time.Minute)}}}
	snap := taker(Sources{Issues: cache, State: st}).Take(context.Background())
	if len(snap.Open) != 1 || len(snap.Open[0].Timeline) != 1 || snap.Open[0].Closeout.Reason != "tests failed" {
		t.Fatalf("Open = %+v", snap.Open)
	}
	if snap.Open[0].Block == nil || snap.Open[0].Block.Code != BlockTestsFailed {
		t.Fatalf("Block = %+v", snap.Open[0].Block)
	}
	found := false
	for _, n := range snap.NeedsYou {
		found = found || n.Code == "failed" && n.Issue == 7
	}
	if !found {
		t.Fatalf("no failed item: %+v", snap.NeedsYou)
	}
}

func TestTakeIdleFromOutcomes(t *testing.T) {
	oc := outControl{o: map[string]controller.TickOutcome{"workers": {At: now, Skips: map[string]int{controller.SkipBusy: 2}}}}
	if snap := taker(Sources{Control: oc}).Take(context.Background()); snap.Idle.Code != IdleIssueBusy {
		t.Fatalf("Idle = %+v", snap.Idle)
	}
}
