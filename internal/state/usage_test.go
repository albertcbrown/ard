package state

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func fp(v float64) *float64 { return &v }

func TestRecordStepUsage(t *testing.T) {
	ctx := tctx(t)
	s := newStore(t)
	j, err := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	if err != nil {
		t.Fatal(err)
	}
	empty, err := s.JobUsage(ctx, j.ID)
	if err != nil || empty.Steps != 0 || empty.Tokens != nil || empty.CostUSD != nil {
		t.Fatalf("empty usage = %+v, %v", empty, err)
	}
	steps := []struct {
		step string
		u    StepUsage
	}{
		{j.ID, StepUsage{Models: []string{"claude-opus-5-5", "bad model!"}, Tokens: &Tokens{1, 2, 3, 4}, CostUSD: fp(0.5)}},
		{j.ID + "f1", StepUsage{Models: []string{"claude-haiku-4-5", "claude-opus-5-5"}, Tokens: &Tokens{10, 20, 30, 40}, CostUSD: fp(0.25)}},
		{j.ID + "f2", StepUsage{}},
	}
	for _, st := range steps {
		if rec, err := s.RecordStepUsage(ctx, j.ID, st.step, st.u); err != nil || !rec {
			t.Fatalf("record %s = %v, %v", st.step, rec, err)
		}
	}
	// Idempotent: a repeat does not change the sums.
	if rec, err := s.RecordStepUsage(ctx, j.ID, j.ID, StepUsage{Tokens: &Tokens{99, 99, 99, 99}, CostUSD: fp(9)}); err != nil || rec {
		t.Fatalf("repeat = %v, %v", rec, err)
	}
	u, err := s.JobUsage(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if u.Steps != 3 || *u.Tokens != (Tokens{11, 22, 33, 44}) || *u.CostUSD != 0.75 {
		t.Errorf("usage = %+v tokens=%+v", u, u.Tokens)
	}
	if len(u.Models) != 2 || u.Models[0] != "claude-haiku-4-5" || u.Models[1] != "claude-opus-5-5" {
		t.Errorf("models = %v", u.Models)
	}
	got, _ := s.Job(ctx, j.ID)
	if got.CostUSD == nil || *got.CostUSD != 0.75 {
		t.Errorf("jobs.cost_usd = %v", got.CostUSD)
	}
	for _, bad := range []struct {
		step string
		u    StepUsage
	}{{"", StepUsage{}}, {"a b", StepUsage{}}, {"x", StepUsage{Tokens: &Tokens{Input: -1}}}, {"x", StepUsage{CostUSD: fp(-1)}}} {
		if _, err := s.RecordStepUsage(ctx, j.ID, bad.step, bad.u); err == nil {
			t.Errorf("%+v accepted", bad)
		}
	}
}

func TestUsageKeptByEveryClose(t *testing.T) {
	for _, tc := range []struct {
		name  string
		close func(s *Store, id string) error
	}{
		{"fail", func(s *Store, id string) error { return s.Fail(tctx(t), id, "boom", time.Time{}) }},
		{"retry", func(s *Store, id string) error { return s.FailRetry(tctx(t), id, "boom", time.Time{}) }},
		{"limited", func(s *Store, id string) error { return s.FailLimited(tctx(t), id, "boom", time.Time{}) }},
		{"complete-nil", func(s *Store, id string) error { return s.Complete(tctx(t), id, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tctx(t)
			s := newStore(t)
			j, err := s.CreateJob(ctx, NewJob{Stage: "triage", Role: "lead", Issue: 3})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.RecordStepUsage(ctx, j.ID, j.ID, StepUsage{CostUSD: fp(1.5)}); err != nil {
				t.Fatal(err)
			}
			if err := tc.close(s, j.ID); err != nil {
				t.Fatal(err)
			}
			got, _ := s.Job(ctx, j.ID)
			if got.CostUSD == nil || *got.CostUSD != 1.5 {
				t.Errorf("cost = %v", got.CostUSD)
			}
		})
	}
}

func TestUsageSurvivesReopen(t *testing.T) {
	ctx := tctx(t)
	dir := t.TempDir()
	s, _ := newStoreClock(t, dir)
	j, err := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordStepUsage(ctx, j.ID, j.ID, StepUsage{Models: []string{"m1"}, Tokens: &Tokens{1, 2, 3, 4}, CostUSD: fp(0.1)}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s2, _ := newStoreClock(t, dir)
	u, err := s2.JobUsage(ctx, j.ID)
	if err != nil || u.Steps != 1 || *u.Tokens != (Tokens{1, 2, 3, 4}) || *u.CostUSD != 0.1 || u.Models[0] != "m1" {
		t.Errorf("after reopen = %+v, %v", u, err)
	}
}

func TestSpendSince(t *testing.T) {
	ctx := tctx(t)
	s, c := newStoreClock(t, t.TempDir())
	day := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	eng, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	tri, _ := s.CreateJob(ctx, NewJob{Stage: "triage", Role: "engineer", Issue: 7})
	rec := func(at time.Time, id, step string, cost *float64) {
		t.Helper()
		c.t = at
		if _, err := s.RecordStepUsage(ctx, id, step, StepUsage{CostUSD: cost}); err != nil {
			t.Fatal(err)
		}
	}
	rec(day.Add(-time.Second), eng.ID, "a", fp(9)) // yesterday
	rec(day, eng.ID, "b", fp(1.5))                 // exactly midnight counts
	rec(day.Add(time.Hour), eng.ID, "c", nil)      // unpriced
	rec(day.Add(2*time.Hour), tri.ID, "a", fp(2))
	per, repo, err := s.SpendSince(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if got := per[RoleKey{"worker", "engineer"}]; got != (Spend{1.5, 1}) {
		t.Errorf("worker/engineer = %+v", got)
	}
	if got := per[RoleKey{"triage", "engineer"}]; got != (Spend{2, 0}) {
		t.Errorf("triage/engineer = %+v", got)
	}
	if repo != (Spend{3.5, 1}) {
		t.Errorf("repo = %+v", repo)
	}
}

func TestSpendSinceSurvivesReopen(t *testing.T) {
	ctx := tctx(t)
	dir := t.TempDir()
	c := &clock{t: t0}
	s, err := Open(ctx, dir, Options{Now: c.now})
	if err != nil {
		t.Fatal(err)
	}
	j, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	if _, err := s.RecordStepUsage(ctx, j.ID, "a", StepUsage{CostUSD: fp(4)}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s, err = Open(ctx, dir, Options{Now: c.now})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	_, repo, err := s.SpendSince(ctx, t0.Truncate(24*time.Hour))
	if err != nil || repo.USD != 4 {
		t.Fatalf("repo = %+v, err = %v", repo, err)
	}
}

func TestSpendBetween(t *testing.T) {
	ctx := tctx(t)
	s, c := newStoreClock(t, t.TempDir())
	day := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	j, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	for i, at := range []time.Time{day.Add(-time.Second), day, day.Add(time.Hour), day.Add(24 * time.Hour)} {
		c.t = at
		if _, err := s.RecordStepUsage(ctx, j.ID, string(rune('a'+i)), StepUsage{CostUSD: fp(float64(int(1) << i))}); err != nil {
			t.Fatal(err)
		}
	}
	_, repo, err := s.SpendBetween(ctx, day, day.Add(24*time.Hour))
	if err != nil || repo.USD != 6 {
		t.Errorf("between = %+v, %v; want 6 (bounds [from, to))", repo, err)
	}
	if _, since, _ := s.SpendSince(ctx, day); since.USD != 14 {
		t.Errorf("since = %+v, want 14", since)
	}
}

func TestRoleTokens(t *testing.T) {
	ctx := tctx(t)
	s, c := newStoreClock(t, t.TempDir())
	day := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	w, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	tr, _ := s.CreateJob(ctx, NewJob{Stage: "triage", Role: "engineer", Issue: 7})
	rec := func(at time.Time, id, step string, tok *Tokens) {
		t.Helper()
		c.t = at
		if _, err := s.RecordStepUsage(ctx, id, step, StepUsage{Tokens: tok, CostUSD: fp(1)}); err != nil {
			t.Fatal(err)
		}
	}
	rec(day.Add(-time.Second), w.ID, "a", &Tokens{1000, 0, 0, 0}) // 23:59:59 the day before
	rec(day, w.ID, "b", &Tokens{1, 2, 4, 1000})                   // midnight counts; cache read excluded
	rec(day.Add(time.Hour), w.ID, "c", nil)                       // no tokens reported adds 0
	rec(day.Add(2*time.Hour), tr.ID, "a", &Tokens{10, 20, 30, 0})
	got, err := s.RoleTokens(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if got[RoleKey{"worker", "engineer"}] != 7 || got[RoleKey{"triage", "engineer"}] != 60 {
		t.Errorf("tokens = %v", got)
	}
	next, _ := s.RoleTokens(ctx, day.Add(24*time.Hour))
	if len(next) != 0 {
		t.Errorf("next day = %v", next)
	}
	worst, err := s.RoleWorstTokens(ctx, RoleKey{"worker", "engineer"})
	if err != nil || worst != 1007 {
		t.Errorf("worst = %d, %v", worst, err)
	}
	none, err := s.RoleWorstTokens(ctx, RoleKey{"review", "x"})
	if err != nil || none != 0 {
		t.Errorf("none = %d, %v", none, err)
	}
}

func TestRoleTokensSurviveReopen(t *testing.T) {
	ctx := tctx(t)
	dir := t.TempDir()
	c := &clock{t: t0}
	s, err := Open(ctx, dir, Options{Now: c.now})
	if err != nil {
		t.Fatal(err)
	}
	j, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	if _, err := s.RecordStepUsage(ctx, j.ID, "a", StepUsage{Tokens: &Tokens{5, 6, 7, 8}}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s, err = Open(ctx, dir, Options{Now: c.now})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	got, err := s.RoleTokens(ctx, t0.Truncate(24*time.Hour))
	if err != nil || got[RoleKey{"worker", "engineer"}] != 18 {
		t.Fatalf("tokens = %v, %v", got, err)
	}
}

func TestSpendPeriods(t *testing.T) {
	ctx := tctx(t)
	s, c := newStoreClock(t, t.TempDir())
	now := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	eng, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	tri, _ := s.CreateJob(ctx, NewJob{Stage: "triage", Role: "engineer", Issue: 7})
	n := 0
	rec := func(at time.Time, id string, cost *float64) {
		t.Helper()
		n++
		c.t = at
		if _, err := s.RecordStepUsage(ctx, id, fmt.Sprintf("s%d", n), StepUsage{CostUSD: cost}); err != nil {
			t.Fatal(err)
		}
	}
	bounds := []PeriodBounds{{"24h", now.Add(-24 * time.Hour)}, {"7d", now.Add(-7 * 24 * time.Hour)}, {"30d", now.Add(-30 * 24 * time.Hour)}}
	per, repo, err := s.SpendPeriods(ctx, bounds)
	if err != nil || len(per) != 0 || len(repo) != 3 || repo[0] != (Spend{}) {
		t.Fatalf("empty: %v %v %v", per, repo, err)
	}
	rec(now.Add(-24*time.Hour), eng.ID, fp(1))                   // in all
	rec(now.Add(-24*time.Hour-time.Second), eng.ID, fp(10))      // 7d, 30d
	rec(now.Add(-30*24*time.Hour), eng.ID, fp(100))              // 30d only
	rec(now.Add(-30*24*time.Hour-time.Second), eng.ID, fp(1000)) // none
	rec(now.Add(-time.Hour), eng.ID, nil)                        // unpriced, all
	rec(now.Add(-time.Hour), tri.ID, fp(2))                      // same role, other stage
	per, repo, err = s.SpendPeriods(ctx, bounds)
	if err != nil {
		t.Fatal(err)
	}
	want := map[RoleKey][]Spend{
		{"worker", "engineer"}: {{1, 1}, {11, 1}, {111, 1}},
		{"triage", "engineer"}: {{2, 0}, {2, 0}, {2, 0}},
	}
	if !reflect.DeepEqual(per, want) {
		t.Errorf("per = %v, want %v", per, want)
	}
	if !reflect.DeepEqual(repo, []Spend{{3, 1}, {13, 1}, {113, 1}}) {
		t.Errorf("repo = %v", repo)
	}
}

func TestEarliestUsage(t *testing.T) {
	ctx := tctx(t)
	s, c := newStoreClock(t, t.TempDir())
	if _, ok, err := s.EarliestUsage(ctx); err != nil || ok {
		t.Fatalf("empty: ok=%v err=%v", ok, err)
	}
	j, _ := s.CreateJob(ctx, NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	a := time.Date(2026, 3, 5, 1, 2, 3, 0, time.UTC)
	c.t = a.Add(time.Hour)
	for _, st := range []string{"a", "b"} {
		if _, err := s.RecordStepUsage(ctx, j.ID, st, StepUsage{CostUSD: fp(1)}); err != nil {
			t.Fatal(err)
		}
		c.t = a
	}
	got, ok, err := s.EarliestUsage(ctx)
	if err != nil || !ok || !got.Equal(a) {
		t.Errorf("got %v %v %v, want %v", got, ok, err, a)
	}
}

func TestTokensCounted(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Tokens
		want int64
	}{
		{"all fields", Tokens{Input: 1, Output: 2, CacheWrite: 4, CacheRead: 1000}, 7},
		{"zero", Tokens{}, 0},
		{"cache read only", Tokens{CacheRead: 5}, 0},
	} {
		if got := tc.in.Counted(); got != tc.want {
			t.Errorf("%s: Counted() = %d, want %d", tc.name, got, tc.want)
		}
	}
}
