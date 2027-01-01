package triage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/albertcbrown/ard/internal/mirror"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/modelauth"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/reaper"
	"github.com/albertcbrown/ard/internal/state"
)

const (
	defaultInterval = 1 * time.Minute
	defaultPoll     = 2 * time.Second
	// offTickTimeout bounds one off-tick intake judgement or fan-in gate.
	offTickTimeout = 2 * time.Minute
	// mainSHATTL is how long a resolved main SHA is reused by the gate.
	mainSHATTL  = 10 * time.Second
	stageTriage = "triage"
	leadRole    = "lead"
)

// Mirror is the mirror's candidate and blocker reads. The tick decides from
// it alone; a claimed job re-reads GitHub live.
type Mirror interface {
	Candidates(mirror.Filter) []mirror.Item
	Get(n int) (mirror.Item, bool)
	Loaded() bool
	All() []mirror.Item
}

// Reader is the part of github.Reader the loop uses.
type Reader interface {
	Identity(ctx context.Context) (github.Identity, error)
	GetIssue(ctx context.Context, n int) (github.Issue, error)
	ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error)
	SearchIssues(ctx context.Context, q string, o github.SearchOpts) ([]github.Issue, error)
	ListComments(ctx context.Context, n int, since time.Time) ([]github.Comment, error)
	ListTimeline(ctx context.Context, n int) ([]github.TimelineEvent, error)
	GetPermission(ctx context.Context, login string) (github.Permission, error)
	BlockedBy(ctx context.Context, n int) ([]github.IssueRef, error)
}

// Effects is the part of effects.Effects the loop uses.
type Effects interface {
	AddLabels(ctx context.Context, n int, labels ...string) error
	RemoveLabel(ctx context.Context, n int, label string) error
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
	DryRun() bool
}

// Store is the part of *state.Store the loop uses.
type Store interface {
	CreateJob(ctx context.Context, n state.NewJob) (state.Job, error)
	SetHandle(ctx context.Context, id string, h json.RawMessage) error
	StartAttempt(ctx context.Context, id string) (int, error)
	Fail(ctx context.Context, id, reason string, keepUntil time.Time) error
	RunningJobs(ctx context.Context) ([]state.Job, error)
	OpenCloseouts(ctx context.Context) ([]state.Job, error)
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
	Admission(ctx context.Context, issue int) (state.Admission, error)
	SetAdmission(ctx context.Context, a state.Admission) error
	AppendEvent(ctx context.Context, e state.Event) error
	Events(ctx context.Context, f state.EventFilter) ([]state.Event, error)
	Meta(ctx context.Context, key string) (string, error)
	SetMeta(ctx context.Context, key, value string) error
}

// Finisher is *reaper.Finisher: the one way a started job ends.
type Finisher interface {
	Finish(ctx context.Context, jobID string, h executor.Handle, st executor.Status, res agent.Result, override closeout.Cause) (closeout.Outcome, error)
}

// Offerer is *pool.Pool.
type Offerer interface {
	Offer(loop string, ttl time.Duration, cands []pool.Candidate) []pool.Decision
}

// Deps are the loop's collaborators. Executor, Finisher and Parse must be the
// ones the Reaper uses: the Reaper asks the same executor, and the Finisher
// shares the one Closer.
type Deps struct {
	// Self is the known GitHub login; empty means it is resolved off-tick.
	Self     string
	Mirror   Mirror
	Reader   Reader
	Effects  Effects
	Store    Store
	Executor executor.Executor
	Finisher Finisher
	Pool     func() Offerer // called at tick time: the pool does not exist when loops are built
	Agents   *agent.Registry
	Parse    reaper.ParseFunc
	Model    modelauth.Set // per adapter; empty = none set
	Repo     string        // "owner/name"
	RepoDir  string        // absolute path of the clone worktrees are cut from
	Poll     time.Duration // Status poll interval; default 2s
	Now      func() time.Time
	Log      *slog.Logger
	// PlanText returns .ard/<issue>/plan.md on main (ok false: absent). The
	// fan-in gate refuses to ask for approval without it, and checks its
	// "## Tests" section. nil skips the checks.
	PlanText func(ctx context.Context, issue int) (text []byte, ok bool, err error)
	// OpenIssues lists the other open ard: issues and the files their plans
	// name, for the lead's and engineer's open-issues.md input. Optional: nil
	// leaves the file out.
	OpenIssues func(ctx context.Context, except int) ([]agentjob.OpenIssue, error)
	// MainSHA fetches main and returns its SHA. The gate calls it off the tick,
	// at most once per short TTL, and only for a network round. MainEntry reads one path's tree
	// entry at that SHA (no content). nil for either holds a network round.
	MainSHA   func(ctx context.Context) (string, error)
	MainEntry func(ctx context.Context, sha, path string) (TreeEntry, bool, error)
	// Approvals, when set, lists the issues waiting for ard:approved so the
	// command center can offer to approve them. nil = not tracked.
	Approvals *ApprovalQueue
	// Wake is the controller's WakeLoops. A gate goroutine calls it after it
	// adds a worker label. nil does nothing.
	Wake func(reason string, names ...string)
	// ReleaseParked reverses or drops the overlap and migration links ard set
	// on issue n to blockers that carry ard:hold or ard:needs-human. The gate
	// calls it when a waiting issue has such a blocker. It logs its own
	// failures. nil does nothing.
	ReleaseParked func(ctx context.Context, n int)
}

