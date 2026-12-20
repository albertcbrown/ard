package snapshot

import (
	"context"
	"errors"
	"fmt"
	"go/build"
	"io"
	"log/slog"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/budget"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/limits"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/state"
)

var now = time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

func f64(v float64) *float64 { return &v }

type fakePool struct {
	st   pool.Stats
	held []pool.HeldInfo
}

func (f fakePool) Stats() pool.Stats          { return f.st }
func (f fakePool) HeldSlots() []pool.HeldInfo { return f.held }

type fakeLimits struct {
	rs     []limits.Reading
	blocks map[string]time.Time
}

func (f fakeLimits) Readings() []limits.Reading { return f.rs }
func (f fakeLimits) Until(fam string) time.Time { return f.blocks[fam] }

type fakeState struct {
	running, ended []state.Job
	job            map[string]state.JobUsage
	issue          map[int]map[string]state.JobUsage
	per            map[state.RoleKey]state.Spend
	repo           state.Spend
	err            error
	issueCalls     atomic.Int32
	since, since24 time.Time
	durs           map[state.RoleKey][]time.Duration
	periods        map[state.RoleKey][]state.Spend
	periodsRepo    []state.Spend
	periodsErr     error
	earliest       time.Time
	bounds         []state.PeriodBounds
	counts         map[state.RoleKey]state.JobCounts
	countsErr      error
	countCalls     int
	stats          map[int]state.IssueJobStats
}

func (f *fakeState) RunningJobs(context.Context) ([]state.Job, error) { return f.running, nil }
func (f *fakeState) EndedSince(_ context.Context, since time.Time) ([]state.Job, error) {
	if f.since.IsZero() {
		f.since = since // the first call is the display-zone day
	}
	f.since24 = since
	var out []state.Job
	for _, j := range f.ended {
		if !j.EndedAt.Before(since) {
			out = append(out, j)
		}
	}
	return out, nil
}
func (f *fakeState) JobUsage(_ context.Context, id string) (state.JobUsage, error) {
	return f.job[id], nil
}
func (f *fakeState) IssueUsage(_ context.Context, n int) (map[string]state.JobUsage, error) {
	f.issueCalls.Add(1)
	if f.err != nil {
		return nil, f.err
	}
	return f.issue[n], nil
}
func (f *fakeState) IssueJobStats(_ context.Context, n int) (state.IssueJobStats, error) {
	return f.stats[n], nil
}
func (f *fakeState) SpendSince(context.Context, time.Time) (map[state.RoleKey]state.Spend, state.Spend, error) {
	return f.per, f.repo, nil
}
func (f *fakeState) SpendPeriods(_ context.Context, b []state.PeriodBounds) (map[state.RoleKey][]state.Spend, []state.Spend, error) {
	f.bounds = b
	if f.periodsErr != nil {
		return nil, nil, f.periodsErr
	}
	repo := f.periodsRepo
	if repo == nil {
		repo = make([]state.Spend, len(b))
	}
	return f.periods, repo, nil
}
func (f *fakeState) EarliestUsage(context.Context) (time.Time, bool, error) {
	return f.earliest, !f.earliest.IsZero(), nil
}
func (f *fakeState) CountEndedSince(context.Context, time.Time, time.Time) (map[state.RoleKey]state.JobCounts, error) {
	f.countCalls++
	return f.counts, f.countsErr
}
func (f *fakeState) RoleDurations(_ context.Context, k state.RoleKey, limit int) ([]time.Duration, error) {
	ds := f.durs[k]
	if len(ds) > limit {
		ds = ds[:limit]
	}
	return ds, nil
}

type fakeControl struct {
	p map[string]controller.PauseState
	t []controller.TickInfo
}

func (f fakeControl) PauseStates() map[string]controller.PauseState { return f.p }
func (f fakeControl) Ticks() []controller.TickInfo                  { return f.t }

type fakeCaps struct{ caps []budget.Cap }

