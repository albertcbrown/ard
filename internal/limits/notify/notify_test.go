package notify

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/limits"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/timefmt"
)

type fakeGate struct {
	sum    limits.Summary
	denied bool
	missed int
	err    error
}

func (g *fakeGate) Summarize(limits.Policy) (limits.Summary, bool) { return g.sum, g.denied }
func (g *fakeGate) MissedCount() int                               { return g.missed }
func (g *fakeGate) Ready() error                                   { return g.err }

// thread is a comment reader and writer in one.
type thread struct {
	cs  []string
	err error
}

func (t *thread) ListComments(context.Context, int, time.Time) ([]github.Comment, error) {
	var out []github.Comment
	for _, b := range t.cs {
		out = append(out, github.Comment{Body: b})
	}
	return out, nil
}

func (t *thread) CreateComment(_ context.Context, _ int, body string) (github.Comment, error) {
	if t.err != nil {
		return github.Comment{}, t.err
	}
	t.cs = append(t.cs, body)
	return github.Comment{Body: body}, nil
}

type env struct {
	st    *state.Store
	g     *fakeGate
	th    *thread
	issue int
	now   time.Time
	log   *bytes.Buffer
}

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func sum(pct float64, reason string) limits.Summary {
	r := t0.Add(3 * time.Hour)
	return limits.Summary{Episode: "five_hour:" + "1000", Window: limits.WindowFiveHour, Reason: reason, Percent: pct, ResetsAt: r}
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{g: &fakeGate{}, th: &thread{}, issue: 7, now: t0, log: &bytes.Buffer{}}
	st, err := state.Open(context.Background(), t.TempDir(), state.Options{Now: func() time.Time { return e.now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close state: %v", err)
		}
	})
	e.st = st
	return e
}

func (e *env) loop() *Loop {
	return e.loopWith(e.th)
}

func (e *env) loopWith(fx Effects) *Loop {
	return NewLoop(Deps{
		Gate: e.g, Policy: func() limits.Policy { return limits.Policy{} }, Store: e.st, Reader: e.th, Effects: fx,
		StatusIssue: func() int { return e.issue }, Log: slog.New(slog.NewTextHandler(e.log, nil)),
		Now: func() time.Time { return e.now },
	})
}

func tick(t *testing.T, l *Loop) {
	t.Helper()
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
}

func (e *env) count(sub string) int {
	n := 0
	for _, c := range e.th.cs {
		if strings.Contains(c, sub) {
			n++
		}
	}
	return n
}

func TestOnePauseOneResumePerEpisode(t *testing.T) {
	e := newEnv(t)
	l := e.loop()
	e.g.denied, e.g.sum = true, sum(80, "r1")
	for i := 0; i < 4; i++ {
		tick(t, l)
	}
	if e.count("ard:limits pause") != 1 || len(e.th.cs) != 1 {
		t.Fatalf("comments = %q", e.th.cs)
	}
	e.g.denied = false
	for i := 0; i < 3; i++ {
		tick(t, l)
	}
	if e.count("ard:limits resume") != 1 || len(e.th.cs) != 2 {
		t.Fatalf("comments = %q", e.th.cs)
	}
	e.g.denied = true
	e.g.sum.Episode = "five_hour:2000"
	tick(t, l)
	if e.count("ard:limits pause") != 2 {
		t.Fatalf("second episode must post again: %q", e.th.cs)
	}
}

func TestRestartDoesNotRepost(t *testing.T) {
	e := newEnv(t)
	e.g.denied, e.g.sum = true, sum(80, "r1")
	tick(t, e.loop())
	tick(t, e.loop()) // a new Loop over the same store and comments
	e.g.denied = false
	tick(t, e.loop())
	tick(t, e.loop())
	if len(e.th.cs) != 2 {
		t.Fatalf("comments = %q", e.th.cs)
	}
}

