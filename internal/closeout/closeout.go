package closeout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/redact"
	"github.com/albertcbrown/ard/internal/state"
)

// recordVersion stays 1 across the Reaper's additions (Job.Cause, Plan.Tail,
// Plan.TailWithheld, Plan.KeepUntil) and the usage-limit ones (Cause.Family,
// Cause.ResetsAt, OutcomeLimited) and the network one (Plan.Network, Plan.Rearmed, Plan.Rerun, Plan.Clear, Plan.Inputs, NetworkState.Round,
// OutcomeNeedsNetwork, Plan.Bounced, Job.Network, WorkerResult.Pushed, WorkerResult.MainTip) and Job.Home: older records decode them as zero, and
// zero means the earlier behaviour.
const recordVersion = 1

// RecordVersion is the version of the stored close-out record, for tests that
// seed records.
const RecordVersion = recordVersion

// failedKeep is how long a failed job's resources are kept (proposal: 24 h).
const failedKeep = 24 * time.Hour

// Job is everything close-out needs, built by the caller from the state job
// and the executor handle. It is persisted inside the Record, so Resume needs
// nothing else.
type Job struct {
	ID       string // ULID
	Issue    int    // negative only in dry-run
	PR       int    // 0 until a PR exists; required for a review
	Stage    string // triage | worker | review
	Role     string
	Attempt  int
	Branch   string // "" commits to main (triage); worker/<name> otherwise
	Worktree string // executor handle Worktree
	// Home is the executor handle Home: the job's host home dir (its config
	// dir, TMPDIR and sidecar live under it). "" on a record stored before
	// #156; the redactor then skips that cosmetic rule.
	Home    string
	BaseSHA string // executor handle BaseSHA: what the worktree started from
	LogPath string // executor handle LogPath; "" when there is no log
	// Scrubbed is copied from the executor handle: the paths it removed from
	// the worktree before the agent ran. An unchanged role file is trusted
	// only if listed here.
	Scrubbed []string
	ExitCode int
	CostUSD  float64 // 0 when unknown
	// Cause, when Kind is set, says why the job ended without a usable result.
	// Close-out then skips the role file and the changed files and commits only
	// the log. The zero Cause decides from the role file and exit code.
	Cause Cause
	// Worker is the worker loop's result: the PR, reviewers and test outcome.
	// nil for every other job; a done worker job without it needs a human.
	Worker *WorkerResult
	// ExtraLogs are further host logs to redact and commit beside LogPath: the
	// earlier agent steps of a worker job. A withheld one holds the job.
	ExtraLogs []string
	// Review is the reviewer loop's context: the added lines for inline
	// placement and whether the PR head moved. nil for every other job, and
	// for a review closed out by the Reaper after a restart.
	Review *ReviewContext
	// Network is set by Prepare when the network bounce is enabled; nil means
	// it is off and a needs-network worker ends needs-human.
	Network *NetworkState `json:",omitempty"`
	// Usage is the job's agent usage summed over its steps (from state). The
	// zero value renders as "not reported".
	Usage Usage
	// TokensUnreported is set when the job's final agent step ended without
	// reporting tokens: its token use is not counted, so the day's token count
	// for the role is low. The close-out comment and cost-table row say so.
	TokensUnreported bool `json:",omitempty"`
	// StartedAt is when the job was created; zero when unknown.
	StartedAt time.Time
}

// Tokens are token counts by type; it mirrors state.Tokens.
type Tokens struct{ Input, Output, CacheWrite, CacheRead int64 }

// Usage is the job's agent usage summed over its steps (from state).
type Usage struct {
	Models  []string `json:",omitempty"`
	Tokens  *Tokens  `json:",omitempty"`
	CostUSD *float64 `json:",omitempty"`
	Steps   int      `json:",omitempty"`
}

// CauseKind names why a job ended without a usable result.
type CauseKind string

// Cause kinds. The reason in the comment is "<kind>: <detail>".
const (
	CauseQuiet        CauseKind = "heartbeat_quiet"    // no log output for 10 minutes
	CauseDeadline     CauseKind = "deadline"           // ran past its timeout
	CauseRestart      CauseKind = "controller_restart" // orphaned, gone or never started across a restart
	CauseNoProcess    CauseKind = "no_process"         // never started, or its process vanished in this run
	CauseRateLimit    CauseKind = "rate_limit"         // the agent reported a transient API error
	CauseOutsideWrite CauseKind = "outside_write"      // a host job wrote outside its worktree
	CauseCloneFail    CauseKind = "clone_failed"       // a loop's Prepare failed at git or clone
	// CausePushTransient: a push or fetch hit a GitHub 5xx or a network error
	// that outlasted the committer's retries.
	CausePushTransient CauseKind = "push_transient"
	// CauseProtected: GitHub refused a push with GH006 and main had not moved,
	// so branch protection itself blocks the App. Never retried.
	CauseProtected CauseKind = "push_protected"
	CauseEvicted   CauseKind = "evicted" // the Kubernetes pod was evicted, deleted or never scheduled
	// CauseInputsTooLarge: the job's untrusted inputs exceed what a pod
	// manifest carries. Never retried.
	CauseInputsTooLarge CauseKind = "inputs_too_large"
	// CauseUsageLimit: the run stopped at a subscription usage limit. It is
	// not a failure and never hands off to the automatic retry (Retry is
	// false); the issue is re-claimed after the reset.
	CauseUsageLimit CauseKind = "usage_limit"
	// CausePRCreateFailed: the worker pushed its branch but GitHub would not
	// open the pull request, even after retries. Not transient and never
	// retried automatically: the job ends executor:failed, and the loop opens
	// the PR from the recorded close-out when the label is removed.
	CausePRCreateFailed CauseKind = "pr_create_failed"
)

