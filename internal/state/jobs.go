package state

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/albertcbrown/ard/internal/state/sqlitex"
)

// Status is a job's lifecycle state.
type Status string

// StatusRunning, StatusDone and StatusFailed are the values a Job's Status takes: a job is running until it closes out as done or failed.
const (
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
)

// roleRE mirrors the role-name pattern of the config package (#11); keep in sync.
var roleRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

var stages = map[string]bool{"scanner": true, "triage": true, "worker": true, "review": true}

// Job is one claimed unit of work.
type Job struct {
	ID            string
	Stage, Role   string
	Issue, PR     int // Issue is 0 only for stage scanner; PR 0 means none
	Status        Status
	Attempt       int
	Handle        json.RawMessage // opaque executor handle (#18)
	CloseoutPhase string
	CloseoutPlan  json.RawMessage
	FailReason    string
	KeepUntil     time.Time
	CleanedAt     time.Time
	CostUSD       *float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
	EndedAt       time.Time
	// Branch is the branch close-out commits to (worker and review jobs).
	Branch string
	// RetryOf is the id of the failed job this job is the automatic retry of.
	RetryOf string
	// AutoRetry is true when this failed job handed off to one automatic retry.
	AutoRetry bool
	// KillReason is why the Reaper killed the job, set before the kill.
	KillReason string
	// LimitStop is true when this failed job stopped at a usage limit. It is
	// not a failure and uses up no retry: count failures by the "failure"
	// event, not the status.
	LimitStop bool
	// AfterLimit is the id of the usage-limited job this job re-runs.
	AfterLimit string
	// PendingPR is the close-out of a worker job whose branch was pushed but
	// whose pull request could not be opened; nil when there is none.
	PendingPR json.RawMessage
}

// PendingPR is what a worker job records when it pushed its branch and could
// not open the PR: enough to open it later without the agent. Title, Body and
// Summary are already redacted and sanitised. Result is the close-out's
// worker result (opaque here).
type PendingPR struct {
	Branch  string
	Head    string
	Title   string
	Body    string
	Summary string
	Result  json.RawMessage
}

// NewJob describes a claim. Data goes on the claim event.
type NewJob struct {
	Stage, Role string
	Issue, PR   int
	Branch      string // branch close-out commits to; "" for triage
	Data        json.RawMessage
}

const jobCols = `id, stage, role, issue, pr, status, attempt, handle, closeout_phase, closeout_plan,
	fail_reason, keep_until, cleaned_at, cost_usd, created_at, updated_at, ended_at,
	branch, retry_of, auto_retry, kill_reason, limit_stop, after_limit, pending_pr`

type scanner interface{ Scan(dest ...any) error }

func scanJob(r scanner) (Job, error) {
	var j Job
	var pr, keep, cleaned, ended sql.NullInt64
	var handle, phase, plan, reason, branch, retryOf, killReason, afterLimit, pending sql.NullString
	var autoRetry, limitStop int
	var cost sql.NullFloat64
	var created, updated int64
	if err := r.Scan(&j.ID, &j.Stage, &j.Role, &j.Issue, &pr, &j.Status, &j.Attempt, &handle, &phase, &plan,
		&reason, &keep, &cleaned, &cost, &created, &updated, &ended,
		&branch, &retryOf, &autoRetry, &killReason, &limitStop, &afterLimit, &pending); err != nil {
		return Job{}, err
	}
	j.PR = int(pr.Int64)
	if handle.Valid {
		j.Handle = json.RawMessage(handle.String)
	}
	j.CloseoutPhase = phase.String
	if plan.Valid {
		j.CloseoutPlan = json.RawMessage(plan.String)
	}
	j.FailReason = reason.String
	j.KeepUntil, j.CleanedAt, j.EndedAt = sqlitex.FromUnix(keep), sqlitex.FromUnix(cleaned), sqlitex.FromUnix(ended)
	if cost.Valid {
		c := cost.Float64
		j.CostUSD = &c
	}
	j.Branch, j.RetryOf, j.KillReason, j.AutoRetry = branch.String, retryOf.String, killReason.String, autoRetry != 0
	j.LimitStop, j.AfterLimit = limitStop != 0, afterLimit.String
	if pending.Valid {
		j.PendingPR = json.RawMessage(pending.String)
	}
	j.CreatedAt = time.Unix(created, 0).UTC()
	j.UpdatedAt = time.Unix(updated, 0).UTC()
	return j, nil
}

