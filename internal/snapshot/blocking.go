package snapshot

import (
	"sort"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/prgate"
	"github.com/albertcbrown/ard/internal/state"
)

// Blocking-reason codes. The help screen lists them (see Glossary).
const (
	BlockNeedsHuman     = "needs-human"
	BlockNotApproved    = "not-approved"
	BlockAwaiting       = "awaiting-approval"
	BlockTestsFailed    = "tests-failed"
	BlockExecutorFailed = "executor-failed"
	BlockHeld           = "held"
	BlockNeedsApproval  = "needs-approval"
	BlockChecksPending  = "checks-pending"
	BlockReviewsStale   = "reviews-stale"
	BlockReviewsPending = "reviews-pending"
	BlockDiffGuard      = "diff-guard"
	BlockOverPlanBudget = "over_plan_budget"
	BlockWaiting        = "waiting"
)

// diffGuardPrefix starts the fail reason a worker job records when the diff
// guard rejects its change.
const diffGuardPrefix = "diff guard"

// overPlanBudgetMarker is in the diff guard reason when the change is over
// twice its planned size.
const overPlanBudgetMarker = "over_plan_budget"

// BlockReason says why an issue or PR is not moving and what clears it.
type BlockReason struct {
	Code  string
	Text  string
	Clear string // the action that clears it
}

// IssueFacts are the inputs of Blocking, all from controller state.
type IssueFacts struct {
	Labels          []string
	Queued          bool   // in the approval queue
	RequireApproval bool   // config: workers need ard:approved
	FailReason      string // fail reason of the issue's latest failed job
	MergeReason     string // merger or reviewer skip reason for the issue's PR (prgate.Reason*, "checks_pending")
}

// Glossary is the blocking-reason glossary shown on the help screen, in the
// order Blocking tests them.
var Glossary = []BlockReason{
	{BlockHeld, "held by the ard:hold label", "remove ard:hold"},
	{BlockDiffGuard, "the diff guard held the change", "split the change or raise the role's diff_max_lines"},
	{BlockOverPlanBudget, "the change is over twice its planned size", "split the change or re-plan with a larger size"},
	{BlockWaiting, "waiting on issues it is blocked by", "close the blocking issues; if no links are left, remove ard:waiting"},
	{BlockNeedsHuman, "ard gave up and needs a person", "read ard's last comment, fix the cause, remove ard:needs-human"},
	{BlockExecutorFailed, "the executor failed (host or image)", "fix the executor, remove ard:executor:failed"},
	{BlockTestsFailed, "the tests failed on the branch", "fix the tests, remove ard:tests:failed"},
	{BlockNeedsApproval, "the PR touches a protected path", "review the PR and approve it"},
	{BlockAwaiting, "plan ready, waiting for approval", "add ard:approved"},
	{BlockNotApproved, "not approved yet", "add ard:approved"},
	{BlockChecksPending, "required checks have not passed", "wait for the checks or fix them"},
	{BlockReviewsStale, "reviews are for an older head", "wait for the reviewers to run again"},
	{BlockReviewsPending, "reviews are pending", "wait for the reviewers"},
}

func glossary(code string) BlockReason {
	for _, g := range Glossary {
		if g.Code == code {
			return g
		}
	}
	return BlockReason{Code: code}
}

func has(ls []string, want string) bool {
	for _, l := range ls {
		if strings.EqualFold(l, want) {
			return true
		}
	}
	return false
}

