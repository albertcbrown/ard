package servecmd

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// listReader answers ListIssues from open and recent and records the options.
type listReader struct {
	github.Reader
	open, recent []github.Issue
	err          error
	calls        []github.ListIssuesOpts
}

func (r *listReader) ListIssues(_ context.Context, o github.ListIssuesOpts) ([]github.Issue, error) {
	r.calls = append(r.calls, o)
	if r.err != nil {
		return nil, r.err
	}
	if o.State == github.StateAll {
		return r.recent, nil
	}
	return r.open, nil
}

func newIssuesTicker(r github.Reader, now time.Time) (*issuesTicker, *snapshot.IssueCache) {
	c := snapshot.NewIssueCache()
	return &issuesTicker{reader: r, cache: c, now: func() time.Time { return now }}, c
}

func numbers(is []snapshot.CachedIssue) []int {
	var out []int
	for _, i := range is {
		out = append(out, i.Number)
	}
	return out
}

func TestIssuesLoopReplacesOpenSet(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	r := &listReader{open: []github.Issue{
		{Number: 1, State: github.StateOpen, Labels: []string{"ard:hold", "bug"}},
		{Number: 2, State: github.StateOpen},
		{Number: 3, State: github.StateOpen},
		{Number: 4, State: github.StateOpen, IsPR: true},
	}}
	l, cache := newIssuesTicker(r, now)
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	got, asOf := cache.View(now)
	if len(got) != 3 || !asOf.Equal(now) || len(got[0].Labels) != 1 {
		t.Fatalf("cache = %+v as of %v", got, asOf)
	}
	r.open = r.open[:1:1]
	r.open = append(r.open, github.Issue{Number: 3, State: github.StateOpen})
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	got, _ = cache.View(now)
	if n := numbers(got); len(n) != 2 || n[0] != 1 || n[1] != 3 {
		t.Fatalf("after the second tick: %v, want [1 3]", n)
	}
}

func TestIssuesLoopClosedWindow(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	r := &listReader{recent: []github.Issue{
		{Number: 1, State: github.StateClosed},
		{Number: 2, State: github.StateOpen},
		{Number: 3, State: github.StateClosed, IsPR: true},
	}}
	for i := 10; i < 10+snapshot.IssueCacheCap+20; i++ {
		r.recent = append(r.recent, github.Issue{Number: i, State: github.StateClosed})
	}
	l, cache := newIssuesTicker(r, now)
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	var since time.Time
	for _, c := range r.calls {
		if c.State == github.StateAll {
			since = c.Since
		}
	}
	if !since.Equal(now.Add(-7 * 24 * time.Hour)) {
		t.Errorf("Since = %v, want now-7d", since)
	}
	closed := cache.Closed()
	if len(closed) != snapshot.IssueCacheCap {
		t.Fatalf("closed = %d, want the cap %d", len(closed), snapshot.IssueCacheCap)
	}
	for _, c := range closed {
		if c.Number < 3 {
			t.Errorf("closed holds #%d: PRs and open issues must not be there, and the lowest numbers go first", c.Number)
		}
	}
}

func TestIssuesLoopListErrorKeepsCache(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	r := &listReader{open: []github.Issue{{Number: 1, State: github.StateOpen}}}
	l, cache := newIssuesTicker(r, now)
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	r.err = errors.New("boom")
	if err := l.Tick(context.Background(), controller.Env{}); err == nil {
		t.Fatal("no error")
	}
	if got, _ := cache.View(now); len(got) != 1 {
		t.Errorf("cache = %+v, want the old one", got)
	}
}

func TestIssuesLoopClaimsFalseAndInterval(t *testing.T) {
	l, _ := newIssuesTicker(&listReader{}, time.Now())
	if l.Claims() || l.Name() != "issues" {
		t.Errorf("Claims = %v, Name = %q", l.Claims(), l.Name())
	}
	cfg := &config.Resolved{}
	cfg.Intervals.Issues = config.Duration(7 * time.Minute)
	if l.Interval(cfg) != 7*time.Minute {
		t.Errorf("Interval = %v", l.Interval(cfg))
	}
}

// noWrites stands in for the effect layer (live or dry-run): any write would
// call the nil embedded Effects and panic, failing the test.
type noWrites struct {
	effects.Effects
}

type alwaysPaused struct{}

func (alwaysPaused) Check(context.Context, *config.Resolved) controller.PauseState {
	return controller.PauseState{Paused: true, Reason: controller.ReasonPauseFile}
}

// TestIssuesLoopIgnoresPausedAndDryRun runs the loop as serve wires it under
// a controller that is always paused: it still lists, and it writes nothing
// through the effect layer, so --dry-run changes nothing for it.
func TestIssuesLoopIgnoresPausedAndDryRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &listReader{open: []github.Issue{{Number: 7, State: github.StateOpen}}}
		cache := snapshot.NewIssueCache()
		loop := issuesLoop(&wiring{Reader: r, Effects: noWrites{}, issues: cache})
		cfg := &config.Resolved{}
		cfg.Intervals.Issues = config.Duration(time.Minute)
		c, err := controller.New(controller.Deps{
			Log:    slog.New(slog.DiscardHandler),
			Config: func(context.Context) (*config.Resolved, error) { return cfg, nil },
			Pause:  alwaysPaused{},
			Rand:   func() float64 { return 0.5 },
		}, loop)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- c.Run(ctx) }()
		time.Sleep(3 * time.Minute)
		cancel()
		if err := <-done; err != nil {
			t.Fatalf("Run: %v", err)
		}
		if len(r.calls) == 0 {
			t.Fatal("the issues loop did not list while paused")
		}
		if got, _ := cache.View(time.Now()); len(got) != 1 || got[0].Number != 7 {
			t.Errorf("cache = %+v, want #7", got)
		}
	})
}

func TestCachedIssueKeepsCloseFields(t *testing.T) {
	at := time.Date(2026, 3, 10, 1, 2, 3, 0, time.UTC)
	c := cachedIssue(github.Issue{Number: 4, StateReason: github.ReasonCompleted, ClosedAt: &at})
	if !c.ClosedAt.Equal(at) || c.StateReason != "completed" {
		t.Errorf("cached = %+v", c)
	}
	if o := cachedIssue(github.Issue{Number: 5}); !o.ClosedAt.IsZero() || o.StateReason != "" {
		t.Errorf("open = %+v", o)
	}
}

func TestIssuesTickKeepsAuthorWithoutExtraCalls(t *testing.T) {
	now := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	at := now.Add(-time.Hour)
	r := &listReader{
		open:   []github.Issue{{Number: 1, Title: "o", Author: "alice", State: github.StateOpen}},
		recent: []github.Issue{{Number: 1, Title: "o", Author: "alice", State: github.StateOpen}, {Number: 2, Title: "c", Author: "bob", State: github.StateClosed, StateReason: github.ReasonCompleted, ClosedAt: &at}},
	}
	l, cache := newIssuesTicker(r, now)
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	open, _ := cache.View(now)
	if len(open) != 1 || open[0].Author != "alice" {
		t.Errorf("open = %+v", open)
	}
	if cl := cache.Closed(); len(cl) != 1 || cl[0].Author != "bob" {
		t.Errorf("closed = %+v", cl)
	}
	if len(r.calls) != 2 {
		t.Errorf("ListIssues calls = %d, want the same 2 as before", len(r.calls))
	}
}
