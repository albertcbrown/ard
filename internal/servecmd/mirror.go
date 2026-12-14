package servecmd

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/prgate"
)

// mirrorName is the loop's name; the UI's R key wakes it by this name.
const mirrorName = "mirror"

// mirrorFloor is the fastest the mirror loop may poll (below the 1m floor of
// the other loops).
const mirrorFloor = 5 * time.Second

// mirrorTicker runs the mirror poller. It only reads, so it needs no effect
// layer, behaves the same under --dry-run and is not gated by the kill
// switch or pause. Like every loop it runs only in the leader process.
type mirrorTicker struct {
	poller *mirror.Poller
	pr     *mirror.PRPoller
}

func mirrorLoop(w *wiring) controller.Loop {
	return &mirrorTicker{
		poller: &mirror.Poller{Reader: w.Reader, M: w.mirror, Now: time.Now, Log: w.Log},
		pr: &mirror.PRPoller{Reader: w.Reader, M: w.mirror, Now: time.Now, Log: w.Log,
			Check: newPRChecker(w.Reader, time.Now), Want: wantPRDetail},
	}
}

// wantPRDetail selects the PRs whose reviews and checks the mirror reads:
// ard's own worker PRs and any PR in a reviewer or merger state.
func wantPRDetail(it mirror.Item) bool {
	if _, _, ok := prgate.ParseWorkerBranch(it.HeadRef); ok {
		return true
	}
	for _, l := range it.Labels {
		if p, ok := labels.Parse(l); ok && p.Kind == labels.KindRole && p.Stage == labels.StageReview {
			return true
		}
	}
	return false
}

// checkReader is what the PR checker reads from GitHub.
type checkReader interface {
	RequiredChecks(ctx context.Context, branch string) (github.RequiredChecksResult, error)
	ListCheckRuns(ctx context.Context, sha string) ([]github.CheckRun, error)
	ListCommitStatuses(ctx context.Context, sha string) ([]github.CommitStatus, error)
	AppID(ctx context.Context, slug string) (int64, error)
}

// requiredTTL is how long the required-check rules are reused.
const requiredTTL = 5 * time.Minute

// newPRChecker judges a commit's checks with the merger's rule (graceOver
// true, as prwatch does). The required-check rules and App ids are cached.
func newPRChecker(r checkReader, now func() time.Time) mirror.PRChecker {
	var (
		mu       sync.Mutex
		required []github.RequiredCheck
		readAt   time.Time
		apps     = map[string]int64{}
	)
	rules := func(ctx context.Context) ([]github.RequiredCheck, error) {
		mu.Lock()
		defer mu.Unlock()
		if !readAt.IsZero() && now().Sub(readAt) < requiredTTL {
			return required, nil
		}
		res, err := r.RequiredChecks(ctx, "main")
		if err != nil {
			return nil, fmt.Errorf("read required checks: %w", err)
		}
		required, readAt = res.Checks, now()
		return required, nil
	}
	lookup := func(ctx context.Context, slug string) (int64, error) {
		mu.Lock()
		id, ok := apps[slug]
		mu.Unlock()
		if ok {
			return id, nil
		}
		id, err := r.AppID(ctx, slug)
		if err != nil {
			return 0, err
		}
		mu.Lock()
		apps[slug] = id
		mu.Unlock()
		return id, nil
	}
	return func(ctx context.Context, sha string) (string, []string, error) {
		req, err := rules(ctx)
		if err != nil {
			return "", nil, err
		}
		runs, err := r.ListCheckRuns(ctx, sha)
		if err != nil {
			return "", nil, fmt.Errorf("check runs: %w", err)
		}
		statuses, err := r.ListCommitStatuses(ctx, sha)
		if err != nil {
			return "", nil, fmt.Errorf("commit statuses: %w", err)
		}
		req = append([]github.RequiredCheck(nil), req...)
		if err := prgate.ResolveApps(ctx, req, statuses, lookup); err != nil {
			return "", nil, err
		}
		st, names := prgate.EvalChecks(req, runs, statuses, true)
		return st.String(), names, nil
	}
}

func (l *mirrorTicker) Name() string { return mirrorName }
func (l *mirrorTicker) Claims() bool { return false }
func (l *mirrorTicker) Interval(cfg *config.Resolved) time.Duration {
	return time.Duration(cfg.Intervals.Mirror)
}

// MinInterval lowers the scheduler floor to 5s for this loop.
func (l *mirrorTicker) MinInterval() time.Duration { return mirrorFloor }

// NoBackoff keeps the poller retrying every interval after errors: claims
// stay paused until a poll succeeds.
func (l *mirrorTicker) NoBackoff() bool { return true }

func (l *mirrorTicker) Tick(ctx context.Context, env controller.Env) error {
	if l.poller.M == nil || l.poller.Reader == nil {
		return nil
	}
	if err := l.poller.Poll(ctx); err != nil {
		return err
	}
	// The PR step runs after the issue poll marked the mirror fresh, so its
	// failure does not pause claims; it is returned to be logged and retried.
	if l.pr != nil {
		if err := l.pr.Poll(ctx); err != nil {
			return err
		}
	}
	if env.Log != nil {
		c := l.poller.M.Counts()
		env.Log.Debug("mirror.polled", "open", len(l.poller.M.Open()), "rest", c.REST, "not_modified", c.NotModified, "resyncs", c.Resyncs)
	}
	return nil
}
