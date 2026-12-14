package servecmd

import (
	"context"
	"fmt"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/snapshot"
)

const (
	// issuesName is the loop's name; the UI's R key wakes it by this name.
	issuesName = "issues"
	// closedWindow is how far back the loop lists closed issues (#745).
	closedWindow = snapshot.ClosedWindow
)

// issuesTicker owns the command center's issue list: each tick it lists the
// open issues from GitHub and replaces the cache's open set, then lists those
// changed within closedWindow and keeps the closed ones. It only reads, so it
// needs no effect layer, behaves the same under --dry-run and is not gated by
// the kill switch.
type issuesTicker struct {
	reader github.Reader
	cache  *snapshot.IssueCache
	now    func() time.Time
}

func issuesLoop(w *wiring) controller.Loop {
	r := w.Reader
	if c, ok := r.(*cachingReader); ok {
		r = c.Reader // the loop fills the cache itself
	}
	return &issuesTicker{reader: r, cache: w.issues, now: time.Now}
}

func (l *issuesTicker) Name() string { return issuesName }
func (l *issuesTicker) Claims() bool { return false }
func (l *issuesTicker) Interval(cfg *config.Resolved) time.Duration {
	return time.Duration(cfg.Intervals.Issues)
}

func (l *issuesTicker) Tick(ctx context.Context, env controller.Env) error {
	if l.cache == nil || l.reader == nil {
		return nil
	}
	now := l.now()
	open, err := l.reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateOpen})
	if err != nil {
		return fmt.Errorf("list open issues: %w", err)
	}
	all, err := l.reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateAll, Since: now.Add(-closedWindow)})
	if err != nil {
		return fmt.Errorf("list recent issues: %w", err)
	}
	var openC, closedC []snapshot.CachedIssue
	for _, h := range open {
		if !h.IsPR && h.State != github.StateClosed {
			openC = append(openC, cachedIssue(h))
		}
	}
	for _, h := range all {
		if !h.IsPR && h.State == github.StateClosed {
			closedC = append(closedC, cachedIssue(h))
		}
	}
	l.cache.Replace(now, openC)
	l.cache.ReplaceClosed(closedC)
	if env.Log != nil {
		env.Log.Info("issues.refreshed", "open", len(openC), "closed", len(closedC))
	}
	return nil
}
