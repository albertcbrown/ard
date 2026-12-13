package state

import (
	"context"
	"testing"
	"time"
)

func TestIssueJobsMany(t *testing.T) {
	s, c := newStoreClock(t, t.TempDir())
	ctx := tctx(t)
	var want []string
	for i := 0; i < 520; i++ {
		j, err := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, j.ID)
		if err := s.Complete(ctx, j.ID, nil); err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 { // some share a created_at second: id breaks the tie
			c.add(time.Second)
		}
		if i < 80 {
			o, err := s.CreateJob(ctx, NewJob{Stage: "triage", Role: "lead", Issue: 8})
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Complete(ctx, o.ID, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	got, err := s.IssueJobs(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 520 {
		t.Fatalf("got %d jobs, want 520 (no cap)", len(got))
	}
	for i, j := range got {
		if j.Issue != 7 || j.ID != want[i] {
			t.Fatalf("job %d = %s issue %d, want %s issue 7 (oldest first)", i, j.ID, j.Issue, want[i])
		}
	}
}

func TestIssueJobsRetriesAndRunning(t *testing.T) {
	s, c := newStoreClock(t, t.TempDir())
	ctx := tctx(t)
	a, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 3})
	if err := s.FailRetry(ctx, a.ID, "boom", time.Time{}); err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 3}) // same second as a
	if err != nil {
		t.Fatal(err)
	}
	c.add(time.Second)
	got, err := s.IssueJobs(ctx, 3)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %d jobs, err %v", len(got), err)
	}
	if got[0].ID != a.ID || got[1].ID != b.ID || got[1].RetryOf != a.ID {
		t.Fatalf("order/retry wrong: %+v", got)
	}
	if got[1].Status != StatusRunning || !got[1].EndedAt.IsZero() {
		t.Errorf("running job = %+v", got[1])
	}
}

func TestIssueJobsNoneAndCancelled(t *testing.T) {
	s, _ := newStoreClock(t, t.TempDir())
	ctx := tctx(t)
	for _, n := range []int{0, -1, 999} {
		got, err := s.IssueJobs(ctx, n)
		if err != nil || len(got) != 0 {
			t.Errorf("issue %d: got %d jobs, err %v", n, len(got), err)
		}
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.IssueJobs(cctx, 5); err == nil {
		t.Error("cancelled context: want an error")
	}
}
