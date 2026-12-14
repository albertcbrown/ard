package mirror

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/github"
)

// PendingReread is how often the checks of a PR with pending checks are read
// again: a check finishing changes no field of the PR list.
const PendingReread = 60 * time.Second

// PRReader is what the PR poller reads from GitHub.
type PRReader interface {
	ListPRsETag(ctx context.Context, etag string) (github.PRList, error)
	ListReviews(ctx context.Context, n int) ([]github.Review, error)
}

// PRChecker judges the checks of a commit: "green", "red", "pending" or
// "none", and the names still pending or failing.
type PRChecker func(ctx context.Context, sha string) (state string, names []string, err error)

// PRPoller fills the pull request fields of a Mirror from the open-PR list
// (with an ETag). Reviews and checks are read only for PRs Want accepts whose
// head or updated_at changed, and for PRs with pending checks every
// PendingReread. Poll calls must not overlap.
type PRPoller struct {
	Reader PRReader
	Check  PRChecker
	M      *Mirror
	Now    func() time.Time
	Log    *slog.Logger
	// Want selects the PRs whose reviews and checks are read; nil means none.
	Want func(Item) bool

	mu   sync.Mutex
	etag string
}

func (p *PRPoller) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Poll runs one PR poll. It does nothing until the issue mirror is loaded
// (the delta poll owns labels, state and updated_at).
func (p *PRPoller) Poll(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.M.Loaded() {
		return nil
	}
	l, err := p.Reader.ListPRsETag(ctx, p.etag)
	if err != nil {
		return fmt.Errorf("mirror PR poll: %w", err)
	}
	if l.NotModified {
		p.M.Count(1, 1, 0)
	} else {
		p.M.Count(1, 0, 0)
		p.M.ApplyPRs(l.PRs)
		p.etag = l.ETag
	}
	now := p.now()
	for _, it := range p.M.PRs() {
		if p.Want == nil || !p.Want(it) || it.HeadSHA == "" {
			continue
		}
		changed := it.Checks.Head != it.HeadSHA || !it.DetailUpdatedAt.Equal(it.UpdatedAt) || it.Checks.ReadAt.IsZero()
		pending := it.Checks.State == "pending" && now.Sub(it.Checks.ReadAt) >= PendingReread
		if changed || pending {
			p.readDetail(ctx, it, changed, now)
		}
	}
	return nil
}

func (p *PRPoller) readDetail(ctx context.Context, it Item, reviewsToo bool, now time.Time) {
	reviews := it.Reviews
	if reviewsToo {
		rs, err := p.Reader.ListReviews(ctx, it.Number)
		p.M.Count(1, 0, 0)
		if err != nil {
			p.fail(it.Number, err)
			return
		}
		reviews = make([]ReviewSummary, 0, len(rs))
		for _, r := range rs {
			reviews = append(reviews, ReviewSummary{Author: r.Author, State: r.State, CommitSHA: r.CommitSHA})
		}
	}
	if p.Check == nil {
		return
	}
	st, names, err := p.Check(ctx, it.HeadSHA)
	p.M.Count(2, 0, 0) // check runs and commit statuses
	if err != nil {
		p.fail(it.Number, err)
		return
	}
	p.M.SetPRDetail(it.Number, reviews, ChecksSummary{Head: it.HeadSHA, State: st, Pending: names, ReadAt: now})
}

func (p *PRPoller) fail(n int, err error) {
	if p.Log != nil {
		p.Log.Warn("mirror.pr_detail_failed", "pr", n, "err", err)
	}
}