// Cause is why a job ended. Detail is fixed, non-secret text.
type Cause struct {
	Kind      CauseKind
	Detail    string
	Transient bool // a named transient cause
	Retry     bool // hand off to one automatic retry: Transient and the job is not itself a retry
	// Family and ResetsAt are for CauseUsageLimit only. Family is the model
	// family the limit names ("" is the whole account). ResetsAt is when the
	// pause ends: the Finisher fills it from the limits book, so it is never
	// zero by the time close-out sees it.
	Family   string
	ResetsAt time.Time
}

// ErrBusy means another close-out of the same job is in flight. Run and
// ResumeJob wrap it; callers skip quietly and look again later.
var ErrBusy = errors.New("closeout: another close-out of this job is in flight")

// Phase is how far close-out got.
type Phase string

// PhasePrepared and the constants after it are the Phase values, in the order close-out moves through them.
const (
	PhasePrepared  Phase = "prepared"
	PhaseCommitted Phase = "committed"
	PhaseRequested Phase = "requested"
	PhaseCommented Phase = "commented"
	PhaseClosed    Phase = "closed"
)

// Record is the persisted state of one close-out.
type Record struct {
	Version   int
	Phase     Phase
	Job       Job
	Plan      Plan
	SHA       string
	Synthetic bool // the commit was a dry-run: nothing reached the remote
	CommentID int64
	// ReviewMode says how a review reached GitHub (Review* constants).
	ReviewMode string
}

// Effects is the subset of effects.Effects close-out uses.
type Effects interface {
	AddLabels(ctx context.Context, n int, labels ...string) error
	RemoveLabel(ctx context.Context, n int, label string) error
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
	CreateReview(ctx context.Context, n int, in github.ReviewInput) (int64, error)
	DryRun() bool
}

// Comments lists existing comments (github.Reader).
type Comments interface {
	ListComments(ctx context.Context, n int, since time.Time) ([]github.Comment, error)
	ListReviews(ctx context.Context, n int) ([]github.Review, error)
}

// Committer commits a file set to main (branch "") or a PR branch.
type Committer interface {
	Commit(ctx context.Context, branch string, req committer.Request) (committer.Result, error)
}

// Redactor is *redact.Redactor.
type Redactor interface {
	Log(ctx context.Context, src, dst string) (redact.LogResult, error)
	Text(ctx context.Context, b []byte) (redact.TextResult, error)
}

// Store is the part of state.Store close-out uses.
type Store interface {
	FailRetry(ctx context.Context, id, reason string, keepUntil time.Time) error
	FailLimited(ctx context.Context, id, reason string, keepUntil time.Time) error
	Job(ctx context.Context, id string) (state.Job, error)
	SetCloseout(ctx context.Context, id, phase string, plan json.RawMessage) error
	OpenCloseouts(ctx context.Context) ([]state.Job, error)
	Complete(ctx context.Context, id string, costUSD *float64) error
	Fail(ctx context.Context, id, reason string, keepUntil time.Time) error
}