func (n NewJob) validate() error {
	if !stages[n.Stage] {
		return fmt.Errorf("invalid stage %q", n.Stage)
	}
	if !roleRE.MatchString(n.Role) {
		return fmt.Errorf("invalid role %q", n.Role)
	}
	if n.Stage == "scanner" && n.Issue != 0 {
		return fmt.Errorf("scanner job must have issue 0, got %d", n.Issue)
	}
	if n.Stage != "scanner" && n.Issue <= 0 {
		return fmt.Errorf("%s job needs a positive issue, got %d", n.Stage, n.Issue)
	}
	if len(n.Data) > 0 && !json.Valid(n.Data) {
		return fmt.Errorf("claim data is not valid JSON")
	}
	return nil
}

// CreateJob is the claim record: in one transaction it mints the ULID,
// inserts a running job with attempt 0 and appends a "claim" event.
//
// If the newest earlier job with the same stage, role and issue stopped at a
// usage limit (limit_stop = 1) that no job re-runs yet, the new job is its
// re-run: after_limit points at it and retry_of is copied from it. A limit
// stop therefore neither uses up nor grants the automatic retry: a fresh job's
// limit stop leaves its one retry unused, and the limit stop of an automatic
// retry leaves its re-run still linked to the original, so it gets no second
// retry.
//
// Otherwise, if the newest earlier job that failed into an automatic retry
// (auto_retry = 1) is referenced by no job yet, the new job is that retry and
// its retry_of points at it. Any other claim, including a human retry after a
// plain failure, has retry_of unset. Only the first claim after a handoff or
// a limit stop is linked.
func (s *Store) CreateJob(ctx context.Context, n NewJob) (Job, error) {
	if err := n.validate(); err != nil {
		return Job{}, fmt.Errorf("create job: %w", err)
	}
	id, err := s.newID()
	if err != nil {
		return Job{}, err
	}
	now := s.now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Job{}, fmt.Errorf("create job: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var pr any
	if n.PR != 0 {
		pr = n.PR
	}
	var branch any
	if n.Branch != "" {
		branch = n.Branch
	}
	var prevID string
	var prevRetryOf sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT p.id, p.retry_of FROM jobs p
		WHERE p.stage = ? AND p.role = ? AND p.issue = ?
		ORDER BY p.created_at DESC, p.id DESC LIMIT 1`, n.Stage, n.Role, n.Issue).Scan(&prevID, &prevRetryOf)
	var afterLimit, retryOf any
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return Job{}, fmt.Errorf("claim %s/%s issue %d: find previous job: %w", n.Stage, n.Role, n.Issue, err)
	default:
		var limited int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs p WHERE p.id = ? AND p.status = 'failed' AND p.limit_stop = 1
			AND NOT EXISTS (SELECT 1 FROM jobs c WHERE c.after_limit = p.id)`, prevID).Scan(&limited); err != nil {
			return Job{}, fmt.Errorf("claim %s/%s issue %d: check limit stop: %w", n.Stage, n.Role, n.Issue, err)
		}
		if limited > 0 {
			afterLimit = prevID
			if prevRetryOf.Valid {
				retryOf = prevRetryOf.String
			}
		}
	}
	retryExpr := `(SELECT p.id FROM jobs p WHERE p.stage = ? AND p.role = ? AND p.issue = ? AND p.auto_retry = 1
		     AND p.status = 'failed' AND NOT EXISTS (SELECT 1 FROM jobs c WHERE c.retry_of = p.id)
		   ORDER BY p.created_at DESC, p.id DESC LIMIT 1)`
	args := []any{id, n.Stage, n.Role, n.Issue, pr, branch}
	if afterLimit != nil {
		retryExpr = `?`
		args = append(args, retryOf)
	} else {
		args = append(args, n.Stage, n.Role, n.Issue)
	}
	args = append(args, afterLimit, now.Unix(), now.Unix())
	if _, err := tx.ExecContext(ctx, `INSERT INTO jobs(id, stage, role, issue, pr, status, attempt, branch, retry_of, after_limit, created_at, updated_at)
		VALUES(?,?,?,?,?,'running',0,?,`+retryExpr+`,?,?,?)`, args...); err != nil {
		if isUnique(err) {
			return Job{}, fmt.Errorf("claim %s/%s issue %d: %w", n.Stage, n.Role, n.Issue, ErrConflict)
		}
		return Job{}, fmt.Errorf("claim %s/%s issue %d: %w", n.Stage, n.Role, n.Issue, err)
	}
	if err := insertEvent(ctx, tx, Event{At: now, Kind: EventClaim, JobID: id, Issue: n.Issue, Stage: n.Stage, Role: n.Role, Data: n.Data}); err != nil {
		return Job{}, err
	}
	if err := tx.Commit(); err != nil {
		return Job{}, fmt.Errorf("claim job %s: commit: %w", id, err)
	}
	return s.Job(ctx, id)
}