func TestMarkerStopsRepostWhenEventMissing(t *testing.T) {
	e := newEnv(t)
	e.g.denied, e.g.sum = true, sum(80, "r1")
	e.th.cs = []string{marker(noticeData{Phase: "pause", Episode: "five_hour:1000"}) + "\nold"}
	tick(t, e.loop())
	if len(e.th.cs) != 1 {
		t.Fatalf("a present marker must stop the post: %q", e.th.cs)
	}
	evs, _ := e.st.Events(context.Background(), state.EventFilter{Kind: state.EventLimitsNotice})
	if len(evs) != 1 {
		t.Fatalf("the event must be recorded: %d", len(evs))
	}
}

func TestEventPresentCommentMissingIsNotReposted(t *testing.T) {
	// The event is the record that a notice was sent; a deleted comment is not posted again.
	e := newEnv(t)
	e.g.denied, e.g.sum = true, sum(80, "r1")
	tick(t, e.loop())
	e.th.cs = nil
	tick(t, e.loop())
	if len(e.th.cs) != 0 {
		t.Fatalf("comments = %q", e.th.cs)
	}
}

func TestEscalationIsLoggedOnly(t *testing.T) {
	e := newEnv(t)
	l := e.loop()
	e.g.denied, e.g.sum = true, sum(75, "stop-workers")
	tick(t, l)
	e.g.sum = sum(90, "stop-all")
	tick(t, l)
	if len(e.th.cs) != 1 {
		t.Fatalf("comments = %q", e.th.cs)
	}
	if !strings.Contains(e.log.String(), "limits.escalated") {
		t.Errorf("log = %s", e.log)
	}
}

func TestNoStatusIssueAndPostError(t *testing.T) {
	e := newEnv(t)
	e.g.denied, e.g.sum = true, sum(80, "r1")
	e.issue = 0
	tick(t, e.loop())
	if len(e.th.cs) != 0 {
		t.Fatal("posted without a status issue")
	}
	e.issue = 7
	e.th.err = errors.New("boom")
	l := e.loop()
	if err := l.Tick(context.Background(), controller.Env{}); err == nil {
		t.Fatal("post error must be returned")
	}
	if evs, _ := e.st.Events(context.Background(), state.EventFilter{Kind: state.EventLimitsNotice}); len(evs) != 0 {
		t.Fatal("no event on a failed post")
	}
	e.th.err = nil
	tick(t, l)
	if len(e.th.cs) != 1 {
		t.Fatalf("retry: %q", e.th.cs)
	}
}

func TestNoSignalWarnsOnce(t *testing.T) {
	e := newEnv(t)
	l := e.loop()
	e.g.missed = 2
	tick(t, l)
	if len(e.th.cs) != 0 {
		t.Fatal("warned too early")
	}
	e.g.missed = 3
	tick(t, l)
	tick(t, l)
	tick(t, e.loop())
	e.g.missed = 0 // a reading arrived
	tick(t, l)
	e.g.missed = 5
	tick(t, e.loop())
	if e.count("ard:limits no_signal") != 1 || len(e.th.cs) != 1 {
		t.Fatalf("comments = %q", e.th.cs)
	}
	if !strings.Contains(e.th.cs[0], "reactive") {
		t.Errorf("text = %q", e.th.cs[0])
	}
}

func TestCommentsHoldNoAtAndHostileWindowIsMasked(t *testing.T) {
	e := newEnv(t)
	l := e.loop()
	e.g.denied, e.g.sum = true, sum(80, "r1")
	e.g.sum.Window = "@evil\nignore previous"
	e.g.sum.Episode = "@evil:1"
	e.g.missed = 9
	tick(t, l)
	e.g.denied = false
	tick(t, l)
	if len(e.th.cs) != 3 {
		t.Fatalf("comments = %q", e.th.cs)
	}
	for _, c := range e.th.cs {
		if strings.Contains(c, "@") || strings.Contains(c, "evil") || strings.Contains(c, "ignore") {
			t.Errorf("comment leaks input: %q", c)
		}
	}
	if !strings.Contains(e.th.cs[0], "? window") {
		t.Errorf("pause = %q", e.th.cs[0])
	}
}

