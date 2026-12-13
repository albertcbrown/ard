package state

import (
	"testing"
	"time"
)

func TestIssueJobStats(t *testing.T) {
	s, c := newStoreClock(t, t.TempDir())
	ctx := tctx(t)
	if got, err := s.IssueJobStats(ctx, 9); err != nil || got.Total != 0 || !got.FirstAt.IsZero() || got.PR != 0 {
		t.Fatalf("empty = %+v, %v", got, err)
	}
	mk := func(n NewJob) {
		t.Helper()
		if _, err := s.CreateJob(ctx, n); err != nil {
			t.Fatal(err)
		}
		c.add(time.Minute)
	}
	mk(NewJob{Stage: "triage", Role: "lead", Issue: 7})
	mk(NewJob{Stage: "worker", Role: "engineer", Issue: 7, PR: 11})
	mk(NewJob{Stage: "review", Role: "eng-review", Issue: 7, PR: 12})
	mk(NewJob{Stage: "review", Role: "other", Issue: 7})
	mk(NewJob{Stage: "scanner", Role: "s"})
	mk(NewJob{Stage: "worker", Role: "engineer", Issue: 8})
	got, err := s.IssueJobStats(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 4 || got.ByStage["triage"] != 1 || got.ByStage["review"] != 2 || got.PR != 12 || !got.FirstAt.Equal(t0) {
		t.Errorf("stats = %+v", got)
	}
}