// Job returns the job with id, or ErrNotFound.
func (s *Store) Job(ctx context.Context, id string) (Job, error) {
	j, err := scanJob(s.db.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, fmt.Errorf("job %s: %w", id, ErrNotFound)
	}
	if err != nil {
		return Job{}, fmt.Errorf("read job %s: %w", id, err)
	}
	return j, nil
}

// RunningJob returns the running job for stage, role and issue, or ErrNotFound.
func (s *Store) RunningJob(ctx context.Context, stage, role string, issue int) (Job, error) {
	j, err := scanJob(s.db.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE stage = ? AND role = ? AND issue = ? AND status = 'running'`, stage, role, issue))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, fmt.Errorf("running job %s/%s issue %d: %w", stage, role, issue, ErrNotFound)
	}
	if err != nil {
		return Job{}, fmt.Errorf("read running job %s/%s issue %d: %w", stage, role, issue, err)
	}
	return j, nil
}

// RunningJobs returns all running jobs ordered by created_at, id.
func (s *Store) RunningJobs(ctx context.Context) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE status = 'running' ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list running jobs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, fmt.Errorf("scan running job: %w", err)
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list running jobs: %w", err)
	}
	return out, nil
}

func (s *Store) update(ctx context.Context, op, id, set string, args ...any) error {
	args = append(append([]any{}, args...), s.now().Unix(), id)
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET `+set+`, updated_at = ? WHERE id = ?`, args...)
	if err != nil {
		return fmt.Errorf("%s %s: %w", op, id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("%s %s: %w", op, id, ErrNotFound)
	}
	return nil
}

func nullJSON(b json.RawMessage) (any, error) {
	if len(b) == 0 {
		return nil, nil
	}
	if !json.Valid(b) {
		return nil, fmt.Errorf("not valid JSON")
	}
	return string(b), nil
}

// SetHandle stores the opaque executor handle.
func (s *Store) SetHandle(ctx context.Context, id string, h json.RawMessage) error {
	v, err := nullJSON(h)
	if err != nil {
		return fmt.Errorf("set handle %s: %w", id, err)
	}
	return s.update(ctx, "set handle", id, `handle = ?`, v)
}

// SetBranch records the branch a running worker job commits to, once the loop
// has pushed it. Close-out reads it back from the job row. A job that is not
// running, or does not exist, is ErrNotFound.
func (s *Store) SetBranch(ctx context.Context, id, branch string) error {
	if branch == "" {
		return fmt.Errorf("set branch %s: empty branch", id)
	}
	return s.updateRunning(ctx, "set branch", id, `branch = ?`, branch)
}

// SetPR records the pull request of a running worker job. A job that is not
// running, or does not exist, is ErrNotFound.
func (s *Store) SetPR(ctx context.Context, id string, pr int) error {
	if pr <= 0 {
		return fmt.Errorf("set pr %s: pr must be positive", id)
	}
	return s.updateRunning(ctx, "set pr", id, `pr = ?`, pr)
}

// SetPendingPR records, on a running worker job, that its branch is pushed and
// only the pull request is missing. A job that is not running, or does not
// exist, is ErrNotFound.
func (s *Store) SetPendingPR(ctx context.Context, id string, p PendingPR) error {
	if p.Branch == "" || p.Head == "" {
		return fmt.Errorf("set pending pr %s: branch and head are required", id)
	}
	b, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("set pending pr %s: %w", id, err)
	}
	return s.updateRunning(ctx, "set pending pr", id, `pending_pr = ?`, string(b))
}

