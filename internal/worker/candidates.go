package worker

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/intake"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
)

// candidate is an issue a worker role may claim, with the fresh re-read.
type candidate struct {
	role  config.Role
	issue github.Issue
	// priority is labels.Priority of the issue's labels (0 = ard:p0).
	priority int
}

// candidates finds, per worker role, the issues that request it and pass the
// approval and admission checks. At most one candidate per issue is returned,
// and none for an issue with a running triage or worker job.
func (t *tick) candidates(ctx context.Context) ([]candidate, []error) {
	l := t.l
	running, err := l.d.Store.RunningJobs(ctx)
	if err != nil {
		return nil, []error{fmt.Errorf("worker: list running jobs: %w", err)}
	}
	busy := map[int]bool{}
	for _, j := range running {
		if j.Stage == stageWorker || j.Stage == "triage" || j.Stage == "review" {
			busy[j.Issue] = true
		}
	}
	closing, err := l.d.Store.OpenCloseouts(ctx)
	if err != nil {
		return nil, []error{fmt.Errorf("worker: list open closeouts: %w", err)}
	}
	for _, j := range closing {
		// An open worker close-out keeps the issue busy so the next stage of a
		// sequence cannot start from a half-closed hand-off.
		if j.Stage == "triage" || j.Stage == stageWorker {
			busy[j.Issue] = true
		}
	}
	if !l.d.Mirror.Loaded() {
		return nil, nil
	}
	var out []candidate
	var errs []error
	for _, role := range t.cfg.RolesOf(config.KindWorker) {
		hits := l.d.Mirror.Candidates(mirror.Filter{
			Has:     []string{labels.Request(labels.StageWorker, role.Name)},
			Without: []string{labels.Running(labels.StageWorker, role.Name), labels.Done(labels.StageWorker, role.Name), labels.ExecutorFailed, labels.NeedsHuman, labels.Hold},
		})
		for _, hit := range hits {
			if busy[hit.Number] {
				l.out.Skip(hit.Number, controller.SkipBusy)
				continue
			}
			c, ok, err := t.consider(ctx, role, hit.Number)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			if ok {
				busy[c.issue.Number] = true
				out = append(out, c)
			}
		}
	}
	return out, errs
}

// consider re-reads issue n live (the mirror may be stale; a disagreement aborts the claim), then checks
// approval and admission. #30 owns adding ard:worker:<role>; these checks are
// defence in depth.
func (t *tick) consider(ctx context.Context, role config.Role, n int) (candidate, bool, error) {
	l := t.l
	is, err := l.d.Reader.GetIssue(ctx, n)
	if err != nil {
		if errors.Is(err, github.ErrNotFound) {
			return candidate{}, false, nil
		}
		return candidate{}, false, fmt.Errorf("worker issue %d: re-read: %w", n, err)
	}
	if is.State != github.StateOpen || is.IsPR || !hasLabel(is.Labels, labels.Request(labels.StageWorker, role.Name)) ||
		hasAny(is.Labels, excludedLabels(role.Name)) {
		return candidate{}, false, nil
	}
	if t.laterStageStarted(ctx, role.Name, n, is.Labels) {
		return candidate{}, false, nil
	}
	if t.cfg.RequireApproval && !hasLabel(is.Labels, labels.Approved) {
		t.log.Info("worker.awaiting_approval", "issue", n, "role", role.Name)
		l.out.Skip(n, controller.SkipAwaitingApproval)
		return candidate{}, false, nil
	}
	ok, err := t.recheck().Admitted(ctx, is)
	if err != nil || !ok {
		return candidate{}, false, err
	}
	return candidate{role: role, issue: is, priority: labels.Priority(is.Labels)}, true, nil
}

// laterStageStarted reports whether a role after the claimed one in its
// sequence is requested, running or done on the issue (a maintainer added its
// label by hand). The earlier role is then skipped, so it cannot run on the
// branch after, or in the middle of, the later stages.
func (t *tick) laterStageStarted(ctx context.Context, role string, n int, have []string) bool {
	lead, leadList, _, _, err := closeout.LeadWorkers(ctx, t.l.d.Store, n)
	if err != nil {
		if len(t.cfg.WorkerOrder) > 0 {
			return false
		}
		lead, leadList = nil, false
	}
	seq := t.cfg.WorkerSequence(lead, leadList, role)
	i := slices.Index(seq, role)
	if i < 0 {
		return false
	}
	for _, later := range seq[i+1:] {
		if hasLabel(have, labels.Request(labels.StageWorker, later)) ||
			hasLabel(have, labels.Running(labels.StageWorker, later)) ||
			hasLabel(have, labels.Done(labels.StageWorker, later)) {
			t.log.Info("worker.earlier_stage_skipped", "issue", n, "role", role, "later", later)
			return true
		}
	}
	return false
}

// recheck is the admission re-check, shared with the reviewer (package agentjob).
func (t *tick) recheck() agentjob.Recheck {
	d := t.l.d
	return agentjob.Recheck{Stage: "worker", Stopped: "changing code", Label: intake.Label(t.cfg.Intake),
		Self: t.self, Dry: t.dry, Log: t.log, Store: d.Store, Reader: d.Reader, Effects: d.Effects}
}

func hasAny(have []string, want []string) bool {
	for _, w := range want {
		if hasLabel(have, w) {
			return true
		}
	}
	return false
}

func hasLabel(have []string, want string) bool {
	for _, h := range have {
		if strings.EqualFold(h, want) {
			return true
		}
	}
	return false
}
