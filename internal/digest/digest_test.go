package digest

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/state"
)

type fakeStore struct {
	events    []state.Event
	from, to  time.Time
	jobs      map[state.RoleKey]state.JobCounts
	spend     state.Spend
	prJobs    []state.PRJob
	costs     map[int]float64
	costCalls int
}

func (f *fakeStore) AppendEvent(_ context.Context, e state.Event) error {
	f.events = append(f.events, e)
	return nil
}

func (f *fakeStore) Events(_ context.Context, fl state.EventFilter) ([]state.Event, error) {
	var out []state.Event
	for _, e := range f.events {
		if e.Kind == fl.Kind && !e.At.Before(fl.Since) {
			out = append(out, e)
		}
	}
	return out, nil
}

func (f *fakeStore) CountEndedSince(_ context.Context, from, to time.Time) (map[state.RoleKey]state.JobCounts, error) {
	f.from, f.to = from, to
	return f.jobs, nil
}

func (f *fakeStore) SpendBetween(context.Context, time.Time, time.Time) (map[state.RoleKey]state.Spend, state.Spend, error) {
	return nil, f.spend, nil
}

func (f *fakeStore) PRJobsBetween(context.Context, time.Time, time.Time) ([]state.PRJob, error) {
	return f.prJobs, nil
}

func (f *fakeStore) IssueCost(_ context.Context, n int) (float64, int, error) {
	f.costCalls++
	return f.costs[n], 0, nil
}

type fakeMirror struct{ open, closed []mirror.Item }

func (m fakeMirror) Open() []mirror.Item   { return m.open }
func (m fakeMirror) Closed() []mirror.Item { return m.closed }

type fakeReader struct {
	issues []github.Issue
	err    error
}

func (r fakeReader) ListIssues(context.Context, github.ListIssuesOpts) ([]github.Issue, error) {
	return r.issues, r.err
}

type fakeEffects struct {
	bodies []string
	err    error
	dry    bool
}

func (e *fakeEffects) CreateComment(_ context.Context, _ int, body string) (github.Comment, error) {
	if e.err != nil {
		return github.Comment{}, e.err
	}
	e.bodies = append(e.bodies, body)
	return github.Comment{}, nil
}
func (e *fakeEffects) DryRun() bool { return e.dry }

func setup(now *time.Time) (*Loop, *fakeStore, *fakeEffects, *fakeReader) {
	st := &fakeStore{}
	fx := &fakeEffects{}
	rd := &fakeReader{}
	l := NewLoop(Deps{Store: st, Reader: rd, Effects: fx, StatusIssue: func() int { return 1 }, Now: func() time.Time { return *now }})
	return l, st, fx, rd
}

var noon = time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC)

func TestTickPostsOnce(t *testing.T) {
	now := noon
	l, st, fx, _ := setup(&now)
	for i := 0; i < 2; i++ {
		if err := l.Tick(context.Background(), controllerEnv()); err != nil {
			t.Fatal(err)
		}
	}
	if len(fx.bodies) != 1 || len(st.events) != 1 {
		t.Fatalf("posts = %d, events = %d; want 1, 1", len(fx.bodies), len(st.events))
	}
	if !strings.Contains(fx.bodies[0], "day=2026-03-04") {
		t.Errorf("body = %q", fx.bodies[0])
	}
	// Restart: a new loop over the same store posts nothing; the next day posts.
	l2 := NewLoop(l.d)
	_ = l2.Tick(context.Background(), controllerEnv())
	if len(fx.bodies) != 1 {
		t.Errorf("restart reposted")
	}
	now = noon.Add(24 * time.Hour)
	_ = l2.Tick(context.Background(), controllerEnv())
	if len(fx.bodies) != 2 {
		t.Errorf("next day posts = %d, want 2", len(fx.bodies))
	}
}

func TestTickNoStatusIssue(t *testing.T) {
	now := noon
	l, st, fx, _ := setup(&now)
	l.d.StatusIssue = func() int { return 0 }
	_ = l.Tick(context.Background(), controllerEnv())
	if len(fx.bodies)+len(st.events) != 0 {
		t.Error("posted without a status issue")
	}
}

func TestTickPostFailsNoEvent(t *testing.T) {
	now := noon
	l, st, fx, _ := setup(&now)
	fx.err = errors.New("boom")
	_ = l.Tick(context.Background(), controllerEnv())
	if len(st.events) != 0 {
		t.Fatal("event stored after a failed post")
	}
	fx.err = nil
	_ = l.Tick(context.Background(), controllerEnv())
	if len(fx.bodies) != 1 {
		t.Error("no retry")
	}
}

func TestTickDryRun(t *testing.T) {
	now := noon
	l, st, fx, _ := setup(&now)
	fx.dry = true
	_ = l.Tick(context.Background(), controllerEnv())
	if len(fx.bodies)+len(st.events) != 0 {
		t.Error("dry run posted or stored")
	}
}