// LatestPendingPR returns the newest worker job of the issue and role other
// than except (the caller's own job) and its recorded pending PR. ok is false
// when that job has none: a newer job supersedes an older record.
func (s *Store) LatestPendingPR(ctx context.Context, issue int, role, except string) (Job, PendingPR, bool, error) {
	j, err := scanJob(s.db.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE stage = 'worker' AND role = ? AND issue = ? AND id <> ? AND status <> 'running'
		ORDER BY created_at DESC, id DESC LIMIT 1`, role, issue, except))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, PendingPR{}, false, nil
	}
	if err != nil {
		return Job{}, PendingPR{}, false, fmt.Errorf("latest worker job %s issue %d: %w", role, issue, err)
	}
	if len(j.PendingPR) == 0 {
		return j, PendingPR{}, false, nil
	}
	var p PendingPR
	if err := json.Unmarshal(j.PendingPR, &p); err != nil {
		return j, PendingPR{}, false, fmt.Errorf("pending pr of %s: %w", j.ID, err)
	}
	return j, p, true, nil
}

func (s *Store) updateRunning(ctx context.Context, op, id, set string, args ...any) error {
	args = append(append([]any{}, args...), s.now().Unix(), id)
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET `+set+`, updated_at = ? WHERE id = ? AND status = 'running'`, args...)
	if err != nil {
		return fmt.Errorf("%s %s: %w", op, id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("%s %s: %w", op, id, ErrNotFound)
	}
	return nil
}

// SetCloseout records the close-out phase; a nil plan keeps the stored one.
func (s *Store) SetCloseout(ctx context.Context, id, phase string, plan json.RawMessage) error {
	v, err := nullJSON(plan)
	if err != nil {
		return fmt.Errorf("set closeout %s: %w", id, err)
	}
	if phase != "closed" {
		return s.update(ctx, "set closeout", id, `closeout_phase = ?, closeout_plan = COALESCE(?, closeout_plan)`, phase, v)
	}
	// Reaching "closed" marks the issue's cost table dirty in the same
	// transaction, so a closed job always leaves its table to be written.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set closeout %s: begin: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	now := s.now().Unix()
	res, err := tx.ExecContext(ctx, `UPDATE jobs SET closeout_phase = ?, closeout_plan = COALESCE(?, closeout_plan), updated_at = ? WHERE id = ?`, phase, v, now, id)
	if err != nil {
		return fmt.Errorf("set closeout %s: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("set closeout %s: %w", id, ErrNotFound)
	}
	if _, err := tx.ExecContext(ctx, markCostTable, now, id); err != nil {
		return fmt.Errorf("set closeout %s: mark cost table: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set closeout %s: commit: %w", id, err)
	}
	return nil
}

// OpenCloseouts returns the jobs whose close-out has started but not finished
// (phase set and not "closed"), oldest first. serve startup and the Reaper
// resume them.
func (s *Store) OpenCloseouts(ctx context.Context) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE closeout_phase IS NOT NULL AND closeout_phase NOT IN ('', 'closed') ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list open closeouts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, fmt.Errorf("scan open closeout: %w", err)
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list open closeouts: %w", err)
	}
	return out, nil
}

// CloseoutsOf returns the jobs of an issue and stage that have a stored
// close-out record, oldest first. The worker loop reads the reviewers the lead
// deferred from them.
func (s *Store) CloseoutsOf(ctx context.Context, issue int, stage string) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE issue = ? AND stage = ? AND closeout_plan IS NOT NULL ORDER BY created_at, id`, issue, stage)
	if err != nil {
		return nil, fmt.Errorf("list closeouts of issue %d: %w", issue, err)
	}
	defer func() { _ = rows.Close() }()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, fmt.Errorf("scan closeout: %w", err)
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list closeouts of issue %d: %w", issue, err)
	}
	return out, nil
}

// Attempt is one execution attempt of a job.
type Attempt struct {
	JobID     string
	N         int
	StartedAt time.Time
	EndedAt   time.Time
	ExitCode  *int
	Cause     string
	Transient bool
	CostUSD   *float64
}

// AttemptEnd records how an attempt finished.
type AttemptEnd struct {
	ExitCode  *int
	Cause     string
	Transient bool
	CostUSD   *float64
}

// StartAttempt increments jobs.attempt and inserts the attempt row. Call it
// exactly once per job: every retry, automatic or human, is a new job with its
// own id (CreateJob) and starts at attempt 1.
func (s *Store) StartAttempt(ctx context.Context, id string) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("start attempt %s: begin: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	now := s.now().Unix()
	var n int
	err = tx.QueryRowContext(ctx, `UPDATE jobs SET attempt = attempt + 1, updated_at = ?
		WHERE id = ? AND status = 'running' RETURNING attempt`, now, id).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		var st string
		if e := tx.QueryRowContext(ctx, `SELECT status FROM jobs WHERE id = ?`, id).Scan(&st); errors.Is(e, sql.ErrNoRows) {
			return 0, fmt.Errorf("start attempt %s: %w", id, ErrNotFound)
		}
		return 0, fmt.Errorf("start attempt %s: %w", id, ErrNotRunning)
	}
	if err != nil {
		return 0, fmt.Errorf("start attempt %s: %w", id, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO attempts(job_id, n, started_at) VALUES(?,?,?)`, id, n, now); err != nil {
		return 0, fmt.Errorf("start attempt %s: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("start attempt %s: commit: %w", id, err)
	}
	return n, nil
}

