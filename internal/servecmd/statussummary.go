package servecmd

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/costblock"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/statussummary"
)

const (
	summaryName     = "summary"
	summaryInterval = time.Minute
	summaryEvery    = 5 * time.Minute
	summaryClosedN  = 300
)

// summaryReader is the part of github.Reader the loop uses.
type summaryReader interface {
	GetIssue(ctx context.Context, n int) (github.Issue, error)
	SearchIssues(ctx context.Context, q string, o github.SearchOpts) ([]github.Issue, error)
}

type summaryEffects interface {
	UpdateIssueBody(ctx context.Context, n int, body string) error
}

// summaryLoop keeps the summary section of the status issue body current:
// only when it changed, at most once per summaryEvery. It claims nothing and
// runs while paused.
type summaryLoop struct {
	// snap returns false while no snapshot taker is wired yet.
	snap        func(ctx context.Context) (snapshot.Snapshot, bool)
	reader      summaryReader
	fx          summaryEffects
	locks       *costblock.Locks
	statusIssue func() int
	version     string
	revision    string
	started     time.Time
	log         *slog.Logger
	now         func() time.Time

	mu        sync.Mutex
	lastWrite time.Time
	lastBody  string // the section written, without the refreshed time
	warned    bool   // status.summary_skipped reason=no_snapshot was logged
}

func newSummaryLoop(w *wiring) *summaryLoop {
	now := w.budgetNow
	if now == nil {
		now = time.Now
	}
	return &summaryLoop{
		// Late-bound: serve sets w.snap after registerLoops has run.
		snap: func(ctx context.Context) (snapshot.Snapshot, bool) {
			if w.snap == nil {
				return snapshot.Snapshot{}, false
			}
			return w.snap.Take(ctx), true
		},
		reader: w.Reader, fx: w.Effects, locks: &w.bodyLocks,
		statusIssue: func() int { return int(w.statusIssue.Load()) },
		version:     w.Version, revision: buildRevision(), started: w.Started, log: w.Log, now: now,
	}
}

func (*summaryLoop) Name() string                            { return summaryName }
func (*summaryLoop) Interval(*config.Resolved) time.Duration { return summaryInterval }
func (*summaryLoop) Claims() bool                            { return false }
func (l *summaryLoop) logger() *slog.Logger {
	if l.log != nil {
		return l.log
	}
	return slog.Default()
}

// Tick implements controller.Loop.
func (l *summaryLoop) Tick(ctx context.Context, _ controller.Env) error {
	log := l.logger()
	n := l.statusIssue()
	if n <= 0 {
		log.Info("status.summary_skipped", "issue", n)
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	s, ok := l.snap(ctx)
	if !ok {
		if !l.warned {
			l.warned = true
			log.Warn("status.summary_skipped", "reason", "no_snapshot")
		}
		return nil
	}
	f := l.facts(s)
	cmp := statussummary.Render(f) // refreshed time is zero: not part of the comparison
	if cmp == l.lastBody && !l.lastWrite.IsZero() {
		return nil
	}
	if !l.lastWrite.IsZero() && now.Sub(l.lastWrite) < summaryEvery {
		return nil // the change stays pending
	}
	l.closed(ctx, &f, now) // cmp stays the render without closed counts, as compared above
	f.Refreshed = now
	section := statussummary.Render(f)

	unlock := l.locks.Lock(n)
	defer unlock()
	is, err := l.reader.GetIssue(ctx, n)
	if err != nil {
		log.Warn("status.summary_failed", "issue", n, "err", err)
		return nil
	}
	next := statussummary.Splice(is.Body, section)
	if len([]rune(next)) > costblock.MaxBodyRunes {
		log.Warn("status.summary_failed", "issue", n, "err", "body too large")
		return nil
	}
	if next != is.Body {
		if err := l.fx.UpdateIssueBody(ctx, n, next); err != nil {
			log.Warn("status.summary_failed", "issue", n, "err", err)
			return nil
		}
	}
	l.lastWrite, l.lastBody = now, cmp
	return nil
}

func (l *summaryLoop) facts(s snapshot.Snapshot) statussummary.Facts {
	f := statussummary.Facts{
		Version: l.version, Revision: l.revision, Started: l.started,
		SlotsUsed: s.Pool.Used, SlotsMax: s.Pool.Max, JobsByStage: map[string]int{},
	}
	paused := map[string]bool{}
	for _, p := range s.Pause {
		if p.Reason != controller.ReasonNone {
			paused[p.Loop] = true
		}
	}
	for _, t := range s.Ticks {
		if t.End.After(f.Checkpoint) {
			f.Checkpoint = t.End
		}
		row := statussummary.LoopRow{Name: t.Loop, Last: t.End, Outcome: "ok", Next: t.NextAt}
		switch {
		case paused[t.Loop]:
			row.Outcome = "skipped: paused"
		case t.Err != "":
			row.Outcome = "error"
		}
		f.Loops = append(f.Loops, row)
	}
	for _, r := range s.Running {
		f.JobsByStage[r.Stage]++
	}
	for _, sc := range s.Scanners {
		if sc.Failing >= snapshot.FailingThreshold {
			f.FailingScanners = append(f.FailingScanners, statussummary.ScannerRow{Name: sc.Name, Streak: sc.Failing})
		}
	}
	switch s.Idle.Code {
	case snapshot.IdlePaused:
		f.Paused, f.PauseSource = true, pauseSource(controller.Reason(s.Idle.Source))
	case snapshot.IdleUsageLimited:
		f.Paused, f.PauseSource = true, "usage limit"
	case snapshot.IdleBudget:
		f.Paused, f.PauseSource = true, "budget"
	default:
		for _, w := range s.Pool.Waiting {
			if w.Reason == snapshot.ReasonDisk {
				f.Paused, f.PauseSource = true, "low disk"
			}
		}
	}
	return f
}

func pauseSource(r controller.Reason) string {
	switch r {
	case controller.ReasonPauseFile, controller.ReasonPauseFileUnreadable:
		return "pause file"
	case controller.ReasonLocalConfig:
		return "local paused"
	case controller.ReasonLabel, controller.ReasonUnreadable:
		return "pause label"
	case controller.ReasonConfig, controller.ReasonConfigInvalid:
		return "paused on origin/main"
	}
	return ""
}

// closed counts the issues and PRs closed in the last 24 hours. The search has
// no closed: qualifier in the fake, so it lists the newest updated and filters.
func (l *summaryLoop) closed(ctx context.Context, f *statussummary.Facts, now time.Time) {
	items, err := l.reader.SearchIssues(ctx, "is:closed", github.SearchOpts{Sort: "updated", Order: "desc", Max: summaryClosedN})
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			l.logger().Warn("status.summary_closed_failed", "err", err)
		}
		f.ClosedUnknown = true
		return
	}
	cut := now.Add(-24 * time.Hour)
	in := 0
	for _, it := range items {
		if it.ClosedAt == nil || it.ClosedAt.Before(cut) {
			continue
		}
		in++
		if it.IsPR {
			f.ClosedPRs++
		} else {
			f.ClosedIssues++
		}
	}
	f.ClosedCapped = len(items) >= summaryClosedN && in == len(items)
}