func TestTickReaderError(t *testing.T) {
	now := noon
	l, _, fx, rd := setup(&now)
	rd.err = errors.New("api")
	if err := l.Tick(context.Background(), controllerEnv()); err == nil || len(fx.bodies) != 0 {
		t.Errorf("err = %v, posts = %d", err, len(fx.bodies))
	}
}

func TestWindowPreviousDay(t *testing.T) {
	now := noon
	l, st, _, _ := setup(&now)
	_ = l.Tick(context.Background(), controllerEnv())
	if !st.from.Equal(time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)) || !st.to.Equal(time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("window = [%v, %v)", st.from, st.to)
	}
}

func TestQueueDepthByLabel(t *testing.T) {
	now := noon
	l, _, fx, rd := setup(&now)
	rd.issues = []github.Issue{
		{Number: 2, Labels: []string{"ard:pending", "bug"}},
		{Number: 3, Labels: []string{"ard:pending", "ard:hold"}},
		{Number: 4, IsPR: true, Labels: []string{"ard:hold"}},
	}
	_ = l.Tick(context.Background(), controllerEnv())
	b := fx.bodies[0]
	if !strings.Contains(b, "| `ard:pending` | 2 |") || !strings.Contains(b, "| `ard:hold` | 1 |") || strings.Contains(b, "bug") {
		t.Errorf("body = %s", b)
	}
}

func TestRenderZeroAndUnsafe(t *testing.T) {
	zero := Render(Data{Day: "2026-03-04"})
	for _, want := range []string{"<!-- ard:digest day=2026-03-04 -->", "**Jobs run:** 0", "**Failures:** 0", "**Spend:** $0.00"} {
		if !strings.Contains(zero, want) {
			t.Errorf("zero digest lacks %q:\n%s", want, zero)
		}
	}
	d := Data{
		Day:   "2026-03-04",
		Queue: map[string]int{"ard:x @evil": 1},
		Jobs:  map[state.RoleKey]state.JobCounts{{Stage: "worker", Role: "Bad Role@x"}: {Done: 1, Failed: 2}},
		Total: state.Spend{USD: 1.5, Unpriced: 2},
	}
	out := Render(d)
	if strings.Contains(out, "@") || !strings.Contains(out, "worker/? | 2") || !strings.Contains(out, "2 steps reported no cost") || !strings.Contains(out, "**Jobs run:** 3") {
		t.Errorf("render:\n%s", out)
	}
}

func TestIntervalAndClaims(t *testing.T) {
	l := NewLoop(Deps{})
	if l.Claims() || l.Name() != "digest" || l.Interval(nil) != 10*time.Minute {
		t.Error("loop identity")
	}
}

func controllerEnv() controller.Env { return controller.Env{} }

func TestWaitingForInputsCounter(t *testing.T) {
	gate := func(issue int, reason string) state.Event {
		return state.Event{Kind: state.EventGate, Issue: issue, At: noon.Add(-time.Hour), Data: []byte(`{"verdict":"x","reason":"` + reason + `"}`)}
	}
	now := noon
	l, st, fx, rd := setup(&now)
	rd.issues = []github.Issue{{Number: 2}, {Number: 3}, {Number: 4}, {Number: 9, IsPR: true}}
	st.events = []state.Event{
		gate(2, "waiting-for-inputs"),
		gate(3, "waiting-for-inputs"), gate(3, "inputs-ready"), // landed: not counted
		gate(4, "waiting-for-inputs"),
		gate(5, "waiting-for-inputs"), // closed issue: not listed
		gate(9, "waiting-for-inputs"), // a PR is not an issue
	}
	_ = l.Tick(context.Background(), controllerEnv())
	if b := fx.bodies[0]; !strings.Contains(b, "**Waiting for inputs:** 2") {
		t.Errorf("body = %s", b)
	}
	// None waiting: the line is absent.
	now2 := noon.Add(24 * time.Hour)
	l2, _, fx2, _ := setup(&now2)
	_ = l2.Tick(context.Background(), controllerEnv())
	if strings.Contains(fx2.bodies[0], "Waiting for inputs") {
		t.Errorf("counter shown with nothing waiting: %s", fx2.bodies[0])
	}
}