// EndAttempt records the outcome of attempt n; ErrNotFound if it does not exist.
func (s *Store) EndAttempt(ctx context.Context, id string, n int, e AttemptEnd) error {
	var code, cause, cost any
	if e.ExitCode != nil {
		code = *e.ExitCode
	}
	if e.Cause != "" {
		cause = e.Cause
	}
	if e.CostUSD != nil {
		cost = *e.CostUSD
	}
	res, err := s.db.ExecContext(ctx, `UPDATE attempts SET ended_at = ?, exit_code = ?, cause = ?, transient = ?, cost_usd = ?
		WHERE job_id = ? AND n = ?`, s.now().Unix(), code, cause, e.Transient, cost, id, n)
	if err != nil {
		return fmt.Errorf("end attempt %s#%d: %w", id, n, err)
	}
	if c, _ := res.RowsAffected(); c == 0 {
		return fmt.Errorf("end attempt %s#%d: %w", id, n, ErrNotFound)
	}
	return nil
}

// Attempts returns the attempts of a job in order.
func (s *Store) Attempts(ctx context.Context, id string) ([]Attempt, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT n, started_at, ended_at, exit_code, cause, transient, cost_usd
		FROM attempts WHERE job_id = ? ORDER BY n`, id)
	if err != nil {
		return nil, fmt.Errorf("list attempts %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	var out []Attempt
	for rows.Next() {
		a := Attempt{JobID: id}
		var started int64
		var ended, code sql.NullInt64
		var cause sql.NullString
		var cost sql.NullFloat64
		if err := rows.Scan(&a.N, &started, &ended, &code, &cause, &a.Transient, &cost); err != nil {
			return nil, fmt.Errorf("scan attempt: %w", err)
		}
		a.StartedAt = time.Unix(started, 0).UTC()
		a.EndedAt = sqlitex.FromUnix(ended)
		if code.Valid {
			c := int(code.Int64)
			a.ExitCode = &c
		}
		a.Cause = cause.String
		if cost.Valid {
			c := cost.Float64
			a.CostUSD = &c
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list attempts %s: %w", id, err)
	}
	return out, nil
}

// endMark says how a failed job hands off: nowhere (a plain failure), to one
// automatic retry, or to a re-run after a usage limit.
type endMark int

const (
	markNone endMark = iota
	markAutoRetry
	markLimitStop
)

// finish moves a running job to a terminal status with its event. Repeating the
// same transition is a no-op; any other non-running status is ErrNotRunning.
func (s *Store) finish(ctx context.Context, op, id string, to Status, kind, reason string, keep time.Time, cost *float64, mark endMark) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s %s: begin: %w", op, id, err)
	}
	defer func() { _ = tx.Rollback() }()
	j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s %s: %w", op, id, ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("%s %s: %w", op, id, err)
	}
	if j.Status == to {
		return nil
	}
	if j.Status != StatusRunning {
		return fmt.Errorf("%s %s: %w", op, id, ErrNotRunning)
	}
	now := s.now()
	var c, r any
	if cost != nil {
		c = *cost
	}
	if reason != "" {
		r = reason
	}
	retry, limited := 0, 0
	switch mark {
	case markAutoRetry:
		retry = 1
	case markLimitStop:
		limited = 1
	}
	if _, err := tx.ExecContext(ctx, `UPDATE jobs SET status = ?, cost_usd = COALESCE(?, cost_usd), fail_reason = ?,
		keep_until = ?, ended_at = ?, updated_at = ?, auto_retry = ?, limit_stop = ? WHERE id = ?`,
		string(to), c, r, sqlitex.ToUnix(keep), now.Unix(), now.Unix(), retry, limited, id); err != nil {
		return fmt.Errorf("%s %s: %w", op, id, err)
	}
	var data json.RawMessage
	if reason != "" {
		data, _ = json.Marshal(map[string]string{"reason": reason})
	}
	if err := insertEvent(ctx, tx, Event{At: now, Kind: kind, JobID: id, Issue: j.Issue, Stage: j.Stage, Role: j.Role, Data: data}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s %s: commit: %w", op, id, err)
	}
	return nil
}

// Complete marks the job done and appends a "closeout" event.
func (s *Store) Complete(ctx context.Context, id string, costUSD *float64) error {
	return s.finish(ctx, "complete job", id, StatusDone, EventCloseout, "", time.Time{}, costUSD, markNone)
}

// Fail marks the job failed, records keep_until and appends a "failure" event.
func (s *Store) Fail(ctx context.Context, id, reason string, keepUntil time.Time) error {
	return s.finish(ctx, "fail job", id, StatusFailed, EventFailure, reason, keepUntil, nil, markNone)
}

// FailRetry is Fail for a job that hands off to one automatic retry: it also
// sets auto_retry = 1 and appends a "retry" event instead of "failure". The
// next claim of the same stage, role and issue becomes the retry (CreateJob).
func (s *Store) FailRetry(ctx context.Context, id, reason string, keepUntil time.Time) error {
	return s.finish(ctx, "fail job for retry", id, StatusFailed, EventRetry, reason, keepUntil, nil, markAutoRetry)
}

// FailLimited is Fail for a job that stopped at a usage limit: status stays
// failed (so the CHECK constraint needs no table rebuild), limit_stop is set
// and a "usage_limit" event is appended instead of "failure". It uses up no
// retry; the next claim of the same stage, role and issue re-runs it
// (CreateJob).
func (s *Store) FailLimited(ctx context.Context, id, reason string, keepUntil time.Time) error {
	return s.finish(ctx, "fail job for usage limit", id, StatusFailed, EventUsageLimit, reason, keepUntil, nil, markLimitStop)
}

// SetKillReason records why the Reaper is about to kill a running job. The
// first reason wins. It appends a "kill" event. ErrNotRunning once the job
// has ended.
func (s *Store) SetKillReason(ctx context.Context, id, reason string) error {
	if reason == "" {
		return fmt.Errorf("set kill reason %s: empty reason", id)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set kill reason %s: begin: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("set kill reason %s: %w", id, ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("set kill reason %s: %w", id, err)
	}
	if j.Status != StatusRunning {
		return fmt.Errorf("set kill reason %s: %w", id, ErrNotRunning)
	}
	now := s.now()
	if _, err := tx.ExecContext(ctx, `UPDATE jobs SET kill_reason = COALESCE(kill_reason, ?), updated_at = ? WHERE id = ?`,
		reason, now.Unix(), id); err != nil {
		return fmt.Errorf("set kill reason %s: %w", id, err)
	}
	data, _ := json.Marshal(map[string]string{"reason": reason})
	if err := insertEvent(ctx, tx, Event{At: now, Kind: EventKill, JobID: id, Issue: j.Issue, Stage: j.Stage, Role: j.Role, Data: data}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set kill reason %s: commit: %w", id, err)
	}
	return nil
}

// DefaultKeep is how long an ended job's worktree and host files are kept
// when it has no keep_until.
const DefaultKeep = 24 * time.Hour

// Expired returns up to limit ended jobs that were not cleaned up and whose
// keep time (keep_until, or ended_at + DefaultKeep) is at or before now,
// oldest first.
func (s *Store) Expired(ctx context.Context, now time.Time, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE status != 'running' AND cleaned_at IS NULL
		  AND COALESCE(keep_until, ended_at + ?) <= ?
		ORDER BY COALESCE(keep_until, ended_at + ?), id LIMIT ?`,
		int64(DefaultKeep/time.Second), now.Unix(), int64(DefaultKeep/time.Second), limit)
	if err != nil {
		return nil, fmt.Errorf("list expired jobs: %w", err)
	}
	return collectJobs(rows, "expired")
}

