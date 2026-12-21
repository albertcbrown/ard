package state

import (
	"testing"
	"time"
)

func TestIssueCostAndPRJobsBetween(t *testing.T) {
	s, c := newStoreClock(t, t.TempDir())
	ctx := tctx(t)
	tri, _ := s.CreateJob(ctx, NewJob{Stage: "triage", Role: "lead", Issue: 7})
	c.add(time.Minute)
	w, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7, PR: 11})
	sc, _ := s.CreateJob(ctx, NewJob{Stage: "scanner", Role: "s", PR: 5})
	c.add(time.Hour)
	for _, id := range []string{tri.ID, w.ID, sc.ID} {
		if err := s.Complete(ctx, id, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range []struct {
		id, step string
		u        StepUsage
	}{
		{tri.ID, "a", StepUsage{CostUSD: fp(0.5)}},
		{w.ID, "b", StepUsage{CostUSD: fp(1.25)}},
		{w.ID, "c", StepUsage{}},
		{sc.ID, "d", StepUsage{CostUSD: fp(100)}},
	} {
		if _, err := s.RecordStepUsage(ctx, r.id, r.step, r.u); err != nil {
			t.Fatal(err)
		}
	}
	usd, unpriced, err := s.IssueCost(ctx, 7)
	if err != nil || usd != 1.75 || unpriced != 1 {
		t.Errorf("IssueCost = %v, %d, %v", usd, unpriced, err)
	}
	if usd, n, err := s.IssueCost(ctx, 99); err != nil || usd != 0 || n != 0 {
		t.Errorf("empty IssueCost = %v, %d, %v", usd, n, err)
	}
	got, err := s.PRJobsBetween(ctx, t0, t0.Add(24*time.Hour))
	if err != nil || len(got) != 1 {
		t.Fatalf("PRJobsBetween = %+v, %v", got, err)
	}
	if got[0].Issue != 7 || got[0].PR != 11 || !got[0].FirstTriageAt.Equal(t0) || !got[0].Opened.Equal(t0.Add(time.Minute+time.Hour)) {
		t.Errorf("row = %+v", got[0])
	}
	if got, _ := s.PRJobsBetween(ctx, t0.Add(24*time.Hour), t0.Add(48*time.Hour)); len(got) != 0 {
		t.Errorf("outside window = %+v", got)
	}
}