// Loop is the triage loop. It implements controller.Loop.
type Loop struct {
	out controller.OutcomeRecorder
	d   Deps

	mu       sync.Mutex
	noLead   string // config SHA the no-lead warning was last logged for
	noCredOK bool   // the no-credential warning was logged

	self            string // cached GitHub login
	identityPending bool   // an off-tick identity lookup is running

	mainCacheSHA string // the SHA mainCache is for; older SHAs are dropped
	mainCache    map[string]cachedEntry

	mainSHACache string    // last resolved main SHA
	mainSHAAt    time.Time // when it was resolved

	released map[int]string // issue -> parked blockers ReleaseParked was last asked about

	offTick map[string]bool // in-flight off-tick work keys: intake:<n>, gate:<n>
	// offTimeout bounds one off-tick job; zero means offTickTimeout.
	offTimeout time.Duration
}

// goOnce runs fn on env.Inflight under name with its own timeout, unless work
// for key is already in flight. It reports whether fn was started.
func (l *Loop) goOnce(env controller.Env, log *slog.Logger, key, name string, fn func(ctx context.Context)) bool {
	l.mu.Lock()
	if l.offTick[key] {
		l.mu.Unlock()
		return false
	}
	if l.offTick == nil {
		l.offTick = map[string]bool{}
	}
	l.offTick[key] = true
	timeout := l.offTimeout
	l.mu.Unlock()
	if timeout <= 0 {
		timeout = offTickTimeout
	}
	free := func() {
		l.mu.Lock()
		delete(l.offTick, key)
		l.mu.Unlock()
	}
	err := env.Inflight.Go(name, func(wctx context.Context) {
		defer free()
		ctx, cancel := context.WithTimeout(wctx, timeout)
		defer cancel()
		fn(ctx)
	})
	if err != nil {
		free()
		log.Warn("triage.off_tick_not_started", "name", name, "error", err)
		return false
	}
	return true
}

var _ controller.Loop = (*Loop)(nil)