func (f fakeCaps) Capped(context.Context) ([]budget.Cap, time.Time, error) { return f.caps, now, nil }

func cfg() *config.Resolved {
	return &config.Resolved{BudgetUSDPerDay: 50, Roles: []config.Role{
		{Kind: config.KindWorker, Name: "engineer", Model: "claude-opus-5", Timeout: 30 * time.Minute},
		{Kind: config.KindTriage, Name: "lead", Model: "sonnet", Timeout: 10 * time.Minute},
	}}
}

func taker(s Sources) *Taker {
	s.Now = func() time.Time { return now }
	return New(s)
}

func TestPoolView(t *testing.T) {
	st := pool.Stats{
		Max: 3, Held: 2,
		WaitingBy: map[pool.Class]int{pool.ClassTriage: 2},
		WaitingRoles: []pool.RoleWait{
			{Class: pool.ClassTriage, Role: "lead", Count: 2, Oldest: time.Minute},
		},
		RefusedBy: map[pool.Class][]pool.Refusal{
			pool.ClassWorker: {
				{Role: "engineer", Reason: pool.DeniedBudget, Count: 1},
				{Role: "engineer", Reason: pool.DeniedLimited, Count: 3},
			},
		},
	}
	held := []pool.HeldInfo{{Key: "a"}, {Key: "b"}}
	snap := taker(Sources{Pool: func() PoolSource { return fakePool{st, held} }}).Take(context.Background())
	if snap.Pool.Used != 2 || snap.Pool.Max != 3 {
		t.Errorf("pool = %+v", snap.Pool)
	}
	want := []Waiting{
		{Class: "triage", Role: "lead", Reason: ReasonSlot, Count: 2, Oldest: time.Minute},
		{Class: "worker", Role: "engineer", Reason: ReasonBudget, Count: 1},
		{Class: "worker", Role: "engineer", Reason: ReasonLimited, Count: 3},
	}
	if len(snap.Pool.Waiting) != len(want) {
		t.Fatalf("waiting = %+v", snap.Pool.Waiting)
	}
	for i, w := range want {
		if !reflect.DeepEqual(snap.Pool.Waiting[i], w) {
			t.Errorf("waiting[%d] = %+v, want %+v", i, snap.Pool.Waiting[i], w)
		}
	}
}

func TestRunningJobs(t *testing.T) {
	fs := &fakeState{
		running: []state.Job{
			{ID: "J1", Stage: "worker", Role: "engineer", Issue: 7, PR: 9, CreatedAt: now.Add(-5 * time.Minute)},
			{ID: "J2", Stage: "triage", Role: "lead", Issue: 8, CreatedAt: now.Add(-time.Minute)},
			{ID: "J3", Stage: "worker", Role: "gone", Issue: 9, CreatedAt: now},
		},
		// J1: a finished step cost 0.40; its running step has no row yet.
		job: map[string]state.JobUsage{"J1": {CostUSD: f64(0.40), Steps: 1}},
	}
	snap := taker(Sources{State: fs, Config: cfg}).Take(context.Background())
	if len(snap.Running) != 3 {
		t.Fatalf("running = %+v", snap.Running)
	}
	j1, j2, j3 := snap.Running[0], snap.Running[1], snap.Running[2]
	if j1.Issue != 7 || j1.PR != 9 || j1.Stage != "worker" || j1.Role != "engineer" || j1.Model != "claude-opus-5" ||
		j1.Elapsed != 5*time.Minute || j1.Timeout != 30*time.Minute {
		t.Errorf("j1 = %+v", j1)
	}
	if j1.FinishedCostUSD == nil || *j1.FinishedCostUSD != 0.40 {
		t.Errorf("j1 cost = %v, want finished steps only (0.40)", j1.FinishedCostUSD)
	}
	if j2.FinishedCostUSD != nil || j2.Model != "sonnet" || j2.Timeout != 10*time.Minute {
		t.Errorf("j2 = %+v (no steps => nil cost)", j2)
	}
	if j3.Model != "" || j3.Timeout != 0 {
		t.Errorf("j3 with no role config = %+v", j3)
	}
	// Nil config still fills the rest.
	if s := taker(Sources{State: fs}).Take(context.Background()); len(s.Running) != 3 || s.Running[0].Timeout != 0 {
		t.Errorf("nil config: %+v", s.Running)
	}
}

