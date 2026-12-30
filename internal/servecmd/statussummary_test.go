package servecmd

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/costblock"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/state/scannerdb"
	"github.com/albertcbrown/ard/internal/statussummary"
)

type fakeBodyFx struct {
	g     *fake.Fake
	calls int
}

func (f *fakeBodyFx) UpdateIssueBody(ctx context.Context, n int, body string) error {
	f.calls++
	return f.g.UpdateIssue(ctx, n, github.IssueUpdate{Body: &body})
}

type summaryEnv struct {
	g   *fake.Fake
	fx  *fakeBodyFx
	l   *summaryLoop
	now time.Time
	n   int
	s   snapshot.Snapshot
}

func newSummaryEnv(t *testing.T, body string) *summaryEnv {
	t.Helper()
	e := &summaryEnv{g: fake.New(), now: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)}
	e.n = e.g.SeedIssue(github.Issue{Title: "status", Body: body, State: github.StateOpen})
	e.fx = &fakeBodyFx{g: e.g}
	e.l = &summaryLoop{
		snap:        func(context.Context) (snapshot.Snapshot, bool) { return e.s, true },
		reader:      e.g,
		fx:          e.fx,
		locks:       &costblock.Locks{},
		statusIssue: func() int { return e.n },
		version:     "v1", started: e.now.Add(-time.Hour),
		now: func() time.Time { return e.now },
	}
	e.s.Pool = snapshot.PoolView{Used: 1, Max: 4}
	return e
}

func (e *summaryEnv) tick(t *testing.T) {
	t.Helper()
	if err := e.l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
}

func (e *summaryEnv) body(t *testing.T) string {
	t.Helper()
	is, err := e.g.GetIssue(context.Background(), e.n)
	if err != nil {
		t.Fatal(err)
	}
	return is.Body
}

func TestSummaryCreate(t *testing.T) {
	e := newSummaryEnv(t, "note about ard:pause")
	e.tick(t)
	b := e.body(t)
	if !strings.HasPrefix(b, "note about ard:pause\n\n"+statussummary.Begin) || !strings.Contains(b, "Job slots: 1/4") {
		t.Errorf("body:\n%s", b)
	}
	if e.fx.calls != 1 {
		t.Errorf("writes = %d", e.fx.calls)
	}
}

func TestSummaryUpdateKeepsHandEdits(t *testing.T) {
	e := newSummaryEnv(t, "top")
	e.tick(t)
	e.g.SeedIssue(github.Issue{}) // unrelated issue
	edited := "TOP EDIT\n" + e.body(t) + "\nBOTTOM EDIT"
	if err := e.g.UpdateIssue(context.Background(), e.n, github.IssueUpdate{Body: &edited}); err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(5 * time.Minute)
	e.s.Pool.Used = 3
	e.tick(t)
	b := e.body(t)
	if !strings.HasPrefix(b, "TOP EDIT\n") || !strings.HasSuffix(b, "\nBOTTOM EDIT") || !strings.Contains(b, "3/4 in use") || strings.Contains(b, "1/4") {
		t.Errorf("body:\n%s", b)
	}
	if e.fx.calls != 2 {
		t.Errorf("writes = %d", e.fx.calls)
	}
}

func TestSummaryNoopUnchanged(t *testing.T) {
	e := newSummaryEnv(t, "")
	e.tick(t)
	e.now = e.now.Add(30 * time.Minute)
	e.tick(t)
	if e.fx.calls != 1 {
		t.Errorf("writes = %d, want 1", e.fx.calls)
	}
}

func TestSummaryRateLimit(t *testing.T) {
	e := newSummaryEnv(t, "")
	e.tick(t)
	e.s.Pool.Used = 2
	e.now = e.now.Add(time.Minute)
	e.tick(t)
	if e.fx.calls != 1 {
		t.Fatalf("writes at +1m = %d, want 1", e.fx.calls)
	}
	e.now = e.now.Add(4 * time.Minute)
	e.tick(t)
	if e.fx.calls != 2 || !strings.Contains(e.body(t), "2/4 in use") {
		t.Fatalf("writes at +5m = %d", e.fx.calls)
	}
}

func TestSummaryDryRun(t *testing.T) {
	e := newSummaryEnv(t, "orig")
	ledger := filepath.Join(t.TempDir(), "ledger.jsonl")
	dr, err := effects.NewDryRun(effects.DryRunOptions{LedgerPath: ledger})
	if err != nil {
		t.Fatal(err)
	}
	e.l.fx = dr
	e.tick(t)
	if err := dr.Close(); err != nil {
		t.Fatal(err)
	}
	if b := e.body(t); b != "orig" {
		t.Errorf("body edited under dry-run: %q", b)
	}
	data, err := os.ReadFile(ledger)
	if err != nil || strings.Count(string(data), "UpdateIssue") != 1 {
		t.Errorf("ledger = %q, err %v", data, err)
	}
}

func TestSummaryClosedCounts(t *testing.T) {
	e := newSummaryEnv(t, "")
	in, old := e.now.Add(-time.Hour), e.now.Add(-48*time.Hour)
	e.g.SeedIssue(github.Issue{Title: "a", State: github.StateClosed, ClosedAt: &in})
	e.g.SeedIssue(github.Issue{Title: "b", State: github.StateClosed, ClosedAt: &in})
	e.g.SeedIssue(github.Issue{Title: "c", State: github.StateClosed, ClosedAt: &old})
	e.g.SeedPR(github.PullRequest{Title: "p", State: github.StateClosed})
	e.tick(t)
	if b := e.body(t); !strings.Contains(b, "Closed in the last 24 hours: 2 issues, 0 PRs") {
		t.Errorf("body:\n%s", b)
	}
}

