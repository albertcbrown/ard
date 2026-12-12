package snapshot

import (
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/prgate"
	"github.com/albertcbrown/ard/internal/state"
)

func TestBlockingEveryReason(t *testing.T) {
	for _, c := range []struct {
		name  string
		facts IssueFacts
		code  string
	}{
		{"needs-human", IssueFacts{Labels: []string{labels.NeedsHuman}}, BlockNeedsHuman},
		{"not-approved", IssueFacts{Labels: []string{"ard:worker:engineer"}, RequireApproval: true}, BlockNotApproved},
		{"awaiting-approval", IssueFacts{Queued: true}, BlockAwaiting},
		{"tests-failed", IssueFacts{Labels: []string{labels.TestsFailed}}, BlockTestsFailed},
		{"executor-failed", IssueFacts{Labels: []string{labels.ExecutorFailed}}, BlockExecutorFailed},
		{"held", IssueFacts{Labels: []string{labels.Hold}}, BlockHeld},
		{"needs-approval", IssueFacts{Labels: []string{labels.NeedsApproval}}, BlockNeedsApproval},
		{"checks-pending", IssueFacts{MergeReason: "checks_pending"}, BlockChecksPending},
		{"reviews-stale", IssueFacts{MergeReason: prgate.ReasonStale}, BlockReviewsStale},
		{"reviews-pending", IssueFacts{MergeReason: prgate.ReasonPending}, BlockReviewsPending},
		{"diff-guard", IssueFacts{Labels: []string{labels.NeedsHuman}, FailReason: "diff guard: too big"}, BlockDiffGuard},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, ok := Blocking(c.facts)
			if !ok || b.Code != c.code {
				t.Fatalf("Blocking = %+v, %v; want %s", b, ok, c.code)
			}
			if b.Clear == "" || b.Text == "" {
				t.Fatalf("no text or clearing action: %+v", b)
			}
		})
	}
}

func TestBlockingNone(t *testing.T) {
	if b, ok := Blocking(IssueFacts{Labels: []string{"ard:worker:engineer", labels.Approved}, RequireApproval: true}); ok {
		t.Fatalf("blocked: %+v", b)
	}
	if _, ok := Blocking(IssueFacts{Labels: []string{"ard:worker:engineer"}}); ok {
		t.Fatal("approval not required, yet blocked")
	}
}

func TestGlossaryCoversEveryCode(t *testing.T) {
	if len(Glossary) != 12 {
		t.Fatalf("glossary has %d entries", len(Glossary))
	}
	for _, g := range Glossary {
		if g.Text == "" || g.Clear == "" {
			t.Errorf("incomplete entry %+v", g)
		}
	}
}

func TestTimeline(t *testing.T) {
	t0 := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	jobs := []state.Job{
		{ID: "b", Stage: "worker", Role: "engineer", Status: state.StatusDone, Attempt: 2, RetryOf: "a", CostUSD: f64(0.5), CreatedAt: t0.Add(time.Hour), EndedAt: t0.Add(time.Hour + 90*time.Second), CloseoutPhase: "done"},
		{ID: "a", Stage: "worker", Role: "engineer", Status: state.StatusFailed, Attempt: 1, FailReason: "tests failed", CreatedAt: t0},
	}
	tl, co := Timeline(jobs)
	if len(tl) != 2 || tl[0].JobID != "a" || tl[1].JobID != "b" {
		t.Fatalf("order: %+v", tl)
	}
	if tl[0].Cause != "tests failed" || tl[1].RetryOf != "a" || *tl[1].CostUSD != 0.5 || tl[1].Attempt != 2 {
		t.Fatalf("fields: %+v", tl)
	}
	if tl[1].Duration != 90*time.Second || !tl[1].StartedAt.Equal(t0.Add(time.Hour)) || tl[0].Duration != 0 {
		t.Fatalf("start/duration: %+v", tl)
	}
	if co.JobID != "b" || co.Phase != "done" {
		t.Fatalf("closeout: %+v", co)
	}
	if tl, co := Timeline(nil); tl != nil || co.JobID != "" {
		t.Fatal("empty timeline not empty")
	}
}

func TestBlockingWaiting(t *testing.T) {
	b, ok := Blocking(IssueFacts{Labels: []string{"ard:waiting"}})
	if !ok || b.Code != BlockWaiting {
		t.Fatalf("waiting: %+v %v", b, ok)
	}
	b, _ = Blocking(IssueFacts{Labels: []string{"ard:waiting", "ard:needs-human"}})
	if b.Code != BlockNeedsHuman {
		t.Fatalf("needs-human wins: %+v", b)
	}
	if got := waitingText([]Blocker{{Name: "#745", State: "open"}, {Name: "#741", State: "closed"}, {Name: "o/r#3"}}); got != "waiting #745,o/r#3" {
		t.Fatalf("text: %q", got)
	}
}

func TestIssueCacheBlockers(t *testing.T) {
	c := NewIssueCache()
	now := time.Now()
	c.SetBlockers(7, []Blocker{{Name: "#1", State: "open"}})
	c.Add(now, CachedIssue{Number: 7, Labels: []string{"ard:waiting"}})
	v, _ := c.View(now)
	if len(v) != 1 || len(v[0].Blockers) != 1 {
		t.Fatalf("blockers after add: %+v", v)
	}
	c.SetBlockers(7, nil)
	v, _ = c.View(now)
	if len(v[0].Blockers) != 0 {
		t.Fatalf("not cleared: %+v", v)
	}
}
