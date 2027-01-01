package servecmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	depslink "github.com/albertcbrown/ard/internal/deps"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/limits"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/reaper"
	"github.com/albertcbrown/ard/internal/redact"
	"github.com/albertcbrown/ard/internal/state"
)

// cfgRoles answers close-out's role questions from the latest loaded config.
type cfgRoles struct{ w *wiring }

func (c cfgRoles) Role(k config.Kind, name string) (config.Role, bool) {
	cfg := c.w.cfg.Load()
	if cfg == nil {
		return config.Role{}, false
	}
	return cfg.Role(k, name)
}

// gitleaksOptions reports whether the optional gitleaks pass is enabled in the
// latest loaded config, and which binary to run.
func (w *wiring) gitleaksOptions() (redact.GitleaksOptions, bool) {
	cfg := w.cfg.Load()
	if cfg == nil || !cfg.Redact.Gitleaks.Enabled {
		return redact.GitleaksOptions{}, false
	}
	return redact.GitleaksOptions{Path: cfg.Redact.Gitleaks.Path}, true
}

// closer returns the one *closeout.Closer of this process. The triage, worker
// and reviewer loops and the Reaper share it: its per-job busy lock only
// serialises close-outs within one instance.
func (w *wiring) closer() *closeout.Closer {
	w.initMu.Lock()
	defer w.initMu.Unlock()
	if w.cl != nil {
		return w.cl
	}
	staging := filepath.Join(w.StateDir, "closeout")
	if w.StateDir == "" {
		staging = filepath.Join(w.ardRoot(), "closeout")
	}
	var getPR func(context.Context, int) (github.PullRequest, error)
	if w.Reader != nil {
		getPR = w.Reader.GetPR
	}
	// Network switches the network bounce (#385) on: a needs-network worker is
	// sent to the triage engineer, which re-arms the lead (#386).
	w.cl = closeout.New(closeout.Deps{
		Effects: w.Effects, Comments: w.Reader, Committer: closeoutCommitter{w}, Store: w.Store,
		Roles: cfgRoles{w}, Network: w.Store,
		// The job's model credentials are in the controller's environment.
		// Host paths are replaced by placeholders in the same pass.
		NewRedactor: closeout.JobRedactor(w.environ, w.hostPaths(), w.gitleaksOptions),
		// Job worktrees belong to the agent: git runs in the controller's own
		// clone (w.Root) and never trusts a worktree's .git, index or config.
		Changed: func(ctx context.Context, worktree, base string, paths ...string) ([]gitx.PathChange, error) {
			return gitx.New("").ChangedSince(ctx, w.Root, worktree, base, paths...)
		},
		BaseFile: func(ctx context.Context, _, rev, path string, maxBytes int64) ([]byte, bool, error) {
			return gitx.New("").FileAt(ctx, w.Root, rev, path, maxBytes)
		},
		PR:           getPR,
		Repo:         w.Repo,
		StagingDir:   staging,
		Log:          w.Log,
		Wake:         w.wakeLoops,
		Dependencies: w.dependencies(),
		BlockedBy:    blockedByReader(w.Reader),
		AppendEvent:  appendEventFn(w.Store),
	})
	return w.cl
}

// reaperParts builds, once, the Finisher and Reaper that every loop shares.
func (w *wiring) reaperParts() (*reaper.Finisher, *reaper.Reaper, error) {
	w.initMu.Lock()
	if w.fin != nil {
		defer w.initMu.Unlock()
		return w.fin, w.rp, nil
	}
	w.initMu.Unlock()
	ex, err := w.newExecutor()
	if err != nil {
		return nil, nil, err
	}
	cl := w.closer()
	w.initMu.Lock()
	defer w.initMu.Unlock()
	if w.fin != nil {
		return w.fin, w.rp, nil
	}
	started := w.Started
	if started.IsZero() {
		started = time.Now()
	}
	// With no credential Auth is "": only the rate_limit_event and limit-message
	// signals count as a usage limit.
	w.fin = &reaper.Finisher{Closer: cl, Cleaner: ex, Store: w.Store, Start: started, Log: w.Log,
		Classify: reaper.UsageLimitClassifier(w.Model.For("claude").Auth), Limits: lazyLimits{w}, Readings: readingObserver{w}}
	w.rp = reaper.New(reaper.Deps{
		Store: w.Store, Executor: ex, Finisher: w.fin, Closer: cl,
		Pool:   func() reaper.Lookup { return w.Pool() },
		Reader: w.Reader, Effects: w.Effects, Parse: w.parseFunc(), Log: w.Log,
	})
	return w.fin, w.rp, nil
}

// lazyLimits is the Finisher's LimitRecorder. The book opens on first use (the
// closeout-resume hook opens it at startup and fails serve on a read error), so
// building the Finisher needs no state store.
type lazyLimits struct{ w *wiring }