func TestSummarySkipsUnknownIssue(t *testing.T) {
	e := newSummaryEnv(t, "x")
	for _, n := range []int{0, -3} {
		e.l.statusIssue = func() int { return n }
		e.tick(t)
	}
	if e.fx.calls != 0 || e.body(t) != "x" {
		t.Errorf("wrote for unknown issue")
	}
}

func TestSummaryWriteFailureRetries(t *testing.T) {
	e := newSummaryEnv(t, "")
	e.g.FailNext("UpdateIssue", errors.New("boom"))
	e.tick(t)
	if strings.Contains(e.body(t), statussummary.Begin) {
		t.Fatal("body written despite failure")
	}
	e.now = e.now.Add(time.Minute) // a failure does not start the rate limit
	e.tick(t)
	if !strings.Contains(e.body(t), statussummary.Begin) {
		t.Error("not retried")
	}
}

func TestSummaryFacts(t *testing.T) {
	e := newSummaryEnv(t, "")
	end := e.now.Add(-time.Minute)
	e.s.Ticks = []snapshot.TickView{
		{Loop: "triage", End: end, NextAt: e.now},
		{Loop: "merger", End: end.Add(-time.Minute), Err: "x"},
		{Loop: "workers", End: end.Add(-time.Minute)},
	}
	e.s.Pause = []snapshot.PauseView{{Loop: "workers", Reason: controller.ReasonLabel}}
	e.s.Running = []snapshot.RunningJob{{Stage: "worker"}, {Stage: "worker"}}
	e.s.Scanners = []snapshot.ScannerView{{Name: "lint", Failing: 3}, {Name: "ok", Failing: 1}}
	e.s.Idle = snapshot.Idle{Code: snapshot.IdlePaused, Source: string(controller.ReasonPauseFile)}
	e.tick(t)
	b := e.body(t)
	for _, w := range []string{"Paused: yes, pause file", "| merger | 2026-12-21 09:58 UTC | error |", "| workers | 2026-12-21 09:58 UTC | skipped: paused |", "lint (3 in a row)", "(worker 2)", "Last checkpoint 2026-12-21 09:59 UTC"} {
		if !strings.Contains(b, w) {
			t.Errorf("missing %q in:\n%s", w, b)
		}
	}
	if strings.Contains(b, "ok (1") {
		t.Error("scanner below threshold listed")
	}
}

func TestSummaryNoopWithClosedCounts(t *testing.T) {
	e := newSummaryEnv(t, "")
	in := e.now.Add(-time.Hour)
	e.g.SeedIssue(github.Issue{Title: "a", State: github.StateClosed, ClosedAt: &in})
	e.tick(t)
	e.now = e.now.Add(6 * time.Minute)
	e.tick(t)
	e.now = e.now.Add(6 * time.Minute)
	e.tick(t)
	if e.fx.calls != 1 {
		t.Errorf("writes = %d, want 1", e.fx.calls)
	}
}

type countHandler struct {
	slog.Handler
	skipped int
}

func (h *countHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Message == "status.summary_skipped" {
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == "reason" && a.Value.String() == "no_snapshot" {
				h.skipped++
			}
			return true
		})
	}
	return nil
}

func TestSummaryLoopNilSnapshotSkips(t *testing.T) {
	e := newSummaryEnv(t, "")
	h := &countHandler{Handler: slog.NewTextHandler(io.Discard, nil)}
	e.l.log = slog.New(h)
	e.l.snap = func(context.Context) (snapshot.Snapshot, bool) { return snapshot.Snapshot{}, false }
	e.tick(t)
	e.tick(t)
	if e.fx.calls != 0 {
		t.Errorf("writes = %d, want 0", e.fx.calls)
	}
	if h.skipped != 1 {
		t.Errorf("skip log lines = %d, want 1", h.skipped)
	}
}

type bodyEffects struct {
	effects.Effects
	fx *fakeBodyFx
}

func (b bodyEffects) UpdateIssueBody(ctx context.Context, n int, body string) error {
	return b.fx.UpdateIssueBody(ctx, n, body)
}

// The wiring order serve uses: loops are built first, w.snap is set later.
func TestSummaryLoopWiringOrder(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	home, _ := os.UserHomeDir()
	g := fake.New()
	n := g.SeedIssue(github.Issue{Title: "status", Body: "top", State: github.StateOpen})
	fx := &fakeBodyFx{g: g}
	w := &wiring{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Repo: github.Repo{Owner: "o", Name: "r"},
		Root: t.TempDir(), Home: home, Scanners: scannerdb.NewRegistry(t.TempDir(), scannerdb.Options{}),
		Reader: g, Effects: bodyEffects{fx: fx},
	}
	defer func() { _ = w.Scanners.Close() }()
	w.statusIssue.Store(int64(n))
	var l controller.Loop
	for _, c := range registerLoops(w) {
		if c.Name() == summaryName {
			l = c
		}
	}
	if l == nil {
		t.Fatal("no summary loop")
	}
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	if fx.calls != 0 {
		t.Fatalf("wrote before the taker was set")
	}
	w.snap = snapshot.New(snapshot.Sources{})
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	is, _ := g.GetIssue(context.Background(), n)
	if !strings.Contains(is.Body, statussummary.Begin) {
		t.Errorf("body lacks the summary:\n%s", is.Body)
	}
}