func TestPauseAndTicks(t *testing.T) {
	start, end, next := now.Add(-time.Second), now, now.Add(9*time.Minute)
	ctl := fakeControl{
		p: map[string]controller.PauseState{
			"worker":   {Paused: true, Reason: controller.ReasonLabel},
			"triage":   {Paused: true, Reason: controller.ReasonUnreadable, Err: errors.New("boom")},
			"reviewer": {Paused: true, Reason: controller.ReasonPauseFile},
			"merger":   {Paused: true, Reason: controller.ReasonConfig},
			"scanner":  {},
		},
		t: []controller.TickInfo{{Loop: "worker", Count: 4, Start: start, End: end, Err: "x", NextAt: next, Backoff: true}},
	}
	snap := taker(Sources{Control: ctl}).Take(context.Background())
	var got []string
	for _, p := range snap.Pause {
		got = append(got, p.Loop+":"+string(p.Reason)+":"+p.Err)
	}
	want := "merger:config:,reviewer:pause-file:,triage:status-unreadable:boom,worker:label:"
	if strings.Join(got, ",") != want {
		t.Errorf("pause = %v", got)
	}
	if len(snap.Ticks) != 1 || snap.Ticks[0] != (TickView{Loop: "worker", Count: 4, Start: start, End: end, Err: "x", NextAt: next, Backoff: true}) {
		t.Errorf("ticks = %+v", snap.Ticks)
	}
}

func TestLimits(t *testing.T) {
	obs := now.Add(-90 * time.Second)
	reset := now.Add(2 * time.Hour)
	fl := fakeLimits{
		rs: []limits.Reading{
			{Window: "five_hour", Utilization: 0.42, Status: "allowed", ResetsAt: reset, ObservedAt: obs},
			{Window: "seven_day", Utilization: 85, Status: "allowed_warning", ResetsAt: reset, ObservedAt: now},
		},
		blocks: map[string]time.Time{"opus": now.Add(time.Hour), "haiku": now.Add(-time.Hour)},
	}
	snap := taker(Sources{Limits: func() LimitSource { return fl }}).Take(context.Background())
	w := snap.Limits.Windows
	if len(w) != 2 || w[0].Utilization != 0.42 || w[0].Status != "allowed" || !w[0].ResetsAt.Equal(reset) || w[0].Age != 90*time.Second {
		t.Errorf("windows = %+v", w)
	}
	if w[1].Utilization != 0.85 {
		t.Errorf("percent stream not normalised: %v", w[1].Utilization)
	}
	if b := snap.Limits.Blocks; len(b) != 1 || b[0].Family != "opus" || !b[0].Until.Equal(now.Add(time.Hour)) {
		t.Errorf("blocks = %+v (expired haiku block must not show)", b)
	}
	// Empty book.
	empty := taker(Sources{Limits: func() LimitSource { return fakeLimits{} }}).Take(context.Background())
	if len(empty.Limits.Windows) != 0 || len(empty.Limits.Blocks) != 0 {
		t.Errorf("empty = %+v", empty.Limits)
	}
}

