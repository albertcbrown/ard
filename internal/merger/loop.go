package merger

import (
	"context"
	"errors"
	"fmt"
	"github.com/albertcbrown/ard/internal/mirror"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/reviewfix"
	"github.com/albertcbrown/ard/internal/state"
)

const (
	defaultInterval = 5 * time.Minute
	defaultNoCI     = 2 * time.Minute
	mainRef         = "refs/ard/merge/main"
)

// Mirror is the mirror's item read. The PR list itself stays live until the
// mirror holds head and base refs (part 6).
type Mirror interface {
	Get(n int) (mirror.Item, bool)
}

// Reader is the part of github.Reader the loop uses.
type Reader interface {
	Identity(ctx context.Context) (github.Identity, error)
	ListPRs(ctx context.Context, o github.ListPRsOpts) ([]github.PullRequest, error)
	GetPR(ctx context.Context, n int) (github.PullRequest, error)
	GetIssue(ctx context.Context, n int) (github.Issue, error)
	ListComments(ctx context.Context, n int, since time.Time) ([]github.Comment, error)
	ListReviews(ctx context.Context, n int) ([]github.Review, error)
	GetPermission(ctx context.Context, login string) (github.Permission, error)
	RequiredChecks(ctx context.Context, branch string) (github.RequiredChecksResult, error)
	ListCheckRuns(ctx context.Context, sha string) ([]github.CheckRun, error)
	AppID(ctx context.Context, slug string) (int64, error)
	ListCommitStatuses(ctx context.Context, sha string) ([]github.CommitStatus, error)
}

// Effects is the part of effects.Effects the loop uses.
type Effects interface {
	AddLabels(ctx context.Context, n int, labels ...string) error
	RemoveLabel(ctx context.Context, n int, label string) error
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
	UpdateBranch(ctx context.Context, n int, expectedHeadSHA string) error
	MergePR(ctx context.Context, n int, in github.MergeInput) (github.MergeResult, error)
	DeleteBranch(ctx context.Context, branch string) error
	DryRun() bool
}

// Store is the part of *state.Store the loop uses.
type Store interface {
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
	RunningJobs(ctx context.Context) ([]state.Job, error)
	AppendEvent(ctx context.Context, e state.Event) error
	Events(ctx context.Context, f state.EventFilter) ([]state.Event, error)
}

// Git is the read side of *gitx.Git, run against the controller's clone only.
// It has no Commit or Push: only internal/effects may call those.
type Git interface {
	FetchRef(ctx context.Context, repoDir, url, refspec string, token gitx.TokenFunc) error
	RevParse(ctx context.Context, dir, ref string) (string, error)
	MergeBaseAll(ctx context.Context, repoDir, a, b string) ([]string, error)
	MergeBase(ctx context.Context, repoDir, a, b string) (string, error)
	Parents(ctx context.Context, repoDir, rev string) ([]string, error)
	PatchID(ctx context.Context, repoDir, from, to, path string) (string, error)
	MergeTreeEqual(ctx context.Context, repoDir, merge string) (bool, error)
	CodeChanged(ctx context.Context, repoDir, from, to string, exclude ...string) ([]string, error)
}

// Rounds starts a review fix round; *reviewfix.Loop implements it. A nil
// Deps.Rounds keeps a conflict going straight to needs-human.
type Rounds interface {
	RequestRound(ctx context.Context, r reviewfix.Request) (bool, error)
}

// Deps are the loop's collaborators.
type Deps struct {
	Mirror  Mirror
	Reader  Reader
	Effects Effects
	Store   Store
	Git     Git
	Rounds  Rounds // optional: nil means no conflict rounds

	RepoDir   string // absolute path of the controller's clone
	RemoteURL string
	Token     gitx.TokenFunc
	// NoCIGrace is how long a head must have been known before "no check
	// runs" counts as green; default 2 minutes.
	NoCIGrace time.Duration
	Now       func() time.Time
	Log       *slog.Logger
}

// headSeen is when the loop first saw a PR's current head, and in which tick.
type headSeen struct {
	sha  string
	at   time.Time
	tick uint64
}