// Blocking returns the first blocking reason that applies to the issue, in
// the order of Glossary, and false when nothing blocks it.
func Blocking(f IssueFacts) (BlockReason, bool) {
	switch {
	case has(f.Labels, labels.Hold):
		return glossary(BlockHeld), true
	case has(f.Labels, labels.Waiting) && !has(f.Labels, labels.NeedsHuman):
		return glossary(BlockWaiting), true
	case has(f.Labels, labels.NeedsHuman) && strings.HasPrefix(f.FailReason, diffGuardPrefix) && strings.Contains(f.FailReason, overPlanBudgetMarker):
		return glossary(BlockOverPlanBudget), true
	case has(f.Labels, labels.NeedsHuman) && strings.HasPrefix(f.FailReason, diffGuardPrefix):
		return glossary(BlockDiffGuard), true
	case has(f.Labels, labels.NeedsHuman):
		return glossary(BlockNeedsHuman), true
	case has(f.Labels, labels.ExecutorFailed):
		return glossary(BlockExecutorFailed), true
	case has(f.Labels, labels.TestsFailed):
		return glossary(BlockTestsFailed), true
	case has(f.Labels, labels.NeedsApproval):
		return glossary(BlockNeedsApproval), true
	case f.Queued:
		return glossary(BlockAwaiting), true
	case f.RequireApproval && !has(f.Labels, labels.Approved) && wantsWorker(f.Labels):
		return glossary(BlockNotApproved), true
	}
	switch r := f.MergeReason; {
	case r == prgate.ReasonStale:
		return glossary(BlockReviewsStale), true
	case r == prgate.ReasonPending || r == prgate.ReasonRunning || r == prgate.ReasonNoReviews:
		return glossary(BlockReviewsPending), true
	case strings.Contains(r, "check"):
		return glossary(BlockChecksPending), true
	}
	return BlockReason{}, false
}

func wantsWorker(ls []string) bool {
	for _, l := range ls {
		if p, ok := labels.Parse(l); ok && p.Stage == labels.StageWorker && p.State == labels.StateRequest {
			return true
		}
	}
	return false
}

// TimelineEntry is one job of an issue, newest first in IssueDetail.
type TimelineEntry struct {
	JobID   string
	Stage   string
	Role    string
	Status  string
	Attempt int
	Cause   string // the fail reason; "" for a job that did not fail
	RetryOf string
	CostUSD *float64
	PR      int // the job's pull request; 0 when none
	// StartedAt is the job creation time; Duration is zero while it runs.
	StartedAt time.Time
	Duration  time.Duration
}

// Closeout is ard's last close-out for an issue, from the job record.
type Closeout struct {
	JobID  string
	Phase  string // close-out phase reached
	Status string
	Reason string // fail reason; "" when the job did not fail
}

// Timeline builds the timeline of one issue from its jobs (any order); it
// returns the entries oldest first and the last close-out.
func Timeline(jobs []state.Job) ([]TimelineEntry, Closeout) {
	jobs = append([]state.Job(nil), jobs...)
	sort.SliceStable(jobs, func(i, k int) bool { return jobs[i].CreatedAt.Before(jobs[k].CreatedAt) })
	var out []TimelineEntry
	var last state.Job
	for _, j := range jobs {
		var d time.Duration
		if !j.EndedAt.IsZero() && j.EndedAt.After(j.CreatedAt) {
			d = j.EndedAt.Sub(j.CreatedAt)
		}
		out = append(out, TimelineEntry{StartedAt: j.CreatedAt, Duration: d, JobID: j.ID, Stage: j.Stage, Role: j.Role, Status: string(j.Status),
			Attempt: j.Attempt, Cause: j.FailReason, RetryOf: j.RetryOf, CostUSD: j.CostUSD, PR: j.PR})
		if last.ID == "" || j.CreatedAt.After(last.CreatedAt) {
			last = j
		}
	}
	if last.ID == "" {
		return nil, Closeout{}
	}
	return out, Closeout{JobID: last.ID, Phase: last.CloseoutPhase, Status: string(last.Status), Reason: last.FailReason}
}

// waitingText is the status line for an issue waiting on blockers:
// "waiting #741,#745". Only open or unreadable blockers are listed.
func waitingText(bs []Blocker) string {
	var names []string
	for _, b := range bs {
		if b.State != "closed" {
			names = append(names, b.Name)
		}
	}
	if len(names) == 0 {
		return "waiting on dependencies"
	}
	return "waiting " + strings.Join(names, ",")
}