func TestNormalizeUtilization(t *testing.T) {
	for in, want := range map[float64]float64{0: 0, 0.5: 0.5, 1: 1, 50: 0.5, 100: 1, 250: 1, -3: 0} {
		if got := NormalizeUtilization(in); got != want {
			t.Errorf("NormalizeUtilization(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestIssuesAndCache(t *testing.T) {
	dayStart := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	fs := &fakeState{
		running: []state.Job{{ID: "R1", Stage: "worker", Role: "engineer", Issue: 3, Status: state.StatusRunning, UpdatedAt: now}},
		ended: []state.Job{
			{ID: "E1", Stage: "triage", Role: "lead", Issue: 5, Status: state.StatusDone, EndedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)},
			{ID: "E2", Stage: "triage", Role: "lead", Issue: 6, Status: state.StatusDone, EndedAt: dayStart.Add(-time.Minute), UpdatedAt: dayStart},
			{ID: "S1", Stage: "scanner", Role: "cve", Issue: 0, Status: state.StatusDone, EndedAt: now},
		},
		issue: map[int]map[string]state.JobUsage{
			5: {"E1": {CostUSD: f64(0.25)}, "E0": {CostUSD: f64(0.5)}},
			3: {"R1": {CostUSD: f64(1)}},
		},
	}
	tk := taker(Sources{State: fs})
	snap := tk.Take(context.Background())
	if !fs.since.Equal(dayStart) || !snap.DayFrom.Equal(dayStart) {
		t.Errorf("since = %v", fs.since)
	}
	if len(snap.Issues) != 2 || snap.Issues[0].Issue != 3 || snap.Issues[1].Issue != 5 {
		t.Fatalf("issues = %+v (a job from 23:59 yesterday and scanner runs are excluded)", snap.Issues)
	}
	if i := snap.Issues[1]; i.CostUSD == nil || *i.CostUSD != 0.75 || i.State != "triage:lead done" || i.Jobs != 1 {
		t.Errorf("issue 5 = %+v", i)
	}
	if i := snap.Issues[0]; i.State != "worker:engineer running" || i.CostUSD == nil || *i.CostUSD != 1 {
		t.Errorf("issue 3 = %+v", i)
	}
	// Finished issue is cached; the running one is re-read each time.
	if n := fs.issueCalls.Load(); n != 2 {
		t.Fatalf("first take: IssueUsage calls = %d, want 2 (#3 and #5)", n)
	}
	tk.Take(context.Background())
	if n := fs.issueCalls.Load(); n != 3 {
		t.Errorf("second take: IssueUsage calls = %d, want 3 (only the running issue)", n)
	}
	tk.Invalidate(5)
	tk.Take(context.Background())
	if n := fs.issueCalls.Load(); n != 5 {
		t.Errorf("after Invalidate: IssueUsage calls = %d, want 5", n)
	}
	// A changed job invalidates the cache on its own.
	fs.ended[0].UpdatedAt = now
	tk.Take(context.Background())
	if n := fs.issueCalls.Load(); n != 7 {
		t.Errorf("after job update: IssueUsage calls = %d, want 7", n)
	}
}

func TestSpend(t *testing.T) {
	fs := &fakeState{
		per: map[state.RoleKey]state.Spend{
			{Stage: "worker", Role: "engineer"}: {USD: 12.5},
			{Stage: "triage", Role: "lead"}:     {USD: 1.5},
		},
		repo: state.Spend{USD: 14, Unpriced: 2},
	}
	capped := []budget.Cap{{Scope: "role", Stage: "worker", Role: "engineer", Limit: 10, Spent: state.Spend{USD: 12.5}}}
	snap := taker(Sources{State: fs, Config: cfg, Caps: fakeCaps{capped}}).Take(context.Background())
	sp := snap.Spend
	if sp.RepoUSD != 14 || sp.RepoCap != 50 || sp.Unpriced != 2 || len(sp.Roles) != 2 || sp.Roles[0].Role != "lead" ||
		sp.Roles[1].USD != 12.5 || len(sp.CappedNow) != 1 {
		t.Errorf("spend = %+v", sp)
	}
	if s := taker(Sources{State: fs}).Take(context.Background()); s.Spend.RepoCap != 0 || s.Spend.RepoUSD != 14 {
		t.Errorf("nil config spend = %+v", s.Spend)
	}
}

func TestSourceErrorKeepsOtherFields(t *testing.T) {
	fs := &fakeState{
		ended: []state.Job{{ID: "E1", Stage: "triage", Role: "lead", Issue: 5, Status: state.StatusDone, EndedAt: now}},
		repo:  state.Spend{USD: 3},
		err:   errors.New("disk"),
	}
	st := pool.Stats{Max: 2}
	snap := taker(Sources{State: fs, Pool: func() PoolSource { return fakePool{st: st} }}).Take(context.Background())
	if snap.Pool.Max != 2 || snap.Spend.RepoUSD != 3 || len(snap.Issues) != 1 {
		t.Errorf("snapshot = %+v", snap)
	}
	if len(snap.Errors) != 1 || !strings.Contains(snap.Errors[0], "disk") {
		t.Errorf("errors = %v", snap.Errors)
	}
}

func TestEmptySources(t *testing.T) {
	snap := New(Sources{}).Take(context.Background())
	if snap.TakenAt.IsZero() || snap.Pool.Max != 0 || len(snap.Errors) != 0 {
		t.Errorf("snapshot = %+v", snap)
	}
	snap = taker(Sources{Pool: func() PoolSource { return nil }, Limits: func() LimitSource { return nil }}).Take(context.Background())
	if len(snap.Errors) != 0 {
		t.Errorf("nil sources: %+v", snap)
	}
}

func TestEventsIncluded(t *testing.T) {
	ring := NewRing(4)
	ring.Append(Event{Msg: "a"})
	snap := taker(Sources{Ring: ring}).Take(context.Background())
	if len(snap.Events) != 1 || snap.Events[0].Msg != "a" {
		t.Errorf("events = %+v", snap.Events)
	}
}

// countingGetter is the PauseGate's one GitHub read, counted.
type countingGetter struct {
	f *fake.Fake
	n atomic.Int32
}

func (c *countingGetter) GetIssue(ctx context.Context, n int) (github.Issue, error) {
	c.n.Add(1)
	return c.f.GetIssue(ctx, n)
}

type loop struct{}

func (loop) Name() string                               { return "claiming" }
func (loop) Claims() bool                               { return true }
func (loop) Interval(*config.Resolved) time.Duration    { return time.Hour }
func (loop) Tick(context.Context, controller.Env) error { return nil }

func TestTakeMakesNoGitHubCall(t *testing.T) {
	f := fake.New()
	n := f.SeedIssue(github.Issue{})
	cg := &countingGetter{f: f}
	gate := controller.NewPauseGate(cg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	gate.SetStatusIssue(n)
	c, err := controller.New(controller.Deps{
		Log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		Config: func(context.Context) (*config.Resolved, error) { return cfg(), nil },
		Pause:  gate,
	}, loop{})
	if err != nil {
		t.Fatal(err)
	}
	tk := taker(Sources{Control: c, Config: cfg, State: &fakeState{}, Pool: func() PoolSource { return fakePool{} }})
	for range 3 {
		tk.Take(context.Background())
	}
	if got := cg.n.Load(); got != 0 {
		t.Errorf("GetIssue calls = %d, want 0", got)
	}
	if w := f.Writes(); len(w) != 0 {
		t.Errorf("writes = %v", w)
	}
}

func TestNoGitHubImport(t *testing.T) {
	pkg, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range pkg.Imports {
		if strings.HasSuffix(imp, "/internal/github") || strings.Contains(imp, "/internal/github/") {
			t.Errorf("snapshot imports %s", imp)
		}
	}
}

type fakeQueue []QueueItem

func (q fakeQueue) Queue() []QueueItem { return q }

func TestQueueFromSource(t *testing.T) {
	want := []QueueItem{{Issue: 5, Title: "t", Role: "engineer", PlanURL: "u"}}
	snap := taker(Sources{Approvals: fakeQueue(want)}).Take(context.Background())
	if len(snap.Queue) != 1 || snap.Queue[0] != want[0] {
		t.Fatalf("Queue = %+v", snap.Queue)
	}
	if s := taker(Sources{}).Take(context.Background()); s.Queue != nil {
		t.Fatalf("Queue = %+v without a source", s.Queue)
	}
}

func TestScannerViews(t *testing.T) {
	c := &config.Resolved{Roles: []config.Role{
		{Kind: config.KindScanner, Name: "cve", Every: 6 * time.Hour},
		{Kind: config.KindScanner, Name: "fresh", Every: time.Hour},
	}}
	last := now.Add(-time.Hour)
	src := func(_ context.Context, name string) (time.Time, string, bool) {
		return last, "dropped_backpressure", name == "cve"
	}
	snap := taker(Sources{State: &fakeState{}, Config: func() *config.Resolved { return c }, ScannerLast: src}).Take(context.Background())
	if len(snap.Scanners) != 2 {
		t.Fatalf("scanners %v", snap.Scanners)
	}
	if v := snap.Scanners[0]; v.Name != "cve" || !v.LastRun.Equal(last) || !v.NextDue.Equal(last.Add(6*time.Hour)) || v.LastOutcome != "dropped_backpressure" {
		t.Errorf("cve %+v", v)
	}
	if v := snap.Scanners[1]; !v.LastRun.IsZero() || !v.NextDue.IsZero() {
		t.Errorf("never-run scanner %+v", v)
	}
	snap = taker(Sources{State: &fakeState{}, Config: func() *config.Resolved { return c }}).Take(context.Background())
	if len(snap.Scanners) != 2 || !snap.Scanners[0].LastRun.IsZero() {
		t.Errorf("without a source: %+v", snap.Scanners)
	}
}

func TestSpendRolling(t *testing.T) {
	k := state.RoleKey{Stage: "worker", Role: "engineer"}
	fs := &fakeState{
		repo:        state.Spend{USD: 1},
		periods:     map[state.RoleKey][]state.Spend{k: {{USD: 4, Unpriced: 1}, {USD: 18}, {USD: 61}}},
		periodsRepo: []state.Spend{{USD: 4, Unpriced: 1}, {USD: 18}, {USD: 61}},
		earliest:    now.Add(-10 * 24 * time.Hour),
	}
	sp := taker(Sources{State: fs}).Take(context.Background()).Spend
	if sp.Last24h.USD != 4 || sp.Last24h.Unpriced != 1 || !sp.Last24h.Any || sp.Last7d.USD != 18 || sp.Last30d.USD != 61 || sp.Last30d.Period != PeriodLast30d {
		t.Errorf("rolling = %+v", sp)
	}
	if !sp.Since30d.Equal(fs.earliest) {
		t.Errorf("Since30d = %v", sp.Since30d)
	}
	if len(sp.Roles) != 1 || sp.Roles[0].Last7d.USD != 18 || sp.Session.Any {
		t.Errorf("roles = %+v session = %+v", sp.Roles, sp.Session)
	}
	if len(fs.bounds) != 3 || !fs.bounds[0].From.Equal(now.Add(-24*time.Hour)) || !fs.bounds[2].From.Equal(now.Add(-30*24*time.Hour)) {
		t.Errorf("bounds = %+v", fs.bounds)
	}
	fs.earliest = now.Add(-31 * 24 * time.Hour)
	if sp := taker(Sources{State: fs}).Take(context.Background()).Spend; !sp.Since30d.IsZero() {
		t.Errorf("Since30d = %v, want zero for full history", sp.Since30d)
	}
	fs.periodsErr = errors.New("boom")
	snap := taker(Sources{State: fs}).Take(context.Background())
	if snap.Spend.RepoUSD != 1 || len(snap.Errors) != 1 || !strings.Contains(snap.Errors[0], "boom") {
		t.Errorf("after error: %+v %v", snap.Spend, snap.Errors)
	}
}

func TestSessionJobs(t *testing.T) {
	ctx := context.Background()
	fs := &fakeState{counts: map[state.RoleKey]state.JobCounts{
		{Stage: "worker", Role: "engineer"}: {Done: 2, Failed: 1},
		{Stage: "review", Role: "a"}:        {Done: 1},
	}}
	snap := taker(Sources{State: fs}).Take(ctx)
	if fs.countCalls != 0 || len(snap.SessionJobs) != 0 {
		t.Errorf("no session start: calls %d jobs %+v", fs.countCalls, snap.SessionJobs)
	}
	snap = taker(Sources{State: fs, SessionStart: now.Add(-time.Hour)}).Take(ctx)
	want := []RoleJobs{{Stage: "review", Role: "a", Done: 1}, {Stage: "worker", Role: "engineer", Done: 2, Failed: 1}}
	if fs.countCalls != 1 || !reflect.DeepEqual(snap.SessionJobs, want) {
		t.Errorf("calls %d jobs %+v", fs.countCalls, snap.SessionJobs)
	}
	fs.countsErr = errors.New("boom")
	fs.counts = nil
	snap = taker(Sources{State: fs, SessionStart: now.Add(-time.Hour)}).Take(ctx)
	if len(snap.Errors) != 1 || !strings.Contains(snap.Errors[0], "session jobs") {
		t.Errorf("errors %v", snap.Errors)
	}
}

func TestPoolWaitingItems(t *testing.T) {
	var items []pool.WaitItem
	for i := 1; i <= 60; i++ {
		items = append(items, pool.WaitItem{Number: i, Priority: 1})
	}
	items = append(items, pool.WaitItem{Number: 0}, pool.WaitItem{Number: -4})
	v := poolView(pool.Stats{WaitingRoles: []pool.RoleWait{
		{Class: pool.ClassWorker, Role: "engineer", Count: 60, Items: items},
		{Class: pool.ClassReview, Role: "rev", Count: 1, Items: []pool.WaitItem{{Number: 9, Priority: 3}}},
	}})
	if len(v.Waiting) != 2 {
		t.Fatalf("waiting = %+v", v.Waiting)
	}
	rev, w := v.Waiting[0], v.Waiting[1]
	if rev.Class != "review" || len(rev.Items) != 1 || rev.Items[0].PR != 9 || rev.Items[0].Issue != 0 || rev.Items[0].Priority != "p3" {
		t.Errorf("review = %+v", rev)
	}
	if len(w.Items) != maxWaitingItems || w.More != 10 || w.Count != 60 {
		t.Errorf("worker: %d items, more %d, count %d", len(w.Items), w.More, w.Count)
	}
	if w.Items[0].Issue != 1 || w.Items[0].Priority != "p1" || w.Items[49].Issue != 50 {
		t.Errorf("order: %+v ... %+v", w.Items[0], w.Items[49])
	}
}

func TestFinishedViews(t *testing.T) {
	at := time.Date(2026, 3, 10, 0, 30, 0, 0, time.UTC)
	ic := NewIssueCache()
	closed := func(n int, reason string, ago time.Duration, lbl ...string) CachedIssue {
		return CachedIssue{Number: n, Title: "t", Labels: lbl, StateReason: reason, ClosedAt: at.Add(-ago)}
	}
	ic.ReplaceClosed([]CachedIssue{
		closed(1, "completed", 23*time.Hour+59*time.Minute, "ard:done"),
		closed(2, "completed", 24*time.Hour+time.Minute, "ard:done"),
		closed(3, "not_planned", time.Hour, "ard:done"),
		closed(4, "duplicate", time.Hour, "ard:done"),
		closed(5, "completed", 2*time.Hour),             // no label, no jobs
		closed(6, "completed", time.Hour),               // jobs only, no label
		closed(7, "completed", 30*time.Minute, "ard:x"), // newest, no PR
	})
	first := at.Add(-5 * time.Hour)
	fs := &fakeState{
		// Open issue 8 has a done task in the window; it must not appear.
		ended: []state.Job{{ID: "O", Stage: "worker", Role: "engineer", Issue: 8, Status: state.StatusDone, EndedAt: at.Add(-time.Hour), UpdatedAt: at.Add(-time.Hour)}},
		stats: map[int]state.IssueJobStats{
			1: {Total: 9, FirstAt: first, PR: 761, ByStage: map[string]int{"triage": 2, "worker": 3, "review": 4}},
			6: {Total: 1, FirstAt: first, PR: 3, ByStage: map[string]int{"worker": 1}},
			7: {Total: 1, FirstAt: first, ByStage: map[string]int{"triage": 1}},
		},
		issue: map[int]map[string]state.JobUsage{
			1: {"T": {CostUSD: f64(0.5)}, "W": {CostUSD: f64(1)}, "R": {CostUSD: f64(0.25)}, "F": {CostUSD: f64(0.25)}},
		},
	}
	tk := New(Sources{State: fs, Mirror: ic, Now: func() time.Time { return at }})
	snap := tk.Take(context.Background())
	var got []int
	for _, v := range snap.Finished {
		got = append(got, v.Issue)
	}
	if want := []int{7, 6, 1}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("finished = %v, want %v (newest closed first)", got, want)
	}
	v := snap.Finished[2]
	if v.CostUSD == nil || *v.CostUSD != 2 || v.MergedPR != 761 || v.Jobs != 9 || v.StageJobs["review"] != 4 || !v.FirstJobAt.Equal(first) {
		t.Errorf("issue 1 = %+v", v)
	}
	if v := snap.Finished[0]; v.MergedPR != 0 || v.CostUSD != nil {
		t.Errorf("issue 7 = %+v, want no PR and no cost", v)
	}
	if !snap.DayFrom.Equal(time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("DayFrom = %v: budget day must stay the display-zone day", snap.DayFrom)
	}
}

func TestTickOverrunReachesView(t *testing.T) {
	ctl := fakeControl{t: []controller.TickInfo{{Loop: "triage", Count: 2, Active: true, Overrun: 45 * time.Second}}}
	snap := taker(Sources{Control: ctl}).Take(context.Background())
	if len(snap.Ticks) != 1 || snap.Ticks[0].Overrun != 45*time.Second {
		t.Errorf("ticks = %+v", snap.Ticks)
	}
}

func TestScannerViewOpenCount(t *testing.T) {
	c := &config.Resolved{Roles: []config.Role{
		{Kind: config.KindScanner, Name: "cve", Every: time.Hour, MaxOpen: 5},
		{Kind: config.KindScanner, Name: "lts", Every: time.Hour, MaxOpen: 3},
	}}
	ic := NewIssueCache()
	ic.Add(now,
		CachedIssue{Number: 1, Title: "a", Labels: []string{"ard:scanner:cve"}},
		CachedIssue{Number: 2, Title: "b", Labels: []string{"ard:scanner:cve"}},
		CachedIssue{Number: 3, Title: "c", Labels: []string{"ard:scanner:lts"}},
		CachedIssue{Number: 4, Title: "d", Labels: []string{"ard:work"}},
	)
	ic.ReplaceClosed([]CachedIssue{{Number: 5, Title: "e", Labels: []string{"ard:scanner:cve"}, StateReason: "completed", ClosedAt: now}})
	synth := func(_ context.Context, name string) int {
		if name == "lts" {
			return 2
		}
		return 0
	}
	snap := taker(Sources{State: &fakeState{}, Mirror: ic, ScannerSyntheticOpen: synth, Config: func() *config.Resolved { return c }}).Take(context.Background())
	if len(snap.Scanners) != 2 {
		t.Fatalf("scanners %v", snap.Scanners)
	}
	if v := snap.Scanners[0]; v.Open != 2 || v.MaxOpen != 5 {
		t.Errorf("cve open %d max %d, want 2 of 5 (closed and unlabelled issues do not count)", v.Open, v.MaxOpen)
	}
	if v := snap.Scanners[1]; v.Open != 3 || v.MaxOpen != 3 {
		t.Errorf("lts open %d max %d, want 1 mirror + 2 synthetic of 3", v.Open, v.MaxOpen)
	}
}