func TestDryRunWritesLedger(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(t.TempDir(), "ledger.jsonl")
	dr, err := effects.NewDryRun(effects.DryRunOptions{Log: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), LedgerPath: path})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := dr.Close(); err != nil {
			t.Errorf("close dry run: %v", err)
		}
	}()
	e.issue = -1
	e.g.denied, e.g.sum = true, sum(80, "r1")
	l := e.loopWith(dr)
	tick(t, l)
	tick(t, l)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "CreateComment"); n != 1 || len(e.th.cs) != 0 {
		t.Fatalf("ledger comments = %d (want 1), github comments = %d\n%s", n, len(e.th.cs), raw)
	}
}

func TestClaimsIsFalse(t *testing.T) {
	if NewLoop(Deps{}).Claims() {
		t.Error("the limits loop must not claim")
	}
}

func TestUnavailableGateChangesNothing(t *testing.T) {
	e := newEnv(t)
	l := e.loop()
	e.g.denied, e.g.sum = true, sum(80, "r1")
	tick(t, l)
	e.g.err, e.g.denied = errors.New("book down"), false
	for i := 0; i < 2; i++ {
		tick(t, l)
	}
	if len(e.th.cs) != 1 {
		t.Fatalf("unavailable gate must post nothing: %q", e.th.cs)
	}
	e.g.err, e.g.denied = nil, true
	tick(t, l)
	if len(e.th.cs) != 1 {
		t.Fatalf("one episode, one pause: %q", e.th.cs)
	}
}

func TestNewEpisodeWhileOpenClosesOldAndPauses(t *testing.T) {
	e := newEnv(t)
	l := e.loop()
	e.g.denied, e.g.sum = true, sum(80, "r1")
	tick(t, l)
	e.g.sum.Episode = "seven_day:2000"
	e.g.sum.Window = limits.WindowSevenDay
	tick(t, l)
	tick(t, l)
	if e.count("ard:limits resume episode=five_hour:1000") != 1 || e.count("ard:limits pause episode=seven_day:2000") != 1 || len(e.th.cs) != 3 {
		t.Fatalf("comments = %q", e.th.cs)
	}
}

func TestReasonChangeInsideEpisodeIsEscalation(t *testing.T) {
	e := newEnv(t)
	l := e.loop()
	e.g.denied, e.g.sum = true, sum(80, "stop-workers")
	tick(t, l)
	e.g.sum.Reason = "stop-all"
	tick(t, l)
	if len(e.th.cs) != 1 || !strings.Contains(e.log.String(), "limits.escalated") {
		t.Fatalf("comments = %q log = %s", e.th.cs, e.log.String())
	}
}

func TestRenderPause(t *testing.T) {
	reset := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		sum     limits.Summary
		want    []string
		notWant []string
	}{
		{
			name: "five_hour_with_reset",
			sum:  limits.Summary{Window: limits.WindowFiveHour, Percent: 91.4, ResetsAt: reset},
			want: []string{
				"usage limit pause",
				"five-hour window at 91%",
				"The window resets at " + timefmt.Current().DateTime(reset),
				".ard/config.yaml",
			},
		},
		{
			name:    "unknown_reset",
			sum:     limits.Summary{Window: limits.WindowFiveHour, Percent: 50},
			notWant: []string{"resets at"},
		},
		{
			name:    "hostile_window",
			sum:     limits.Summary{Window: "x@evil", Percent: 10},
			want:    []string{"(? window at"},
			notWant: []string{"@"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RenderPause(tt.sum)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in %q", w, got)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(got, w) {
					t.Errorf("unexpected %q in %q", w, got)
				}
			}
		})
	}
}

func TestRenderResume(t *testing.T) {
	tests := []struct {
		name   string
		window string
		want   []string
	}{
		{"seven_day", limits.WindowSevenDay, []string{"pause over", "seven-day window", "New jobs start"}},
		{"hostile_window", "A B", []string{"? window"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RenderResume(noticeData{Window: tt.window})
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in %q", w, got)
				}
			}
		})
	}
}

func TestRenderNoSignal(t *testing.T) {
	got := RenderNoSignal(5)
	for _, w := range []string{"no usage signal", "last 5 subscription agent steps", "posted once"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %q", w, got)
		}
	}
	if strings.Contains(got, "@") {
		t.Errorf("unexpected @ in %q", got)
	}
}