// ExtendKeep moves an ended job's keep time to until.
func (s *Store) ExtendKeep(ctx context.Context, id string, until time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET keep_until = ?, updated_at = ? WHERE id = ? AND status != 'running'`,
		until.Unix(), s.now().Unix(), id)
	if err != nil {
		return fmt.Errorf("extend keep %s: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("extend keep %s: %w", id, ErrNotFound)
	}
	return nil
}

// MarkCleaned records that the job's worktree and host files are gone. It is
// idempotent: the first time wins.
func (s *Store) MarkCleaned(ctx context.Context, id string) error {
	return s.update(ctx, "mark cleaned", id, `cleaned_at = COALESCE(cleaned_at, ?)`, s.now().Unix())
}

// EndedSince returns the jobs that ended at or after since.
func (s *Store) EndedSince(ctx context.Context, since time.Time) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE status != 'running' AND ended_at >= ? ORDER BY ended_at, id`, since.Unix())
	if err != nil {
		return nil, fmt.Errorf("list jobs ended since %s: %w", since.UTC().Format(time.RFC3339), err)
	}
	return collectJobs(rows, "ended")
}

// IssueJobStats summarises the jobs run on one issue (scanner jobs excluded).
// PR is the PR of the newest job that has one; 0 means none.
type IssueJobStats struct {
	FirstAt time.Time
	ByStage map[string]int
	Total   int
	PR      int
}