func TestTickSections(t *testing.T) {
	now := noon
	l, st, fx, _ := setup(&now)
	day := time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)
	st.events = []state.Event{
		{At: day, Kind: state.EventMerge, Issue: 10, Data: []byte(`{"pr":11}`)},
		{At: day, Kind: state.EventMerge, Issue: 20, Data: []byte(`{"pr":21,"actor":"someone"}`)},
	}
	st.costs = map[int]float64{10: 1.5, 12: 0.5}
	st.prJobs = []state.PRJob{
		{Issue: 10, PR: 11, Opened: day, FirstTriageAt: day.Add(-2 * time.Hour)},
		{Issue: 10, PR: 11, Opened: day.Add(time.Hour), FirstTriageAt: day.Add(-2 * time.Hour)},
	}
	secret := "SECRET-TITLE @someone"
	l.d.Mirror = fakeMirror{
		closed: []mirror.Item{
			{Number: 12, State: "closed", StateReason: "completed", ClosedAt: day, Title: secret, Body: secret},
			{Number: 13, State: "closed", StateReason: "not_planned", ClosedAt: day},
		},
		open: []mirror.Item{
			{Number: 30, Title: secret, Labels: []string{"ard:needs-human"}, UpdatedAt: now.Add(-3 * time.Hour)},
			{Number: 31, Labels: []string{"ard:executor:failed"}, UpdatedAt: now.Add(-time.Hour)},
			{Number: 32, IsPR: true, Labels: []string{"ard:needs-approval"}, UpdatedAt: now.Add(-30 * time.Minute)},
			{Number: 33, Labels: []string{"ard:pending"}, UpdatedAt: now},
		},
	}
	if err := l.Tick(context.Background(), controllerEnv()); err != nil {
		t.Fatal(err)
	}
	if len(fx.bodies) != 1 {
		t.Fatalf("bodies = %d", len(fx.bodies))
	}
	b := fx.bodies[0]
	for _, w := range []string{
		"- #10 · PR #11 · $1.50\n", "- #12 · $0.50\n",
		"- #30 · ard:needs-human · 3h 0m\n", "- #31 · ard:executor:failed · 1h 0m\n", "- #32 · ard:needs-approval · 30m\n",
		"Merged PRs: 1", "Cost per merged PR: $1.50", "to PR opened: 2h 0m",
	} {
		if !strings.Contains(b, w) {
			t.Errorf("missing %q in:\n%s", w, b)
		}
	}
	for _, bad := range []string{"SECRET-TITLE", "@", "#20", "#13", "#33"} {
		if strings.Contains(b, bad) {
			t.Errorf("unexpected %q in:\n%s", bad, b)
		}
	}
}

func TestRenderSections(t *testing.T) {
	rows := func(n int) []Row {
		var r []Row
		for i := 1; i <= n; i++ {
			r = append(r, Row{Issue: i, PR: i + 100, CostUSD: 1})
		}
		return r
	}
	med := int64(3720)
	tests := []struct {
		name string
		d    Data
		want []string
		not  []string
	}{
		{"empty", Data{Day: "2026-03-04"}, []string{"**Shipped**\n\nnone", "**Waiting on you**\n\nnone", "Cost per merged PR: n/a", "to PR opened: n/a"}, nil},
		{"one", Data{Day: "2026-03-04", Shipped: rows(1), Waiting: []WaitRow{{Issue: 5, Reason: "ard:needs-human", Waited: 26 * time.Hour}}, Merged: 2, MergedCostUSD: 5, MedianPRSecs: &med},
			[]string{"- #1 · PR #101 · $1.00", "- #5 · ard:needs-human · 1d 2h", "Cost per merged PR: $2.50", "opened: 1h 2m"}, []string{"and ", "none"}},
		{"exactly 20", Data{Day: "2026-03-04", Shipped: rows(20)}, []string{"- #20 · PR #120"}, []string{"more"}},
		{"25", Data{Day: "2026-03-04", Shipped: rows(20), ShippedMore: 5}, []string{"- and 5 more"}, nil},
		{"unsafe reason", Data{Day: "2026-03-04", Waiting: []WaitRow{{Issue: 5, Reason: "Bad Title @x"}}}, []string{"- #5 · ? · 0m"}, []string{"@x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Render(tc.d)
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in:\n%s", w, got)
				}
			}
			for _, n := range tc.not {
				if strings.Contains(got, n) {
					t.Errorf("unexpected %q in:\n%s", n, got)
				}
			}
		})
	}
}

func TestEscalatedCounter(t *testing.T) {
	gate := func(issue int, reason string) state.Event {
		return state.Event{Kind: state.EventGate, Issue: issue, At: noon.Add(-time.Hour), Data: []byte(`{"verdict":"human","reason":"` + reason + `"}`)}
	}
	hold := []string{"ard:needs-human"}
	now := noon
	l, st, fx, rd := setup(&now)
	rd.issues = []github.Issue{
		{Number: 2, Labels: hold}, {Number: 3, Labels: hold}, {Number: 4, Labels: hold},
		{Number: 5},               // released: label gone
		{Number: 6, Labels: hold}, // escalated, later started: not counted
		{Number: 7, Labels: hold}, // held for another reason
	}
	st.events = []state.Event{
		gate(2, "size"), gate(3, "size"), gate(4, "area"), gate(5, "risk"),
		gate(6, "risk"), gate(6, "start"), gate(7, "no-worker"),
	}
	_ = l.Tick(context.Background(), controllerEnv())
	if b := fx.bodies[0]; !strings.Contains(b, "**Held for a human by triage rules:** size 2, area 1") {
		t.Errorf("body = %s", b)
	}
}
