package mirror

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

const (
	// Overlap is subtracted from the newest updated_at to form the next
	// delta window, so an update that lands late is still seen.
	Overlap = 60 * time.Second
	// ResyncEvery is how often a full listing replaces the mirror.
	ResyncEvery = 30 * time.Minute
	// WaitingEvery is how often the blocked-by edges of open ard:waiting
	// issues are re-read. Removing a link on GitHub does not change the
	// issue's updated_at, so only a timer sees it.
	WaitingEvery = 5 * time.Minute
)

// Reader is what the poller reads from GitHub.
type Reader interface {
	ListIssuesDelta(ctx context.Context, since time.Time, etag string) (github.IssuesDelta, error)
	ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error)
	GetIssue(ctx context.Context, n int) (github.Issue, error)
	BlockedBy(ctx context.Context, n int) ([]github.IssueRef, error)
}

// Poller fills a Mirror: a full resync at start and every ResyncEvery, delta
// polls in between. The edges of waiting issues are re-read every WaitingEvery.
// Poll calls must not overlap (the controller guarantees it).
type Poller struct {
	Reader Reader
	M      *Mirror
	Now    func() time.Time
	Log    *slog.Logger

	mu          sync.Mutex
	w           time.Time // fixed delta window start until a 200 arrives
	etag        string
	lastResync  time.Time
	lastWaiting time.Time
}

func (p *Poller) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Poll runs one poll: a resync when the mirror is not loaded or the last
// resync is old, else a delta. Only a poll that succeeds marks the mirror.
func (p *Poller) Poll(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.M.Loaded() || p.now().Sub(p.lastResync) >= ResyncEvery {
		return p.resync(ctx)
	}
	if err := p.delta(ctx); err != nil {
		return err
	}
	p.refreshWaiting(ctx)
	return nil
}

// refreshWaiting re-reads the blocked-by edges of open waiting issues, at most
// once per WaitingEvery. A failed read keeps the old edges.
func (p *Poller) refreshWaiting(ctx context.Context) {
	if p.now().Sub(p.lastWaiting) < WaitingEvery {
		return
	}
	p.lastWaiting = p.now()
	for _, it := range p.M.Open() {
		if !it.IsPR && hasLabel(it.Labels, labels.Waiting) {
			p.readBlockers(ctx, it.Number)
		}
	}
}

func (p *Poller) delta(ctx context.Context) error {
	d, err := p.Reader.ListIssuesDelta(ctx, p.w, p.etag)
	if err != nil {
		return fmt.Errorf("mirror delta poll: %w", err)
	}
	if d.NotModified {
		p.M.Count(1, 1, 0)
		p.M.MarkPoll(p.now())
		return nil
	}
	p.M.Count(1, 0, 0)
	var fresh []github.Issue
	var maxT time.Time
	var recheck []int
	for _, is := range d.Issues {
		if is.UpdatedAt.After(maxT) {
			maxT = is.UpdatedAt
		}
		old, ok := p.M.Get(is.Number)
		if ok && old.UpdatedAt.Equal(is.UpdatedAt) {
			continue // inside the overlap, unchanged
		}
		fresh = append(fresh, is)
		if !is.IsPR && is.State != github.StateClosed {
			recheck = append(recheck, is.Number)
		}
	}
	p.M.Apply(fresh, p.now())
	for _, n := range recheck {
		p.readBlockers(ctx, n)
	}
	if !maxT.IsZero() {
		p.w = maxT.Add(-Overlap)
	}
	p.etag = d.ETag
	p.M.MarkPoll(p.now())
	return nil
}

func (p *Poller) readBlockers(ctx context.Context, n int) {
	refs, err := p.Reader.BlockedBy(ctx, n)
	if err != nil {
		p.warn("mirror.blocked_by_failed", n, err)
		return
	}
	edges := make([]Edge, 0, len(refs))
	for _, r := range refs {
		edges = append(edges, Edge{Repo: r.Repo, Number: r.Number, State: string(r.State), Reason: string(r.StateReason)})
	}
	p.M.SetBlockers(n, edges)
}

func (p *Poller) warn(msg string, n int, err error) {
	if p.Log != nil {
		p.Log.Warn(msg, "issue", n, "err", err)
	}
}

func (p *Poller) resync(ctx context.Context) error {
	start := p.now()
	open, err := p.Reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateOpen, IncludePRs: true})
	if err != nil {
		return fmt.Errorf("mirror resync: list open: %w", err)
	}
	recent, err := p.Reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateAll, Since: start.Add(-ClosedKeep), IncludePRs: true})
	if err != nil {
		return fmt.Errorf("mirror resync: list recent: %w", err)
	}
	listed := map[int]bool{}
	var all []github.Issue
	for _, l := range [][]github.Issue{open, recent} {
		for _, is := range l {
			if !listed[is.Number] {
				listed[is.Number] = true
				all = append(all, is)
			}
		}
	}
	// Open items the listing no longer has were deleted, transferred or
	// closed outside the window: ask GitHub before dropping them.
	var missing []int
	for _, it := range p.M.Open() {
		if !listed[it.Number] {
			missing = append(missing, it.Number)
		}
	}
	var keep []github.Issue
	for _, n := range missing {
		is, err := p.Reader.GetIssue(ctx, n)
		switch {
		case err == nil:
			keep = append(keep, is)
		case errors.Is(err, github.ErrNotFound) || isTransfer(err):
			// gone: Replace drops it
		default:
			p.warn("mirror.get_issue_failed", n, err)
			if old, ok := p.M.Get(n); ok {
				keep = append(keep, toIssue(old))
			}
		}
	}
	prev := map[int]time.Time{}
	for _, it := range p.M.Open() {
		prev[it.Number] = it.UpdatedAt
	}
	p.M.Replace(append(all, keep...), p.now())
	// Blockers: new or changed issues, and every waiting issue as a backstop.
	for _, it := range p.M.Open() {
		if it.IsPR {
			continue
		}
		t, known := prev[it.Number]
		if !known || !t.Equal(it.UpdatedAt) || hasLabel(it.Labels, labels.Waiting) {
			p.readBlockers(ctx, it.Number)
		}
	}
	p.M.Count(2+int64(len(missing)), 0, 1)
	p.M.MarkLoaded()
	p.lastResync = start
	p.lastWaiting = start
	p.w = start.Add(-Overlap)
	p.etag = ""
	p.M.MarkPoll(p.now())
	return nil
}

func isTransfer(err error) bool {
	var he *github.HTTPError
	return errors.As(err, &he) && he.Status == http.StatusMovedPermanently
}

func hasLabel(ls []string, want string) bool {
	for _, l := range ls {
		if l == want {
			return true
		}
	}
	return false
}

// toIssue converts a kept item back for Replace.
func toIssue(it Item) github.Issue {
	is := github.Issue{
		Number: it.Number, IsPR: it.IsPR, Title: it.Title, Author: it.Author, Body: it.Body,
		State: github.State(it.State), StateReason: github.StateReason(it.StateReason),
		Labels: it.Labels, Assignees: it.Assignees, UpdatedAt: it.UpdatedAt,
	}
	if !it.ClosedAt.IsZero() {
		t := it.ClosedAt
		is.ClosedAt = &t
	}
	return is
}