// IssueJobStats returns the first job time, the job count per stage and the
// newest PR of the jobs on issue.
func (s *Store) IssueJobStats(ctx context.Context, issue int) (IssueJobStats, error) {
	out := IssueJobStats{ByStage: map[string]int{}}
	rows, err := s.db.QueryContext(ctx, `SELECT stage, COUNT(*), MIN(created_at) FROM jobs
		WHERE issue = ? AND stage != 'scanner' GROUP BY stage`, issue)
	if err != nil {
		return out, fmt.Errorf("job stats for issue %d: %w", issue, err)
	}
	defer func() { _ = rows.Close() }()
	var first int64
	for rows.Next() {
		var stage string
		var n int
		var min int64
		if err := rows.Scan(&stage, &n, &min); err != nil {
			return out, fmt.Errorf("scan job stats for issue %d: %w", issue, err)
		}
		out.ByStage[stage] = n
		out.Total += n
		if first == 0 || min < first {
			first = min
		}
	}
	if err := rows.Err(); err != nil {
		return out, fmt.Errorf("job stats for issue %d: %w", issue, err)
	}
	if first > 0 {
		out.FirstAt = time.Unix(first, 0).UTC()
	}
	var pr sql.NullInt64
	err = s.db.QueryRowContext(ctx, `SELECT pr FROM jobs WHERE issue = ? AND stage != 'scanner' AND pr > 0
		ORDER BY created_at DESC, id DESC LIMIT 1`, issue).Scan(&pr)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return out, fmt.Errorf("job stats PR for issue %d: %w", issue, err)
	}
	out.PR = int(pr.Int64)
	return out, nil
}

// JobCounts counts ended jobs by outcome: Done is every ended job that is not
// failed.
type JobCounts struct{ Done, Failed int }

