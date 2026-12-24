package agentjob

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/modelauth"
)

const (
	// minNudgeTime is the least job time that must be left for a nudge.
	minNudgeTime = time.Minute
	// nudgeTurns caps the nudge: writing one file takes a few turns.
	nudgeTurns = 5
)

// NudgeOutcome is the result word of a nudge, as logged.
type NudgeOutcome string

// The outcomes of closeout.role_file_nudge.
const (
	NudgeWritten      NudgeOutcome = "written"
	NudgeStillMissing NudgeOutcome = "still_missing"
	NudgeSkipped      NudgeOutcome = "skipped"
	NudgeError        NudgeOutcome = "error"
)

// NudgeDeps are the collaborators of Nudge.
type NudgeDeps struct {
	Executor executor.Executor
	Agents   *agent.Registry
	Cfg      *config.Resolved
	Role     config.Role
	Stage    string // an agent.Stage* word
	Issue    int
	JobID    string
	// Budget is the job's whole budget; 0 = the role's.
	Budget    float64
	Untrusted []string
	Creds     modelauth.Set
	// Parse reads the agent's result from the job's stdout log, as the loop
	// does after Wait.
	Parse    func(ctx context.Context, h executor.Handle, exitCode int) (agent.Result, error)
	Poll     time.Duration
	Stopping <-chan struct{}
	Log      *slog.Logger
	Now      func() time.Time
}

// NudgeMessage is the fixed instruction the controller sends. It holds no
// text from the issue.
func NudgeMessage(stage, role string, issue int) string {
	return "Write your report to `" + agent.RoleFilePath(issue, stage, role) + "` now. Make no other changes."
}

// ResumeCommand builds the invocation that continues session id with msg: the
// same role, credential and isolation as AgentCommand, with at most maxTurns
// turns and budget dollars.
func ResumeCommand(reg *agent.Registry, cfg *config.Resolved, role config.Role, stage string, n int, budget float64, maxTurns int, untrusted []string, h executor.Handle, creds modelauth.Set, session, msg string) (executor.Command, error) {
	return agentCommand(reg, cfg, role, stage, n, budget, untrusted, h, creds, func(s *agent.Spec) {
		s.KeepSession = true
		s.ResumeSession, s.ResumeMessage, s.MaxTurns = session, msg, maxTurns
	})
}

// Nudge resumes the agent's session once when the job exited successfully but
// its role file is missing. It never fails the job: on any problem it logs
// and returns the original status and result. stopped is true when the
// controller is shutting down while the nudge runs; the caller then leaves
// the job running, as for Wait. The agent's chat output is never used as the
// report: only the role file counts, and close-out still validates it.
func Nudge(ctx context.Context, d NudgeDeps, h executor.Handle, st executor.Status, res agent.Result) (nh executor.Handle, nst executor.Status, nres agent.Result, stopped bool) {
	log := d.Log
	if log == nil {
		log = slog.Default()
	}
	now := time.Now
	if d.Now != nil {
		now = d.Now
	}
	report := func(o NudgeOutcome, reason string) {
		log.Info("closeout.role_file_nudge", "job", d.JobID, "issue", d.Issue, "stage", d.Stage, "role", d.Role.Name, "outcome", string(o), "reason", reason)
	}
	// A job that did not exit cleanly with a result never nudges.
	if st.State != executor.Exited || st.ExitCode != 0 || !res.OK || res.SessionID == "" {
		return h, st, res, false
	}
	rolePath := filepath.Join(h.Worktree, filepath.FromSlash(agent.RoleFilePath(d.Issue, d.Stage, d.Role.Name)))
	if _, err := os.Stat(rolePath); err == nil {
		return h, st, res, false
	}
	a, err := d.Agents.Get(d.Role.Agent)
	if err != nil || !agent.CanResume(a) {
		report(NudgeSkipped, "no_resume")
		return h, st, res, false
	}
	rs, ok := d.Executor.(executor.Restarter)
	if !ok {
		report(NudgeSkipped, "no_restart")
		return h, st, res, false
	}
	if !h.Deadline.IsZero() && h.Deadline.Sub(now()) < minNudgeTime {
		report(NudgeSkipped, "out_of_time")
		return h, st, res, false
	}
	budget := jobBudget(d.Cfg, d.Role, d.Budget)
	if res.CostUSD != nil {
		budget -= *res.CostUSD
	}
	if budget <= 0 {
		report(NudgeSkipped, "out_of_budget")
		return h, st, res, false
	}
	cmd, err := ResumeCommand(d.Agents, d.Cfg, d.Role, d.Stage, d.Issue, budget, nudgeTurns, d.Untrusted, h, d.Creds, res.SessionID, NudgeMessage(d.Stage, d.Role.Name, d.Issue))
	if err != nil {
		report(NudgeError, "command")
		log.Warn("closeout.role_file_nudge_failed", "job", d.JobID, "step", "command", "error", err)
		return h, st, res, false
	}
	h2, err := rs.Restart(ctx, h, cmd)
	if err != nil {
		if errors.Is(err, executor.ErrNoRestart) {
			report(NudgeSkipped, "no_restart")
		} else {
			report(NudgeError, "start")
			log.Warn("closeout.role_file_nudge_failed", "job", d.JobID, "step", "start", "error", err)
		}
		return h, st, res, false
	}
	st2, err := Wait(ctx, d.Executor, h2, d.Poll, d.Stopping)
	if err != nil {
		log.Warn("closeout.role_file_nudge_failed", "job", d.JobID, "step", "wait", "error", err)
		return h2, st, res, true
	}
	merged := res
	if d.Parse != nil {
		res2, perr := d.Parse(ctx, h2, st2.ExitCode)
		if perr != nil {
			// A nudge whose output cannot be read keeps the first run's
			// result: its outcome fields must not turn into a failure.
			log.Warn("closeout.role_file_nudge_failed", "job", d.JobID, "step", "parse", "error", perr)
		} else {
			merged = mergeResults(res, res2)
		}
	}
	if _, err := os.Stat(rolePath); err == nil {
		report(NudgeWritten, "")
	} else {
		report(NudgeStillMissing, "")
	}
	return h2, st2, merged, false
}

// mergeResults adds the nudge's usage, cost and turns to the first run's
// result and takes the nudge's outcome fields, keeping the first session id.
func mergeResults(first, nudge agent.Result) agent.Result {
	out := nudge
	out.SessionID = first.SessionID
	if out.Model == "" {
		out.Model = first.Model
	}
	if out.CLIVersion == "" {
		out.CLIVersion = first.CLIVersion
	}
	out.DurationMS += first.DurationMS
	out.PermissionDenials += first.PermissionDenials
	out.Turns = addInt(first.Turns, nudge.Turns)
	out.CostUSD = addFloat(first.CostUSD, nudge.CostUSD)
	switch {
	case first.Usage != nil && nudge.Usage != nil:
		u := first.Usage.Add(*nudge.Usage)
		out.Usage = &u
	case first.Usage != nil:
		u := *first.Usage
		out.Usage = &u
	}
	if len(first.ModelUsage) > 0 {
		mu := map[string]agent.Usage{}
		for k, v := range first.ModelUsage {
			mu[k] = v
		}
		for k, v := range nudge.ModelUsage {
			mu[k] = mu[k].Add(v)
		}
		out.ModelUsage = mu
	}
	return out
}

func addInt(a, b *int) *int {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	v := *a + *b
	return &v
}

func addFloat(a, b *float64) *float64 {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	v := *a + *b
	return &v
}