func (l lazyLimits) Exhaust(ctx context.Context, family string, resetsAt time.Time) (time.Time, error) {
	b, err := l.w.limitsBook(ctx)
	if err != nil {
		return time.Time{}, err
	}
	return b.Exhaust(ctx, family, resetsAt)
}

func (l lazyLimits) Succeeded(ctx context.Context, family string) error {
	b, err := l.w.limitsBook(ctx)
	if err != nil {
		return err
	}
	return b.Succeeded(ctx, family)
}

// limitsBook returns the one limits book of this process, opened on first use.
// An open error is a real store read failure (a corrupt value only logs), so
// it is returned and not cached.
func (w *wiring) limitsBook(ctx context.Context) (*limits.Book, error) {
	w.initMu.Lock()
	defer w.initMu.Unlock()
	if w.lim != nil {
		return w.lim, nil
	}
	b, err := limits.Open(ctx, w.Store, time.Now, w.Log)
	if err != nil {
		return nil, fmt.Errorf("serve: %w", err)
	}
	w.lim = b
	return b, nil
}

// limitRole finds the configured role of a candidate and the latest config.
// ok is false for an unknown class or a role missing from the config.
func (w *wiring) limitRole(c pool.Candidate) (cfg *config.Resolved, role config.Role, ok bool) {
	var kind config.Kind
	switch c.Class {
	case pool.ClassScanner:
		kind = config.KindScanner
	case pool.ClassTriage:
		kind = config.KindTriage
	case pool.ClassWorker:
		kind = config.KindWorker
	case pool.ClassReview:
		kind = config.KindReviewer
	default:
		return nil, config.Role{}, false
	}
	cfg = w.cfg.Load()
	if cfg == nil {
		return nil, config.Role{}, false
	}
	role, ok = cfg.Role(kind, c.Role)
	return cfg, role, ok
}

// limitedFor is the pool's Options.Limited: when a candidate may next start
// given the usage limits recorded so far. Deterministic scanners use no model
// and are never limited. A role missing from the config is never offered, so
// it is not limited either. For an agent: claude role the reactive per-family
// pause is joined with the threshold gate (#63): the later time wins.
func (w *wiring) limitedFor(c pool.Candidate) time.Time {
	cfg, role, ok := w.limitRole(c)
	if !ok || (role.Kind == config.KindScanner && role.ScanPath != "") {
		return time.Time{}
	}
	w.initMu.Lock()
	book := w.lim
	w.initMu.Unlock()
	if book == nil {
		return time.Time{}
	}
	until := book.Until(limits.FamilyOf(role.Model))
	if !isClaude(role) {
		return until
	}
	g := book.Gate(policyOf(cfg.Limits), tierOf(c))
	if g.Deny {
		gu := g.Until
		if now := book.Now(); !gu.After(now) {
			gu = now.Add(gateRecheck)
		}
		if gu.After(until) {
			until = gu
		}
	}
	return until
}

// gateRecheck is how long a threshold denial lasts when the reading carries no
// reset time.
const gateRecheck = 5 * time.Minute

func isClaude(role config.Role) bool { return role.Agent == "claude" }

func tierOf(c pool.Candidate) limits.Tier {
	if c.Class == pool.ClassReview {
		return limits.TierReviewer
	}
	return limits.TierWorker
}

func policyOf(l config.Limits) limits.Policy {
	p := limits.Policy{StopWorkersPct: l.StopWorkersPct, StopAllPct: l.StopAllPct, WeeklyStopAllPct: l.WeeklyStopAllPct}
	copy(p.WeeklyByDay[:], l.WeeklyStopWorkersPctByDay)
	return p
}

// annotate is the pool's Options.Annotate: it marks a candidate that runs the
// Claude agent (it counts toward the one-job rule) and sets Serial while the
// 5-hour usage is at or above stop_workers_pct. Deterministic scanners and
// roles of other agents are left alone.
func (w *wiring) annotate(c pool.Candidate) pool.Candidate {
	cfg, role, ok := w.limitRole(c)
	if !ok || (role.Kind == config.KindScanner && role.ScanPath != "") || !isClaude(role) {
		return c
	}
	c.Agent = true
	w.initMu.Lock()
	book := w.lim
	w.initMu.Unlock()
	if book != nil {
		c.Serial = book.Gate(policyOf(cfg.Limits), tierOf(c)).Serial
	}
	return c
}

// finisher returns the shared Finisher the loops call when a job's process
// has stopped (see package reaper for the contract).
func (w *wiring) finisher() (*reaper.Finisher, error) {
	f, _, err := w.reaperParts()
	return f, err
}