// Deferred returns the review requests that triage jobs of an issue recorded
// but could not apply (no PR existed yet), de-duplicated, in request order. The
// Phase 1 worker loop calls it when it opens the PR and adds the
// ard:review:<role> labels to the PR itself. Only closed, done triage
// close-outs count.
func Deferred(ctx context.Context, s interface {
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
}, issue int) ([]NextReq, error) {
	jobs, err := s.CloseoutsOf(ctx, issue, StageTriage)
	if err != nil {
		return nil, fmt.Errorf("deferred reviewers of issue %d: %w", issue, err)
	}
	seen := map[NextReq]bool{}
	var out []NextReq
	for _, sj := range jobs {
		rec, err := decode(sj)
		if err != nil {
			return nil, err
		}
		if rec.Phase != PhaseClosed || rec.Plan.Outcome != OutcomeDone {
			continue
		}
		for _, r := range rec.Plan.Deferred {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	return out, nil
}

// LeadWorker returns the validated worker choice of the newest closed, done
// triage:lead close-out of issue, and that job's id. ok is false when there is
// none. worker is "" when that lead named no valid worker. The triage fan-in
// gate reads the choice here, not from the committed role file, which a later
// triage agent could rewrite.
func LeadWorker(ctx context.Context, s interface {
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
}, issue int) (worker, jobID string, ok bool, err error) {
	names, _, jobID, ok, err := LeadWorkers(ctx, s, issue)
	if len(names) > 0 {
		worker = names[0]
	}
	return worker, jobID, ok, err
}

// LeadWorkers is LeadWorker for a lead that may name several workers: it
// returns the validated names and whether the lead wrote them as a list. The
// names are empty when that lead named no valid worker. Old records with only
// Plan.Worker read as one name, not a list.
func LeadWorkers(ctx context.Context, s interface {
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
}, issue int) (names []string, list bool, jobID string, ok bool, err error) {
	jobs, err := s.CloseoutsOf(ctx, issue, StageTriage)
	if err != nil {
		return nil, false, "", false, fmt.Errorf("lead worker of issue %d: %w", issue, err)
	}
	for _, sj := range jobs {
		rec, err := decode(sj)
		if err != nil {
			return nil, false, "", false, fmt.Errorf("lead worker of issue %d: %w", issue, err)
		}
		if rec.Job.Role != "lead" || rec.Phase != PhaseClosed || rec.Plan.Outcome != OutcomeDone {
			continue
		}
		names, list = nil, false
		switch {
		case len(rec.Plan.WorkerList) > 0:
			names, list = slices.Clone(rec.Plan.WorkerList), true
		case rec.Plan.Worker != "":
			names = []string{rec.Plan.Worker}
		}
		jobID, ok = rec.Job.ID, true
	}
	return names, list, jobID, ok, nil
}

// ReviewPassed returns the commit the newest closed review close-out of role
// on PR pr approved, ok only when that close-out finished with outcome done,
// carries a review plan and the head had not moved during the review. The
// merger trusts this record, not the :done label, which a person with triage
// access can add.
func ReviewPassed(ctx context.Context, s interface {
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
}, issue, pr int, role string) (sha string, ok bool, err error) {
	jobs, err := s.CloseoutsOf(ctx, issue, StageReview)
	if err != nil {
		return "", false, fmt.Errorf("review of issue %d: %w", issue, err)
	}
	for i := len(jobs) - 1; i >= 0; i-- {
		rec, err := decode(jobs[i])
		if err != nil {
			return "", false, fmt.Errorf("review of issue %d: %w", issue, err)
		}
		if rec.Job.Role != role || rec.Job.PR != pr {
			continue
		}
		p := rec.Plan
		if rec.Phase != PhaseClosed || p.Outcome != OutcomeDone || p.Review == nil || p.Review.HeadMoved || p.Review.CommitSHA == "" {
			return "", false, nil
		}
		return p.Review.CommitSHA, true, nil
	}
	return "", false, nil
}

// ReviewChanged returns the commit the newest closed review close-out of role
// on PR pr asked changes for, ok only when that close-out finished with
// outcome changes and carries a review plan. A :changes label alone does not
// count: a person with triage access can add it.
func ReviewChanged(ctx context.Context, s interface {
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
}, issue, pr int, role string) (sha string, ok bool, err error) {
	jobs, err := s.CloseoutsOf(ctx, issue, StageReview)
	if err != nil {
		return "", false, fmt.Errorf("review of issue %d: %w", issue, err)
	}
	for i := len(jobs) - 1; i >= 0; i-- {
		rec, err := decode(jobs[i])
		if err != nil {
			return "", false, fmt.Errorf("review of issue %d: %w", issue, err)
		}
		if rec.Job.Role != role || rec.Job.PR != pr {
			continue
		}
		p := rec.Plan
		if rec.Phase != PhaseClosed || p.Outcome != OutcomeChanges || p.Review == nil {
			return "", false, nil
		}
		return p.Review.CommitSHA, true, nil
	}
	return "", false, nil
}

// Deps are the collaborators of a Closer. Prepare needs Roles, NewRedactor,
// Changed, BaseFile and StagingDir; the rest are for Closer.
type Deps struct {
	Effects   Effects
	Comments  Comments
	Committer Committer
	Store     Store
	Roles     RoleSet
	// NewRedactor builds the redactor for a job, with the executor's secret
	// values (rebuilt, never persisted). Resume does not call it: it uses
	// only already-redacted staged bytes.
	NewRedactor func(Job) (Redactor, error)
	// Changed lists paths under a pathspec changed since a base commit
	// (gitx.Git.ChangedSince).
	Changed func(ctx context.Context, worktree, base string, paths ...string) ([]gitx.PathChange, error)
	// BaseFile reads one file at a commit (gitx.Git.FileAt): ok is false when
	// the path does not exist there. Prepare uses it to compare plan.md with
	// its base.
	BaseFile func(ctx context.Context, worktree, rev, path string, maxBytes int64) (data []byte, ok bool, err error)
	// PR reads a pull request (github.Reader.GetPR). Optional: a review's
	// close-out uses it to notice a PR merged or closed mid-review. nil skips
	// the check.
	PR         func(ctx context.Context, n int) (github.PullRequest, error)
	Repo       github.Repo
	StagingDir string
	Log        *slog.Logger
	Now        func() time.Time
	// Wake, when non-nil, is called once after a job is closed, with the
	// loops that have new work (see WakeTargets). It must not block.
	Wake func(reason string, loops ...string)
	// Dependencies, when non-nil, is called once after a triage engineer's
	// done close-out with the issue and the engineer's suggested blocked_by
	// list. It sets Blocked by links (deps.Runner.Run) and must log its own
	// failures: a missing link never fails the close-out.
	Dependencies func(ctx context.Context, issue int, suggested []BlockedBy)
	// Network enables the network bounce (#385): a first-job needs-network
	// worker is sent to the triage engineer. nil leaves it off and the worker
	// ends needs-human. Prepare reads it for the one-round loop guard, the
	// round state and the lead re-run list.
	Network interface {
		CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
	}
	// BlockedBy reads the issues that block n live (github.Reader.BlockedBy).
	// Optional: with nil a blocked triage role ends needs-human as before.
	BlockedBy func(ctx context.Context, n int) ([]github.IssueRef, error)
	// AppendEvent records the triage_blocked event. Optional; a failure only
	// logs.
	AppendEvent func(ctx context.Context, e state.Event) error
}

func (d Deps) log() *slog.Logger {
	if d.Log != nil {
		return d.Log
	}
	return slog.Default()
}

func (d Deps) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// Closer executes close-out plans.
type Closer struct {
	d    Deps
	mu   sync.Mutex
	busy map[string]bool // jobs with an advance in flight
}

// New returns a Closer.
func New(d Deps) *Closer { return &Closer{d: d, busy: map[string]bool{}} }

// acquire marks a job busy; it reports false when another Run or Resume
// already holds it. Without it a concurrent list-then-create would double-post.
func (c *Closer) acquire(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy == nil {
		c.busy = map[string]bool{}
	}
	if c.busy[id] {
		return false
	}
	c.busy[id] = true
	return true
}

func (c *Closer) release(id string) {
	c.mu.Lock()
	delete(c.busy, id)
	c.mu.Unlock()
}

// checkDeps refuses a live Closer that cannot look for its own comment.
func (c *Closer) checkDeps() error {
	if c.d.Comments == nil && !c.d.Effects.DryRun() {
		return errors.New("closeout: Deps.Comments is required outside dry-run (a replay would post twice)")
	}
	return nil
}

// Run closes out j. If the job already has a record it resumes that one and
// never reads the worktree again.
func (c *Closer) Run(ctx context.Context, j Job) (Outcome, error) {
	if err := j.validate(); err != nil {
		return "", err
	}
	if err := c.checkDeps(); err != nil {
		return "", err
	}
	if !c.acquire(j.ID) {
		return "", fmt.Errorf("closeout job %s: %w", j.ID, ErrBusy)
	}
	defer c.release(j.ID)
	sj, err := c.d.Store.Job(ctx, j.ID)
	if err != nil {
		return "", fmt.Errorf("closeout job %s: load job: %w", j.ID, err)
	}
	if sj.CloseoutPhase != "" && len(sj.CloseoutPlan) > 0 {
		rec, err := decode(sj)
		if err != nil {
			return "", err
		}
		return c.advance(ctx, rec)
	}
	start := c.d.now()
	rec, err := Prepare(ctx, j, c.d)
	if err != nil {
		return "", fmt.Errorf("closeout job %s: prepare: %w", j.ID, err)
	}
	if err := c.save(ctx, rec); err != nil {
		return "", err
	}
	out, err := c.advance(ctx, rec)
	if err == nil {
		c.d.log().Info("closeout", "job", j.ID, "issue", j.Issue, "stage", j.Stage, "role", j.Role,
			"outcome", out, "skipped", len(rec.Plan.Skipped), "dur", c.d.now().Sub(start))
	}
	return out, err
}

// ResumeJob finishes the open close-out of one job. A job with no open phase
// is state.ErrNotFound (wrapped); one whose close-out another goroutine is
// advancing is ErrBusy. The Reaper uses it for jobs nobody is driving.
func (c *Closer) ResumeJob(ctx context.Context, id string) (Outcome, error) {
	if err := c.checkDeps(); err != nil {
		return "", err
	}
	if !c.acquire(id) {
		return "", fmt.Errorf("closeout job %s: %w", id, ErrBusy)
	}
	defer c.release(id)
	// Read after taking the lock: a Run may have closed the job meanwhile.
	sj, err := c.d.Store.Job(ctx, id)
	if err != nil {
		return "", fmt.Errorf("closeout job %s: load job: %w", id, err)
	}
	if sj.CloseoutPhase == "" || sj.CloseoutPhase == string(PhaseClosed) || len(sj.CloseoutPlan) == 0 {
		return "", fmt.Errorf("closeout job %s: no open close-out: %w", id, state.ErrNotFound)
	}
	rec, err := decode(sj)
	if err != nil {
		return "", err
	}
	c.d.log().Info("closeout.resume", "job", id, "issue", rec.Job.Issue, "phase", rec.Phase)
	return c.advance(ctx, rec)
}

// Resume finishes every close-out that was started and not closed.
func (c *Closer) Resume(ctx context.Context) error {
	if err := c.checkDeps(); err != nil {
		return err
	}
	jobs, err := c.d.Store.OpenCloseouts(ctx)
	if err != nil {
		return fmt.Errorf("closeout resume: %w", err)
	}
	var errs []error
	for _, sj := range jobs {
		// ResumeJob re-reads the record after taking the job's lock. Advancing
		// the copy listed above could replay phases a concurrent Run has
		// already finished, and overwrite its closed record with a stale one.
		_, err := c.ResumeJob(ctx, sj.ID)
		switch {
		case err == nil:
		case errors.Is(err, ErrBusy):
			c.d.log().Info("closeout.resume skipped: in flight", "job", sj.ID)
		case errors.Is(err, state.ErrNotFound):
			// Closed by a concurrent Run since the list was read.
		default:
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func decode(sj state.Job) (Record, error) {
	var rec Record
	if err := json.Unmarshal(sj.CloseoutPlan, &rec); err != nil {
		return Record{}, fmt.Errorf("closeout job %s: decode record: %w", sj.ID, err)
	}
	if rec.Version != recordVersion {
		return Record{}, fmt.Errorf("closeout job %s: record version %d, want %d", sj.ID, rec.Version, recordVersion)
	}
	return rec, nil
}

func (c *Closer) save(ctx context.Context, rec Record) error {
	b, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("closeout job %s: encode record: %w", rec.Job.ID, err)
	}
	if err := c.d.Store.SetCloseout(ctx, rec.Job.ID, string(rec.Phase), b); err != nil {
		return fmt.Errorf("closeout job %s phase %s: save: %w", rec.Job.ID, rec.Phase, err)
	}
	return nil
}

func (c *Closer) fail(rec Record, err error) error {
	err = fmt.Errorf("closeout job %s phase %s: %w", rec.Job.ID, rec.Phase, err)
	c.d.log().Error("closeout failed", "job", rec.Job.ID, "issue", rec.Job.Issue, "phase", rec.Phase, "error", err)
	return err
}

// advance runs the steps after rec.Phase.
func (c *Closer) advance(ctx context.Context, rec Record) (Outcome, error) {
	if rec.Phase == PhaseClosed {
		return rec.Plan.Outcome, nil
	}
	if rec.Phase == PhasePrepared {
		if err := c.commit(ctx, &rec); err != nil {
			return "", c.fail(rec, err)
		}
		rec.Phase = PhaseCommitted
		if err := c.save(ctx, rec); err != nil {
			return "", err
		}
	}
	if rec.Phase == PhaseCommitted {
		if err := c.request(ctx, rec); err != nil {
			return "", c.fail(rec, err)
		}
		rec.Phase = PhaseRequested
		if err := c.save(ctx, rec); err != nil {
			return "", err
		}
	}
	if rec.Phase == PhaseRequested {
		if err := c.comment(ctx, &rec); err != nil {
			return "", c.fail(rec, err)
		}
		rec.Phase = PhaseCommented
		if err := c.save(ctx, rec); err != nil {
			return "", err
		}
	}
	// Links first, then the labels (:done) in finish, then the wake: the
	// fan-in gate must not see the engineer as done before its Blocked by
	// links exist (#1318). dependencies is idempotent, so a resume is safe.
	c.dependencies(ctx, rec)
	if err := c.finish(ctx, rec); err != nil {
		return "", c.fail(rec, err)
	}
	rec.Phase = PhaseClosed
	if err := c.save(ctx, rec); err != nil {
		return "", err
	}
	c.wake(rec)
	if err := os.RemoveAll(filepath.Join(c.d.StagingDir, rec.Job.ID)); err != nil {
		c.d.log().Warn("closeout: remove staging", "job", rec.Job.ID, "error", err)
	}
	if rec.Synthetic || c.d.Effects.DryRun() {
		c.d.log().Info("closeout: raw log kept (dry-run)", "job", rec.Job.ID)
	} else {
		c.dropRawLog(rec)
	}
	return rec.Plan.Outcome, nil
}

// commit hands the staged files to the committer. A permanent error (the
// committer already retried) turns the job into a failure with no files.
func (c *Closer) commit(ctx context.Context, rec *Record) error {
	p := &rec.Plan
	if len(p.Files) == 0 {
		return nil
	}
	isReview := rec.Job.Stage == StageReview && p.Review != nil
	if isReview && rec.Job.PR > 0 && c.d.PR != nil {
		pr, err := c.d.PR(ctx, rec.Job.PR)
		switch {
		case err != nil:
			c.d.log().Warn("closeout: read PR before commit", "job", rec.Job.ID, "pr", rec.Job.PR, "error", err)
		case pr.Merged || pr.State != github.StateOpen:
			why := "closed"
			if pr.Merged {
				why = "merged"
			}
			c.prGone(rec, why, why)
			return nil
		}
	}
	req := committer.Request{Issue: rec.Job.Issue, Stage: rec.Job.Stage, Role: rec.Job.Role,
		Summary: commitSummary(*p), JobID: rec.Job.ID}
	sec := sectionsOf(c.d.Roles, rec.Job.Stage, rec.Job.Role)
	planPath := fmt.Sprintf(".ard/%d/plan.md", rec.Job.Issue)
	for _, f := range p.Files {
		cf := committer.File{Path: f.Path, Delete: f.Delete}
		if !f.Delete {
			cf.Src = f.Staged
			if len(sec) > 0 && f.Path == planPath && rec.Job.Branch == "" {
				cf.Merge = mergeOwnSections(c.changedSections(ctx, rec, f.Staged, planPath, sec))
			}
		}
		req.Files = append(req.Files, cf)
	}
	res, err := c.d.Committer.Commit(ctx, rec.Job.Branch, req)
	switch {
	case err == nil:
		rec.SHA, rec.Synthetic = res.SHA, res.Synthetic
		return nil
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		return err
	}
	c.d.log().Warn("closeout: commit failed", "job", rec.Job.ID, "error", err)
	if p.Outcome == OutcomeRetry || p.Outcome == OutcomeLimited {
		// The log is evidence, not the result: a retry or a limit stop must
		// not turn into a failure because it could not be committed (a worker
		// that stopped before its first push has no branch to commit to).
		p.Files, p.LogPath = nil, ""
		p.Reason += "; log not committed: " + err.Error()
		return nil
	}
	tail, tailWithheld, keep := p.Tail, p.TailWithheld, p.KeepUntil
	if isReview && errors.Is(err, committer.ErrBranchGone) {
		c.prGone(rec, "branch gone", "branch_gone")
		return nil
	}
	if errors.Is(err, committer.ErrTransient) {
		// The remote was unavailable past the committer's retries: not a
		// failure that needs a human. The job hands off to the automatic
		// retry like any named transient cause.
		rec.Job.Cause = Cause{Kind: CausePushTransient, Detail: "remote unavailable after retries", Transient: true, Retry: true}
		*p = retryPlan(rec.Job, "push_transient: remote unavailable after retries")
		p.Tail, p.TailWithheld, p.KeepUntil = tail, tailWithheld, keep
		return nil
	}
	if errors.Is(err, committer.ErrProtected) {
		rec.Job.Cause = Cause{Kind: CauseProtected, Detail: "push rejected by branch protection"}
		*p = failedPlan(rec.Job, "push_protected: branch protection rejected the push and main had not moved; "+
			"check the main ruleset's bypass list for ard's App and run `ard setup --check`: "+err.Error(), p.LogWithheld)
		p.Tail, p.TailWithheld, p.KeepUntil = tail, tailWithheld, keep
		return nil
	}
	if errors.Is(err, committer.ErrMerge) {
		return c.commitConflict(ctx, rec, err, tail, tailWithheld, keep)
	}
	*p = failedPlan(rec.Job, "commit failed: "+err.Error(), p.LogWithheld)
	p.Tail, p.TailWithheld, p.KeepUntil = tail, tailWithheld, keep
	return nil
}

// prGone turns a review's plan into a stale one: its PR was merged or closed,
// or its branch deleted, so there is nothing to commit to and nothing failed.
func (c *Closer) prGone(rec *Record, why, state string) {
	c.d.log().Warn("review.pr_gone", "job", rec.Job.ID, "pr", rec.Job.PR, "issue", rec.Job.Issue,
		"role", rec.Job.Role, "state", state)
	rec.Plan = stalePRPlan(rec.Plan, rec.Job, why)
}

// changedSections returns the owned plan.md headings whose text in the staged
// file differs from the copy at the job's base (absent counts as empty). A
// section the job did not change is left out, so the merge keeps the main
// copy. When either copy cannot be read, every owned section is returned.
func (c *Closer) changedSections(ctx context.Context, rec *Record, staged, planPath string, own []string) []string {
	cur, err := os.ReadFile(staged)
	if err != nil || c.d.BaseFile == nil {
		return own
	}
	base, _, err := c.d.BaseFile(ctx, rec.Job.Worktree, rec.Job.BaseSHA, planPath, maxFileBytes)
	if err != nil {
		return own
	}
	var out []string
	for _, h := range own {
		ct, _ := PlanSection(cur, h)
		bt, _ := PlanSection(base, h)
		if trimEnd(ct) != trimEnd(bt) {
			out = append(out, h)
		}
	}
	return out
}

// commitConflict turns a plan.md merge conflict into needs-human. Like an
// allowlist denial it still commits the redacted log and the controller's usage
// record, and nothing else: neither carries no Merge func, so it cannot hit the conflict again.
func (c *Closer) commitConflict(ctx context.Context, rec *Record, cause error, tail string, tailWithheld bool, keep time.Time) error {
	p := &rec.Plan
	logPath := p.LogPath
	usagePath := fmt.Sprintf(".ard/%d/costs/%s.json", rec.Job.Issue, rec.Job.ID)
	var logFiles []FileRef
	for _, f := range p.Files {
		if (logPath != "" && f.Path == logPath) || f.Path == usagePath {
			logFiles = append(logFiles, f)
		}
	}
	*p = needsHumanPlan(rec.Job, p.Status, "plan.md conflict: "+cause.Error())
	p.Tail, p.TailWithheld, p.KeepUntil = tail, tailWithheld, keep
	if len(logFiles) == 0 {
		return nil
	}
	req := committer.Request{Issue: rec.Job.Issue, Stage: rec.Job.Stage, Role: rec.Job.Role,
		Summary: commitSummary(*p), JobID: rec.Job.ID}
	for _, f := range logFiles {
		req.Files = append(req.Files, committer.File{Path: f.Path, Src: f.Staged})
	}
	res, err := c.d.Committer.Commit(ctx, rec.Job.Branch, req)
	switch {
	case err == nil:
		p.Files, p.LogPath = logFiles, logPath
		rec.SHA, rec.Synthetic = res.SHA, res.Synthetic
		return nil
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		return err
	}
	c.d.log().Warn("closeout: commit log after plan conflict failed", "job", rec.Job.ID, "error", err)
	p.Reason += "; log not committed: " + err.Error()
	return nil
}

func commitSummary(p Plan) string {
	for _, s := range []string{p.Summary, p.Reason} {
		if l := strings.TrimSpace(strings.SplitN(strings.TrimSpace(s), "\n", 2)[0]); l != "" {
			return l
		}
	}
	return "close-out " + string(p.Outcome)
}

// request applies the next labels, grouped by target number.
func (c *Closer) request(ctx context.Context, rec Record) error {
	for _, l := range rec.Plan.Clear {
		if err := c.d.Effects.RemoveLabel(ctx, l.Number, l.Name); err != nil && !errors.Is(err, github.ErrNotFound) {
			return fmt.Errorf("remove %s on #%d: %w", l.Name, l.Number, err)
		}
	}
	return c.addGrouped(ctx, rec.Plan.Requests)
}

func (c *Closer) addGrouped(ctx context.Context, ls []Label) error {
	var order []int
	by := map[int][]string{}
	for _, l := range ls {
		if _, ok := by[l.Number]; !ok {
			order = append(order, l.Number)
		}
		by[l.Number] = append(by[l.Number], l.Name)
	}
	for _, n := range order {
		if err := c.d.Effects.AddLabels(ctx, n, by[n]...); err != nil {
			return fmt.Errorf("add labels on #%d: %w", n, err)
		}
	}
	return nil
}

// comment posts the summary once; the marker makes a replay find it.
func (c *Closer) comment(ctx context.Context, rec *Record) error {
	if rec.Plan.Review != nil {
		return c.postReview(ctx, rec)
	}
	n := rec.Job.target()
	if n > 0 && c.d.Comments != nil {
		cs, err := c.d.Comments.ListComments(ctx, n, time.Time{})
		if err != nil {
			return fmt.Errorf("list comments on #%d: %w", n, err)
		}
		for _, cm := range cs {
			if strings.HasPrefix(cm.Body, markerFor(rec.Job.ID)) {
				rec.CommentID = cm.ID
				return nil
			}
		}
	}
	cm, err := c.d.Effects.CreateComment(ctx, n, RenderComment(*rec, c.d.Repo, c.d.Effects.DryRun()))
	if err != nil {
		return fmt.Errorf("comment on #%d: %w", n, err)
	}
	rec.CommentID = cm.ID
	return nil
}

// postReview posts a review job's summary and findings once: one PR review
// with inline comments, else (GitHub answers 422: a line or the commit is not
// in the PR) one review with every finding in its body, else a plain comment.
// A 422 created nothing, so a replay walks the same chain. Any other error is
// returned and the close-out stays resumable. The marker in the body makes a
// replay after a crash find an earlier post.
func (c *Closer) postReview(ctx context.Context, rec *Record) error {
	j, rp := rec.Job, rec.Plan.Review
	n := j.target()
	if n > 0 && c.d.Comments != nil {
		rs, err := c.d.Comments.ListReviews(ctx, n)
		if err != nil {
			return fmt.Errorf("list reviews on #%d: %w", n, err)
		}
		for _, r := range rs {
			if strings.HasPrefix(r.Body, markerFor(j.ID)) {
				rec.CommentID, rec.ReviewMode = r.ID, ReviewFound
				return nil
			}
		}
		cs, err := c.d.Comments.ListComments(ctx, n, time.Time{})
		if err != nil {
			return fmt.Errorf("list comments on #%d: %w", n, err)
		}
		for _, cm := range cs {
			if strings.HasPrefix(cm.Body, markerFor(j.ID)) {
				rec.CommentID, rec.ReviewMode = cm.ID, ReviewFound
				return nil
			}
		}
	}
	dry := c.d.Effects.DryRun()
	rejected := func(err error) bool {
		var he *github.HTTPError
		return errors.As(err, &he) && he.Status == 422
	}
	inline := inlineComments(rp)
	if len(inline) > 0 {
		rid, err := c.d.Effects.CreateReview(ctx, n, github.ReviewInput{CommitSHA: rp.CommitSHA,
			Body: RenderReview(*rec, c.d.Repo, dry, false), Comments: inline})
		if err == nil {
			rec.CommentID, rec.ReviewMode = rid, ReviewInline
			return nil
		}
		if !rejected(err) {
			return c.postFailed(rec, fmt.Errorf("review on #%d: %w", n, err))
		}
		c.d.log().Warn("closeout.review_inline_rejected", "job", j.ID, "pr", n, "error", err)
	}
	body := RenderReview(*rec, c.d.Repo, dry, len(inline) > 0)
	rid, err := c.d.Effects.CreateReview(ctx, n, github.ReviewInput{CommitSHA: rp.CommitSHA, Body: body})
	if err == nil {
		rec.CommentID, rec.ReviewMode = rid, ReviewBody
		return nil
	}
	if !rejected(err) {
		return c.postFailed(rec, fmt.Errorf("review on #%d: %w", n, err))
	}
	c.d.log().Warn("closeout.review_rejected", "job", j.ID, "pr", n, "error", err)
	cm, err := c.d.Effects.CreateComment(ctx, n, body)
	if err != nil {
		return c.postFailed(rec, fmt.Errorf("comment on #%d: %w", n, err))
	}
	rec.CommentID, rec.ReviewMode = cm.ID, ReviewComment
	return nil
}

// postFailed passes a review-post error on, except for a stale review of a
// gone PR: posting there is best-effort, so the error is logged and dropped.
func (c *Closer) postFailed(rec *Record, err error) error {
	if rp := rec.Plan.Review; rp != nil && rp.PRGone != "" {
		c.d.log().Warn("closeout: review not posted on gone PR", "job", rec.Job.ID, "pr", rec.Job.PR, "error", err)
		return nil
	}
	return err
}

// finish swaps the labels (":running" is removed last, so it marks the commit
// point) and closes the job in state.
func (c *Closer) finish(ctx context.Context, rec Record) error {
	p := rec.Plan
	if err := c.addGrouped(ctx, p.Terminal); err != nil {
		return err
	}
	for _, l := range p.Remove {
		if err := c.d.Effects.RemoveLabel(ctx, l.Number, l.Name); err != nil {
			if p.Bounced && errors.Is(err, github.ErrNotFound) {
				continue
			}
			return fmt.Errorf("remove %s on #%d: %w", l.Name, l.Number, err)
		}
	}
	if p.Outcome == OutcomeWaiting && c.d.AppendEvent != nil && !c.d.Effects.DryRun() {
		data, _ := json.Marshal(map[string][]int{"blockers": p.Blockers})
		ev := state.Event{Kind: state.EventTriageBlocked, JobID: rec.Job.ID, Issue: rec.Job.Issue,
			Stage: rec.Job.Stage, Role: rec.Job.Role, Data: data}
		if err := c.d.AppendEvent(ctx, ev); err != nil {
			c.d.log().Warn("closeout.event_failed", "job", rec.Job.ID, "error", err)
		}
	}
	var cost *float64
	if rec.Job.CostUSD > 0 {
		v := rec.Job.CostUSD
		cost = &v
	}
	keep := p.KeepUntil
	if keep.IsZero() {
		keep = c.d.now().Add(failedKeep)
	}
	var err error
	switch p.Outcome {
	case OutcomeFailed:
		err = c.d.Store.Fail(ctx, rec.Job.ID, clip(p.Reason, maxReasonRunes), keep)
	case OutcomeRetry:
		err = c.d.Store.FailRetry(ctx, rec.Job.ID, clip(p.Reason, maxReasonRunes), keep)
	case OutcomeLimited:
		err = c.d.Store.FailLimited(ctx, rec.Job.ID, clip(p.Reason, maxReasonRunes), keep)
	default:
		err = c.d.Store.Complete(ctx, rec.Job.ID, cost)
	}
	if err != nil {
		return fmt.Errorf("close job in state: %w", err)
	}
	return nil
}

// dropRawLog deletes the unredacted host log once its redacted copy has been
// committed. It is kept, and the keep is logged, when redaction failed or the
// scan flagged it (so a human can inspect it) or when the commit did not
// carry it.
func (c *Closer) dropRawLog(rec Record) {
	j := rec.Job
	committed := map[string]bool{}
	for _, p := range rec.Plan.ExtraLogPaths {
		committed[p] = true
	}
	drop := func(path string, ok bool) {
		if !ok {
			c.d.log().Warn("closeout: raw log kept", "job", j.ID, "path", path, "withheld", rec.Plan.LogWithheld)
			return
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			c.d.log().Warn("closeout: remove raw log", "job", j.ID, "path", path, "error", err)
		}
	}
	if j.LogPath != "" {
		drop(j.LogPath, rec.Plan.LogPath != "")
	}
	for _, extra := range j.ExtraLogs {
		cp, err := redact.CommitPath(rec.Job.Issue, extra)
		drop(extra, err == nil && committed[cp])
	}
}

// TriageRoles returns the triage roles that ran to a closed, done close-out
// for issue. Failed, open and needs-human jobs do not count.
func TriageRoles(ctx context.Context, s interface {
	CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
}, issue int) (map[string]bool, error) {
	jobs, err := s.CloseoutsOf(ctx, issue, StageTriage)
	if err != nil {
		return nil, fmt.Errorf("triage roles of issue %d: %w", issue, err)
	}
	out := map[string]bool{}
	for _, sj := range jobs {
		rec, err := decode(sj)
		if err != nil {
			return nil, err
		}
		if rec.Phase == PhaseClosed && rec.Plan.Outcome == OutcomeDone {
			out[sj.Role] = true
		}
	}
	return out, nil
}