// CountEndedSince counts the jobs that ended in [since, until), per (stage, role).
func (s *Store) CountEndedSince(ctx context.Context, since, until time.Time) (map[RoleKey]JobCounts, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT stage, role, status, COUNT(*) FROM jobs
		WHERE status != 'running' AND ended_at >= ? AND ended_at < ? GROUP BY stage, role, status`,
		since.Unix(), until.Unix())
	if err != nil {
		return nil, fmt.Errorf("count jobs ended in window: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[RoleKey]JobCounts{}
	for rows.Next() {
		var k RoleKey
		var status string
		var n int
		if err := rows.Scan(&k.Stage, &k.Role, &status, &n); err != nil {
			return nil, fmt.Errorf("count ended jobs: %w", err)
		}
		c := out[k]
		if status == string(StatusFailed) {
			c.Failed += n
		} else {
			c.Done += n
		}
		out[k] = c
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("count ended jobs: %w", err)
	}
	return out, nil
}

func collectJobs(rows *sql.Rows, what string) ([]Job, error) {
	defer func() { _ = rows.Close() }()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, fmt.Errorf("scan %s job: %w", what, err)
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list %s jobs: %w", what, err)
	}
	return out, nil
}

// RecentJobs returns the newest limit jobs that belong to an issue (scanner
// runs are left out), newest first. It is a read-only query for the command
// center's per-issue timeline.
func (s *Store) RecentJobs(ctx context.Context, limit int) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE issue > 0 ORDER BY created_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list recent jobs: %w", err)
	}
	return collectJobs(rows, "recent")
}

// IssueJobs returns every job of one issue, oldest first, with no cap
// (RecentJobs loses older jobs of a long-lived issue). It returns nil for an
// issue number that is not positive.
func (s *Store) IssueJobs(ctx context.Context, issue int) ([]Job, error) {
	if issue <= 0 {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE issue = ? ORDER BY created_at ASC, id ASC`, issue)
	if err != nil {
		return nil, fmt.Errorf("list issue jobs: %w", err)
	}
	return collectJobs(rows, "issue")
}

// ScannerJobs returns the newest limit jobs of stage scanner and the given
// role, newest first. It is a read-only query for the scanner page.
func (s *Store) ScannerJobs(ctx context.Context, role string, limit int) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs
		WHERE stage = 'scanner' AND role = ? ORDER BY created_at DESC, id DESC LIMIT ?`, role, limit)
	if err != nil {
		return nil, fmt.Errorf("list scanner jobs: %w", err)
	}
	return collectJobs(rows, "scanner")
}

// RoleDurations returns how long the last limit ended jobs of a role ran
// (ended_at minus created_at), newest first. Jobs that stopped at a usage
// limit are left out: they did not run to completion. It is the sample for
// the command center's ETAs.
func (s *Store) RoleDurations(ctx context.Context, k RoleKey, limit int) ([]time.Duration, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT ended_at - created_at FROM jobs
		WHERE stage = ? AND role = ? AND status != 'running' AND ended_at IS NOT NULL AND ended_at > 0
		AND limit_stop = 0 ORDER BY ended_at DESC, id DESC LIMIT ?`, k.Stage, k.Role, limit)
	if err != nil {
		return nil, fmt.Errorf("list durations of %s:%s: %w", k.Stage, k.Role, err)
	}
	defer func() { _ = rows.Close() }()
	var out []time.Duration
	for rows.Next() {
		var secs int64
		if err := rows.Scan(&secs); err != nil {
			return nil, fmt.Errorf("scan duration of %s:%s: %w", k.Stage, k.Role, err)
		}
		out = append(out, time.Duration(max(0, secs))*time.Second)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list durations of %s:%s: %w", k.Stage, k.Role, err)
	}
	return out, nil
}

// PRJob is a non-scanner job that carried a pull request. Opened is the job's
// end time, the closest recorded moment of "PR opened" (no PR-opened timestamp
// is stored). FirstTriageAt is the creation time of the issue's first triage
// job, the closest recorded moment of "entered ard:pending"; zero when the
// issue has no triage job.
type PRJob struct {
	Issue, PR     int
	Opened        time.Time
	FirstTriageAt time.Time
}

// PRJobsBetween returns the non-scanner jobs with a PR that ended in [from, to),
// oldest first.
func (s *Store) PRJobsBetween(ctx context.Context, from, to time.Time) ([]PRJob, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT j.issue, j.pr, j.ended_at,
		COALESCE((SELECT MIN(t.created_at) FROM jobs t WHERE t.issue = j.issue AND t.stage = 'triage'), 0)
		FROM jobs j WHERE j.stage != 'scanner' AND j.pr > 0 AND j.ended_at >= ? AND j.ended_at < ?
		ORDER BY j.ended_at, j.id`, from.Unix(), to.Unix())
	if err != nil {
		return nil, fmt.Errorf("pr jobs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []PRJob
	for rows.Next() {
		var p PRJob
		var ended, triage int64
		if err := rows.Scan(&p.Issue, &p.PR, &ended, &triage); err != nil {
			return nil, fmt.Errorf("pr jobs: %w", err)
		}
		p.Opened = time.Unix(ended, 0).UTC()
		if triage > 0 {
			p.FirstTriageAt = time.Unix(triage, 0).UTC()
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