// reaperLoop returns the Reaper loop, or nil when the executor cannot be built.
func reaperLoop(w *wiring) controller.Loop {
	_, r, err := w.reaperParts()
	if err != nil {
		w.Log.Error("reaper.executor_unavailable", "error", err)
		return nil
	}
	return r
}

// resumeCloseouts is the closeout-resume startup hook. It runs before the pool
// is adopted, so it never touches the pool.
func (w *wiring) resumeCloseouts(ctx context.Context) error {
	// A store that cannot be read means state is broken: fail startup.
	if _, err := w.limitsBook(ctx); err != nil {
		return fmt.Errorf("closeout-resume: %w", err)
	}
	_, r, err := w.reaperParts()
	if err != nil {
		// Without an executor nothing runs jobs either; do not keep serve down.
		w.Log.Error("reaper.resume_skipped", "error", err)
		return nil
	}
	return r.ResumeAll(ctx)
}

// parseFunc reads a job's agent result from its stdout log, with the adapter
// its role is configured for.
func (w *wiring) parseFunc() reaper.ParseFunc {
	reg := newAgentRegistry()
	return func(ctx context.Context, cfg *config.Resolved, sj state.Job, h executor.Handle, exitCode int) (agent.Result, error) {
		if cfg == nil {
			return agent.Result{}, errors.New("no config loaded")
		}
		var kind config.Kind
		switch sj.Stage {
		case closeout.StageTriage:
			kind = config.KindTriage
		case closeout.StageWorker:
			kind = config.KindWorker
		case closeout.StageReview:
			kind = config.KindReviewer
		default:
			return agent.Result{}, fmt.Errorf("stage %q has no agent", sj.Stage)
		}
		role, ok := cfg.Role(kind, sj.Role)
		if !ok {
			return agent.Result{}, fmt.Errorf("role %s/%s is not configured", kind, sj.Role)
		}
		a, err := reg.Get(role.Agent)
		if err != nil {
			return agent.Result{}, err
		}
		if h.StdoutPath == "" {
			return agent.Result{}, errors.New("job has no stdout log")
		}
		f, err := os.Open(h.StdoutPath)
		if err != nil {
			return agent.Result{}, fmt.Errorf("open stdout log: %w", err)
		}
		defer func() { _ = f.Close() }()
		res, err := a.Parse(f, exitCode)
		if errors.Is(err, agent.ErrNoResult) {
			return res, nil // a killed job has no result event: the partial result is the answer
		}
		return res, err
	}
}

// dependencies returns the close-out hook that sets Blocked by links after a
// triage engineer finishes (#757). Plans and the tree are read from main.
func (w *wiring) dependencies() func(context.Context, int, []closeout.BlockedBy) {
	if w.Reader == nil || w.Store == nil || w.Effects == nil {
		return nil
	}
	g := gitx.New("")
	sync := func(ctx context.Context) (string, error) {
		if err := g.FetchRef(ctx, w.Root, w.RemoteURL, "+refs/heads/main:"+planRef, w.Token); err != nil {
			return "", fmt.Errorf("fetch main: %w", err)
		}
		return planRef, nil
	}
	rn := &depslink.Runner{
		Issues: func(ctx context.Context) ([]github.Issue, error) {
			return w.Reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateOpen})
		},
		BlockedBy: w.Reader.BlockedBy,
		Store:     w.Store, Effects: w.Effects,
	}
	rn.PlanText = func(ctx context.Context, n int) (string, bool, error) {
		b, ok, err := g.FileAt(ctx, w.Root, planRef, fmt.Sprintf(".ard/%d/plan.md", n), closeout.MaxRoleFileBytes)
		return string(b), ok, err
	}
	rn.Exists = func(ctx context.Context, p string) bool {
		_, ok, err := g.EntryAt(ctx, w.Root, planRef, p)
		return err == nil && ok
	}
	return func(ctx context.Context, issue int, suggested []closeout.BlockedBy) {
		if _, err := sync(ctx); err != nil {
			w.Log.Warn("deps: main unavailable", "issue", issue, "error", err)
			return
		}
		rn.Run(ctx, issue, suggested)
	}
}

// releaseParked returns the triage gate's hook that reverses or drops the
// overlap and migration links ard set to blockers on hold. It reads no plans,
// so it needs no copy of main.
func (w *wiring) releaseParked() func(context.Context, int) {
	if w.Reader == nil || w.Store == nil || w.Effects == nil {
		return nil
	}
	rn := &depslink.Runner{
		Issues: func(ctx context.Context) ([]github.Issue, error) {
			return w.Reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateOpen})
		},
		BlockedBy: w.Reader.BlockedBy,
		Store:     w.Store, Effects: w.Effects,
	}
	return rn.Release
}