// Loop is the merger loop. It implements controller.Loop.
type Loop struct {
	d   Deps
	out controller.OutcomeRecorder

	mu    sync.Mutex
	ticks uint64
	heads map[int]headSeen
	apps  map[string]int64 // App slug -> id, per process

	// Merge queue state, kept between ticks.
	seq       uint64            // last queue sequence number handed out
	readySeq  map[int]uint64    // PR -> place in the queue (lower is earlier)
	active    map[int]bool      // heads whose CI is running; not pre-empted by priority
	headSince map[int]headClock // the head's wait clock
	positions map[int]int       // PR -> queue position logged last tick
	lastHead  int               // head logged last tick
	warnedKey bool              // deprecated-key warning logged
}

// headClock is when PR's current head SHA started waiting as the queue head.
type headClock struct {
	sha   string
	since time.Time
}

var _ controller.Loop = (*Loop)(nil)

// New returns the loop with defaults applied.
func New(d Deps) *Loop {
	if d.NoCIGrace <= 0 {
		d.NoCIGrace = defaultNoCI
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	return &Loop{d: d, heads: map[int]headSeen{}, apps: map[string]int64{},
		readySeq: map[int]uint64{}, active: map[int]bool{}, headSince: map[int]headClock{}, positions: map[int]int{}}
}

// Name implements controller.Loop.
func (*Loop) Name() string { return "merger" }

// Interval implements controller.Loop.
func (*Loop) Interval(c *config.Resolved) time.Duration {
	if c == nil || c.Intervals.Merger <= 0 {
		return defaultInterval
	}
	return time.Duration(c.Intervals.Merger)
}

// TickTimeout implements controller.TickTimeouter.
func (*Loop) TickTimeout(*config.Resolved) time.Duration { return 5 * time.Minute }

// Claims implements controller.Loop: the loop is skipped while paused.
func (*Loop) Claims() bool { return true }

// tick holds what one Tick passes between its steps.
type tick struct {
	l        *Loop
	cfg      *config.Resolved
	log      *slog.Logger
	self     string
	dry      bool
	n        uint64
	stopping <-chan struct{}

	required []github.RequiredCheck // empty: no rules apply
	mainTip  string
	busy     map[int]bool // issues with a running worker or review job
	errs     []error

	merged    int          // PR merged this tick: the PRs behind it only queue
	queue     []int        // ready PRs in queue order, head first
	activeNow map[int]bool // heads whose CI is running this tick
}

// queueDepth is how many PRs at the front of the queue may be updated and run
// CI together: merge.queue_depth, or its default when the config does not set it.
func (t *tick) queueDepth() int {
	if t.cfg == nil || t.cfg.Merge.QueueDepth < 1 {
		return config.DefaultQueueDepth
	}
	return t.cfg.Merge.QueueDepth
}

// headTimeout is merge.head_timeout, or its default.
func (t *tick) headTimeout() time.Duration {
	if t.cfg == nil || t.cfg.Merge.HeadTimeout <= 0 {
		return time.Duration(config.DefaultHeadTimeout)
	}
	return time.Duration(t.cfg.Merge.HeadTimeout)
}

// updateAlways reports merge.update: always. Unset (and on_conflict) means a
// behind PR is updated only on a conflict or red checks.
func (t *tick) updateAlways() bool {
	return t.cfg != nil && t.cfg.Merge.Update == config.MergeUpdateAlways
}

// enqueue puts PR n in the queue behind the PRs already ready and returns its
// 0-based position. A PR keeps its place across ticks.
func (t *tick) enqueue(n int) int {
	l := t.l
	l.mu.Lock()
	if _, ok := l.readySeq[n]; !ok {
		l.seq++
		l.readySeq[n] = l.seq
	}
	l.mu.Unlock()
	t.queue = append(t.queue, n)
	return len(t.queue) - 1
}

// leaveQueue removes PR n, the last one enqueued, when it cannot merge until
// a person or a fix round acts. It rejoins at the back once it is ready again.
func (t *tick) leaveQueue(n int) {
	for i, q := range t.queue {
		if q == n {
			t.queue = append(t.queue[:i], t.queue[i+1:]...)
			break
		}
	}
	t.l.mu.Lock()
	delete(t.l.readySeq, n)
	delete(t.l.headSince, n)
	t.l.mu.Unlock()
}

// finishQueue ends a tick that went through every candidate: PRs that were
// not ready lose their place, and changed positions are logged and recorded.
func (t *tick) finishQueue(merged bool) {
	l := t.l
	if merged {
		t.leaveQueue(t.merged)
	}
	items := make([]controller.QueueItem, len(t.queue))
	for i, n := range t.queue {
		items[i] = controller.QueueItem{Number: n, Position: i + 1}
	}
	l.out.SetQueue(items)
	l.mu.Lock()
	defer l.mu.Unlock()
	in := map[int]bool{}
	for _, n := range t.queue {
		in[n] = true
	}
	for n := range l.readySeq {
		if !in[n] {
			delete(l.readySeq, n)
		}
	}
	for n := range l.headSince {
		if len(t.queue) == 0 || t.queue[0] != n {
			delete(l.headSince, n)
		}
	}
	l.active = t.activeNow
	head := 0
	if len(t.queue) > 0 {
		head = t.queue[0]
	}
	next := map[int]int{}
	for i, n := range t.queue {
		next[n] = i + 1
		if l.positions[n] != i+1 || l.lastHead != head {
			t.log.Info("merge.queued", "pr", n, "position", i+1, "head", head)
		}
	}
	l.positions = next
	l.lastHead = head
}

// headWaited records that PR n is the head at sha and reports how long it has
// waited at that SHA. A new SHA restarts the clock.
func (t *tick) headWaited(n int, sha string) time.Duration {
	l := t.l
	now := l.d.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.headSince[n]
	if !ok || c.sha != sha {
		l.headSince[n] = headClock{sha: sha, since: now}
		return 0
	}
	return now.Sub(c.since)
}

// timeoutHead sends the head to the back of its priority level. Its place is
// dropped, so it is enqueued again behind the PRs that are ready.
func (t *tick) timeoutHead(n int, sha string, waited time.Duration) {
	t.log.Warn("merge.head_timeout", "pr", n, "head", sha, "waited", waited)
	t.l.out.Skip(n, "head_timeout")
	t.leaveQueue(n)
	t.l.mu.Lock()
	t.l.seq++
	t.l.readySeq[n] = t.l.seq
	t.l.mu.Unlock()
	delete(t.activeNow, n)
}

// Tick implements controller.Loop.
func (l *Loop) Tick(ctx context.Context, env controller.Env) (tickErr error) {
	defer l.out.Begin()(&tickErr)
	d := l.d
	log := env.Log
	if log == nil {
		log = d.Log
	}
	if env.Cfg == nil || env.Cfg.SHA == "" {
		return nil
	}
	id, err := d.Reader.Identity(ctx)
	if err != nil {
		return fmt.Errorf("merge: identify github user: %w", err)
	}
	l.mu.Lock()
	l.ticks++
	n := l.ticks
	l.mu.Unlock()
	t := &tick{l: l, cfg: env.Cfg, log: log, self: id.Login, dry: d.Effects.DryRun(), n: n, stopping: env.Stopping, activeNow: map[int]bool{}}
	if env.Cfg.Merge.DeprecatedQueueKey {
		l.mu.Lock()
		warned := l.warnedKey
		l.warnedKey = true
		l.mu.Unlock()
		if !warned {
			log.Warn("merge.deprecated_key", "key", "merge.max_updates_per_tick", "use", "merge.queue_depth")
		}
	}

	prs, err := t.candidates(ctx)
	if err != nil {
		return err
	}
	l.forget(prs)
	l.out.SetCandidates(len(prs))
	if len(prs) == 0 {
		return nil
	}
	if err := t.prepare(ctx); err != nil {
		return err
	}
	complete, merged := true, false
	for _, pr := range prs {
		if ctx.Err() != nil || t.isStopping() {
			complete = false
			break
		}
		if t.merged != 0 {
			// main moved: the rest only take their place in the queue.
			t.consider(ctx, pr)
			continue
		}
		if t.consider(ctx, pr) {
			merged = true
			t.merged = pr.Number
		}
	}
	if complete {
		t.finishQueue(merged)
	}
	return errors.Join(t.errs...)
}

func (t *tick) isStopping() bool {
	select {
	case <-t.stopping:
		return true
	default:
		return false
	}
}

// candidates lists the open worker PRs of the App on main, by priority, then number.
func (t *tick) candidates(ctx context.Context) ([]github.PullRequest, error) {
	prs, err := t.l.d.Reader.ListPRs(ctx, github.ListPRsOpts{State: github.StateOpen, Base: "main"})
	if err != nil {
		return nil, fmt.Errorf("merge: list PRs: %w", err)
	}
	var out []github.PullRequest
	for _, pr := range prs {
		if pr.State != github.StateOpen || pr.Merged || pr.Draft || pr.BaseRef != "main" || !strings.EqualFold(pr.Author, t.self) {
			continue
		}
		if _, _, ok := parseBranch(pr.HeadRef); !ok {
			continue
		}
		out = append(out, pr)
	}
	t.sortByPriority(ctx, out)
	return out, nil
}

// sortByPriority orders prs by priority (ard:p0 first), then by number. A
// PR's priority is the higher of its own labels and its issue's, read from
// the mirror (no search). An issue the mirror lacks counts as P2, so the PRs'
// own labels and their numbers still order the queue.
func (t *tick) sortByPriority(ctx context.Context, prs []github.PullRequest) {
	prio := make(map[int]int, len(prs))
	for _, pr := range prs {
		p := labels.Priority(pr.Labels)
		if _, n, ok := parseBranch(pr.HeadRef); ok {
			if it, found := t.l.d.Mirror.Get(n); found && !it.IsPR {
				p = min(p, labels.Priority(it.Labels))
			}
		}
		prio[pr.Number] = p
	}
	// A head whose CI runs keeps its place whatever the priority; then
	// priority; then the order PRs became ready in; PRs not yet ready last.
	l := t.l
	l.mu.Lock()
	defer l.mu.Unlock()
	sort.Slice(prs, func(i, j int) bool {
		a, b := prs[i].Number, prs[j].Number
		if l.active[a] != l.active[b] {
			return l.active[a]
		}
		if prio[a] != prio[b] {
			return prio[a] < prio[b]
		}
		sa, oka := l.readySeq[a]
		sb, okb := l.readySeq[b]
		if oka != okb {
			return oka
		}
		if oka && sa != sb {
			return sa < sb
		}
		return a < b
	})
}

// forget drops head sightings of PRs that are no longer candidates.
func (l *Loop) forget(prs []github.PullRequest) {
	live := map[int]bool{}
	for _, pr := range prs {
		live[pr.Number] = true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for n := range l.heads {
		if !live[n] {
			delete(l.heads, n)
		}
	}
	for n := range l.readySeq {
		if !live[n] {
			delete(l.readySeq, n)
		}
	}
}

// sawHead records head as PR n's current head and reports whether it has been
// known for at least one earlier tick and the grace period.
func (t *tick) sawHead(n int, head string) (graceOver bool) {
	l := t.l
	now := l.d.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	h, ok := l.heads[n]
	if !ok || h.sha != head {
		l.heads[n] = headSeen{sha: head, at: now, tick: t.n}
		return false
	}
	return h.tick < t.n && now.Sub(h.at) >= l.d.NoCIGrace
}

// prepare reads, once per tick, what every PR shares: the required checks and
// main's tip. An unreadable rules answer merges nothing this tick.
func (t *tick) prepare(ctx context.Context) error {
	d := t.l.d
	res, err := d.Reader.RequiredChecks(ctx, "main")
	if err != nil {
		t.log.Error("merge.required_checks_failed", "error", err)
		return fmt.Errorf("merge: read required checks: %w", err)
	}
	if len(res.Unevaluated) > 0 {
		t.log.Warn("merge.rules_not_evaluated", "rules", strings.Join(res.Unevaluated, ","),
			"hint", "ard reads check runs and required status checks only")
	}
	switch {
	case !res.Available:
		t.log.Debug("merge.no_rules", "hint", "rules API unavailable; merging on reviews and check runs")
	case len(res.Checks) == 0:
		t.log.Debug("merge.no_required_checks", "hint", "no required status checks apply to main; merging on reviews and check runs")
	}
	t.required = res.Checks
	if err := d.Git.FetchRef(ctx, d.RepoDir, d.RemoteURL, "+refs/heads/main:"+mainRef, d.Token); err != nil {
		return fmt.Errorf("merge: fetch main: %w", err)
	}
	if t.mainTip, err = d.Git.RevParse(ctx, d.RepoDir, mainRef); err != nil {
		return fmt.Errorf("merge: resolve main: %w", err)
	}
	return nil
}

func (t *tick) skip(pr int, reason string) {
	t.log.Debug("merge.skip", "pr", pr, "reason", reason)
	t.l.out.Skip(pr, reason)
}

func (t *tick) fail(pr int, step string, err error) {
	t.log.Warn("merge.step_failed", "pr", pr, "step", step, "error", err)
	t.errs = append(t.errs, fmt.Errorf("merge PR %d: %s: %w", pr, step, err))
}

// Outcome implements controller.OutcomeReporter.
func (l *Loop) Outcome() controller.TickOutcome { return l.out.Outcome() }
