package snapshot

import (
	"context"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/budget"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/state"
)

func mins(ns ...int) []time.Duration {
	var out []time.Duration
	for _, n := range ns {
		out = append(out, time.Duration(n)*time.Minute)
	}
	return out
}

func TestMedian(t *testing.T) {
	many := make([]time.Duration, 25) // newest first: 20 of 1m, then 5 of 100m
	for i := range many {
		many[i] = time.Minute
		if i >= 20 {
			many[i] = 100 * time.Minute
		}
	}
	for _, tc := range []struct {
		name string
		in   []time.Duration
		want time.Duration
		ok   bool
	}{
		{"none", nil, 0, false},
		{"two", mins(1, 2), 0, false},
		{"three", mins(9, 1, 5), 5 * time.Minute, true},
		{"even", mins(4, 1, 3, 2), 150 * time.Second, true},
		{"only last 20", many, time.Minute, true},
	} {
		got, ok := Median(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: Median = %v, %v; want %v, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRunningETA(t *testing.T) {
	for _, tc := range []struct {
		name    string
		elapsed time.Duration
		ok      bool
		want    time.Duration
	}{
		{"less", 4 * time.Minute, true, 6 * time.Minute},
		{"equal", 10 * time.Minute, true, 0},
		{"greater", 15 * time.Minute, true, 0},
		{"few samples", time.Minute, false, 0},
	} {
		e := RunningETA(now, 10*time.Minute, tc.ok, tc.elapsed)
		if e.Known != tc.ok || (tc.ok && !e.At.Equal(now.Add(tc.want))) {
			t.Errorf("%s: %+v", tc.name, e)
		}
	}
}

func TestQueuedETA(t *testing.T) {
	next := now.Add(3 * time.Minute)
	if e := QueuedETA(now, next, 10*time.Minute, true); !e.Known || !e.At.Equal(now.Add(13*time.Minute)) {
		t.Errorf("next tick + median: %+v", e)
	}
	if e := QueuedETA(now, now.Add(-time.Minute), 10*time.Minute, true); !e.At.Equal(now.Add(10 * time.Minute)) {
		t.Errorf("late tick counts as now: %+v", e)
	}
	if e := QueuedETA(now, next, 0, false); e.Known {
		t.Errorf("few samples: %+v", e)
	}
	if e := QueuedETA(now, time.Time{}, time.Minute, true); e.Known {
		t.Errorf("no tick yet: %+v", e)
	}
}

func TestPausedResume(t *testing.T) {
	at := time.Date(2026, 3, 10, 2, 34, 0, 0, time.UTC)
	until := time.Date(2026, 3, 10, 7, 10, 0, 0, time.UTC)
	day := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	got := ResumeAt([]BlockView{{Family: "opus", Until: until}}, []budget.Cap{{Stage: "worker", Role: "engineer"}}, day)
	if len(got) != 2 || got[0].Kind != PausedLimit || !got[0].At.Equal(until) {
		t.Fatalf("limit: %+v", got)
	}
	if d := got[0].At.Sub(at); d != 4*time.Hour+36*time.Minute {
		t.Errorf("in %v, want 4h36m", d)
	}
	if got[1].Kind != PausedBudget || !got[1].At.Equal(day.Add(24*time.Hour)) {
		t.Errorf("budget: %+v", got[1])
	}
}

// Fixture jobs through Take with a fake clock: running and queued ETAs, one
// durations query per role, and few samples shown as unknown.
func TestTakeETAs(t *testing.T) {
	c := cfg()
	c.Intervals.Workers = config.Duration(5 * time.Minute)
	c.Intervals.Triage = config.Duration(15 * time.Minute)
	eng := state.RoleKey{Stage: "worker", Role: "engineer"}
	fs := &fakeState{
		running: []state.Job{
			{ID: "J1", Stage: "worker", Role: "engineer", Issue: 7, CreatedAt: now.Add(-4 * time.Minute)},
			{ID: "J2", Stage: "triage", Role: "lead", Issue: 8, CreatedAt: now.Add(-time.Minute)},
		},
		durs: map[state.RoleKey][]time.Duration{
			eng:                             mins(10, 12, 8),
			{Stage: "triage", Role: "lead"}: mins(1, 2),
		},
	}
	ctl := fakeControl{t: []controller.TickInfo{{Loop: "workers", Start: now.Add(-2 * time.Minute)}}}
	p := fakePool{st: pool.Stats{Max: 2, Held: 2, WaitingRoles: []pool.RoleWait{{Class: pool.ClassWorker, Role: "engineer", Count: 1}}}}
	snap := taker(Sources{State: fs, Config: func() *config.Resolved { return c }, Control: ctl, Pool: func() PoolSource { return p }}).Take(context.Background())
	j1, j2 := snap.Running[0], snap.Running[1]
	if !j1.MedianOK || j1.MedianDur != 10*time.Minute || !j1.ETA.Known || !j1.ETA.At.Equal(now.Add(6*time.Minute)) {
		t.Errorf("j1 = %+v", j1)
	}
	if j2.MedianOK || j2.ETA.Known {
		t.Errorf("j2 with 2 samples = %+v", j2)
	}
	if len(snap.Queued) != 1 {
		t.Fatalf("queued = %+v", snap.Queued)
	}
	// next tick: last start -2m + 5m interval = +3m; plus the 10m median.
	if q := snap.Queued[0]; !q.ETA.Known || !q.ETA.At.Equal(now.Add(13*time.Minute)) {
		t.Errorf("queued = %+v", q)
	}
}

func TestRunningRowMapping(t *testing.T) {
	fs := &fakeState{running: []state.Job{
		{ID: "R", Stage: "review", Role: "eng-review", Issue: 530, PR: 628, CreatedAt: now},
		{ID: "S", Stage: "scanner", Role: "deps", CreatedAt: now},
	}}
	snap := taker(Sources{State: fs}).Take(context.Background())
	r, s := snap.Running[0], snap.Running[1]
	if r.Issue != 530 || r.PR != 628 || r.Stage != "review" {
		t.Errorf("review row = %+v", r)
	}
	if s.Issue != 0 || s.PR != 0 {
		t.Errorf("scanner row = %+v", s)
	}
}

// Real store: session and today totals equal SpendSince, a step before the
// session start counts for today only, and a running job's live cost follows
// RecordStepUsage (nil before the first step).
func TestSpendPeriodsAndLiveCost(t *testing.T) {
	ctx := context.Background()
	clk := time.Date(2026, 3, 10, 8, 0, 0, 0, time.UTC)
	st, err := state.Open(ctx, t.TempDir(), state.Options{Now: func() time.Time { return clk }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	})
	j, err := st.CreateJob(ctx, state.NewJob{Stage: "worker", Role: "engineer", Issue: 7})
	if err != nil {
		t.Fatal(err)
	}
	record := func(step string, cost *float64) {
		t.Helper()
		if _, err := st.RecordStepUsage(ctx, j.ID, step, state.StepUsage{CostUSD: cost}); err != nil {
			t.Fatal(err)
		}
	}
	sessionStart := clk.Add(time.Hour)
	take := func() Snapshot {
		return New(Sources{State: st, SessionStart: sessionStart, Now: func() time.Time { return clk }}).Take(ctx)
	}

	if s := take(); s.Running[0].LiveCostUSD != nil || s.Spend.Today.Any || s.Spend.Session.Any {
		t.Errorf("before the first step: %+v %+v", s.Running[0], s.Spend)
	}
	record("a", f64(0.5)) // before the session start
	clk = clk.Add(2 * time.Hour)
	record("b", f64(0.25)) // in the session
	record("c", nil)       // unpriced

	snap := take()
	live := snap.Running[0].LiveCostUSD
	if live == nil || *live != 0.75 {
		t.Errorf("live cost = %v, want 0.75", live)
	}
	_, today, _ := st.SpendSince(ctx, snap.DayFrom)
	_, session, _ := st.SpendSince(ctx, sessionStart)
	if snap.Spend.Today.USD != today.USD || snap.Spend.Today.Unpriced != today.Unpriced || snap.Spend.Today.Period != PeriodToday {
		t.Errorf("today = %+v, want %+v", snap.Spend.Today, today)
	}
	if snap.Spend.Session.USD != session.USD || snap.Spend.Session.Unpriced != session.Unpriced || snap.Spend.Session.Period != PeriodSession {
		t.Errorf("session = %+v, want %+v", snap.Spend.Session, session)
	}
	if snap.Spend.Session.USD != 0.25 || snap.Spend.Today.USD != 0.75 {
		t.Errorf("session %v today %v", snap.Spend.Session.USD, snap.Spend.Today.USD)
	}
	if len(snap.Spend.Roles) != 1 || snap.Spend.Roles[0].Session.USD != 0.25 || snap.Spend.Roles[0].Today.USD != 0.75 {
		t.Errorf("roles = %+v", snap.Spend.Roles)
	}
	if len(snap.Issues) != 1 || snap.Issues[0].Period != PeriodTotal || snap.Issues[0].CostUSD == nil || *snap.Issues[0].CostUSD != 0.75 {
		t.Errorf("issues = %+v", snap.Issues)
	}
	// Clock before the session start: nothing counts for the session.
	sessionStart = clk.Add(time.Hour)
	if s := take(); s.Spend.Session.Any {
		t.Errorf("session before start: %+v", s.Spend.Session)
	}
}

func TestRunningETAOverdue(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	e := RunningETA(now, time.Minute, true, 3*time.Minute+10*time.Second)
	if !e.Known || !e.At.Equal(now) || !e.PastMedianAt.Equal(now.Add(-2*time.Minute-10*time.Second)) {
		t.Errorf("overdue: %+v", e)
	}
	if e := RunningETA(now, time.Minute, true, 20*time.Second); !e.PastMedianAt.IsZero() || !e.At.Equal(now.Add(40*time.Second)) {
		t.Errorf("under median: %+v", e)
	}
	if e := RunningETA(now, time.Minute, false, time.Hour); e != (ETA{}) {
		t.Errorf("unknown: %+v", e)
	}
}