// New returns the loop with defaults applied.
func New(d Deps) *Loop {
	if d.Poll <= 0 {
		d.Poll = defaultPoll
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	return &Loop{d: d, self: d.Self}
}

// Name implements controller.Loop.
func (*Loop) Name() string { return "triage" }

// Interval implements controller.Loop.
func (*Loop) Interval(c *config.Resolved) time.Duration {
	if c == nil || c.Intervals.Triage <= 0 {
		return defaultInterval
	}
	return time.Duration(c.Intervals.Triage)
}

// TickTimeout implements controller.TickTimeouter. A tick never waits for a
// job or GitHub: it makes local reads only.
func (*Loop) TickTimeout(*config.Resolved) time.Duration { return 30 * time.Second }

// Claims implements controller.Loop: the loop is skipped while paused.
func (*Loop) Claims() bool { return true }

func (l *Loop) dry() bool { return l.d.Effects.DryRun() }

// offer reports demand to the pool. It must be called once per tick, with no
// candidates when there is nothing to run, so stale demand clears.
func (l *Loop) offer(cfg *config.Resolved, cands []pool.Candidate) []pool.Decision {
	return l.d.Pool().Offer(l.Name(), 2*l.Interval(cfg), cands)
}

// Tick implements controller.Loop. Errors for one issue are logged and joined,
// so one bad issue never stops the others.
func (l *Loop) Tick(ctx context.Context, env controller.Env) (tickErr error) {
	defer l.out.Begin()(&tickErr)
	cfg := env.Cfg
	log := env.Log
	if log == nil {
		log = l.d.Log
	}
	if cfg == nil || cfg.SHA == "" {
		l.offer(cfg, nil)
		return nil
	}
	if _, ok := cfg.Role(config.KindTriage, leadRole); !ok {
		l.mu.Lock()
		first := l.noLead != cfg.SHA
		l.noLead = cfg.SHA
		l.mu.Unlock()
		if first {
			log.Warn("triage.no_lead", "sha", cfg.SHA, "hint", "add .ard/triage/lead/prompt.txt")
		}
		l.offer(cfg, nil)
		return nil
	}
	dry := l.dry()
	if err := l.d.Model.RequireAny(); err != nil && !dry {
		l.mu.Lock()
		first := !l.noCredOK
		l.noCredOK = true
		l.mu.Unlock()
		if first {
			log.Warn("triage.no_model_credential", "hint", "agent jobs will not be claimed until one is set")
		}
		l.offer(cfg, nil)
		return nil
	}
	if l.d.Mirror == nil || !l.d.Mirror.Loaded() {
		l.offer(cfg, nil)
		return nil
	}
	self := l.startIdentity(env, log)
	if self == "" {
		l.offer(cfg, nil)
		return nil
	}
	var errs []error
	enabledAt, err := l.enabledAt(ctx, cfg)
	if err != nil {
		errs = append(errs, err)
	}
	t := &tick{l: l, cfg: cfg, log: log, self: self, enabledAt: enabledAt, dry: dry}
	errs = append(errs, t.sweep(env)...)
	errs = append(errs, t.fanIn(ctx, env)...)
	cands, cerrs := t.candidates(ctx)
	errs = append(errs, cerrs...)
	l.out.SetCandidates(len(cands))

	if dry {
		// Dry-run never claims: no job row, no slot, no label. It lists the
		// mirror's candidates; the gate runs in the job, so it is not run here.
		sort.SliceStable(cands, func(i, j int) bool {
			a, b := cands[i], cands[j]
			if a.priority != b.priority {
				return a.priority < b.priority
			}
			if !a.issue.CreatedAt.Equal(b.issue.CreatedAt) {
				return a.issue.CreatedAt.Before(b.issue.CreatedAt)
			}
			return a.issue.Number < b.issue.Number
		})
		for _, c := range cands {
			log.Info("triage.would_claim", "issue", c.issue.Number, "role", c.role.Name, "reason", string(c.reason), "priority", c.priority)
		}
		l.offer(cfg, nil)
		return errors.Join(errs...)
	}

	pcs := make([]pool.Candidate, len(cands))
	for i, c := range cands {
		pcs[i] = pool.Candidate{Class: pool.ClassTriage, Role: c.role.Name, Number: c.issue.Number, Since: c.issue.CreatedAt, Priority: c.priority}
	}
	decs := l.offer(cfg, pcs)
	stopped := false
	for i, d := range decs {
		if d.Verdict != pool.Granted || d.Slot == nil {
			continue
		}
		if stopped {
			d.Slot.Release()
			continue
		}
		c := cands[i]
		l.out.Claim()
		name := fmt.Sprintf("triage:%s:%d", c.role.Name, c.issue.Number)
		slot := d.Slot
		if err := env.Inflight.Go(name, func(wctx context.Context) { l.run(wctx, env, cfg, c, slot) }); err != nil {
			slot.Release()
			stopped = true
			errs = append(errs, fmt.Errorf("triage: %w", err))
		}
	}
	return errors.Join(errs...)
}

// tick holds what one Tick passes between its steps.
type tick struct {
	l         *Loop
	cfg       *config.Resolved
	log       *slog.Logger
	self      string
	enabledAt time.Time
	dry       bool

	started bool // the gate added a worker label; each gate goroutine has its own tick

	blockers map[int][]github.IssueRef // BlockedBy results cache, per tick
}

func (t *tick) event(ctx context.Context, issue int, action string, outcome, reason, actor string) {
	data, _ := json.Marshal(map[string]string{"outcome": outcome, "reason": reason, "actor": actor, "action": action})
	if err := t.l.d.Store.AppendEvent(ctx, state.Event{Kind: state.EventIntake, Issue: issue, Stage: stageTriage, Data: data}); err != nil {
		t.log.Warn("triage.event_failed", "issue", issue, "action", action, "error", err)
	}
}

// excluded are the labels that keep an issue out of every triage query.
func excluded(role string) []string {
	return []string{
		labels.Running(labels.StageTriage, role), labels.Done(labels.StageTriage, role),
		labels.ExecutorFailed, labels.NeedsHuman, labels.Hold, labels.Waiting,
	}
}

// Outcome implements controller.OutcomeReporter.
func (l *Loop) Outcome() controller.TickOutcome { return l.out.Outcome() }

// startIdentity returns the cached login. When it is not known it starts one
// off-tick lookup (deduped) and returns "".
func (l *Loop) startIdentity(env controller.Env, log *slog.Logger) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.self != "" {
		return l.self
	}
	if l.identityPending {
		return ""
	}
	l.identityPending = true
	err := env.Inflight.Go("triage:identity", func(wctx context.Context) {
		ctx, cancel := context.WithTimeout(wctx, 30*time.Second)
		defer cancel()
		id, err := l.d.Reader.Identity(ctx)
		l.mu.Lock()
		l.identityPending = false
		if err == nil {
			l.self = id.Login
		}
		l.mu.Unlock()
		if err != nil {
			log.Warn("triage.identity_failed", "error", err)
			return
		}
		if l.d.Wake != nil {
			l.d.Wake("triage identity", l.Name())
		}
	})
	if err != nil {
		l.identityPending = false
		log.Warn("triage.identity_failed", "error", err)
	}
	return ""
}
