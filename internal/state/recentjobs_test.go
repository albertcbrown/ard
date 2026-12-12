package state

import (
	"context"
	"testing"
	"time"
)

func TestRecentJobs(t *testing.T) {
	s, c := newStoreClock(t, t.TempDir())
	ctx := tctx(t)

	got, err := s.RecentJobs(ctx, 10)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty store: got %d jobs, err %v", len(got), err)
	}

	mk := func(n NewJob) Job {
		t.Helper()
		j, err := s.CreateJob(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		c.add(time.Second)
		return j
	}
	a := mk(NewJob{Stage: "triage", Role: "lead", Issue: 1})
	b := mk(NewJob{Stage: "worker", Role: "engineer", Issue: 2})
	mk(NewJob{Stage: "scanner", Role: "lint", Issue: 0})
	d := mk(NewJob{Stage: "worker", Role: "engineer", Issue: 1})

	ids := func(js []Job) []string {
		var out []string
		for _, j := range js {
			out = append(out, j.ID)
		}
		return out
	}
	check := func(limit int, want ...Job) {
		t.Helper()
		got, err := s.RecentJobs(ctx, limit)
		if err != nil {
			t.Fatal(err)
		}
		var w []string
		for _, j := range want {
			w = append(w, j.ID)
		}
		g := ids(got)
		if len(g) != len(w) {
			t.Fatalf("limit %d: got %v, want %v", limit, g, w)
		}
		for i := range g {
			if g[i] != w[i] {
				t.Fatalf("limit %d: got %v, want %v", limit, g, w)
			}
		}
	}
	check(10, d, b, a)
	check(2, d, b)

	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.RecentJobs(cctx, 10); err == nil {
		t.Fatal("cancelled context: want error")
	}
}
