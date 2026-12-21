package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/intake"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/state"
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
	if t.cfg.RequireApproval && !hasLabel(is.Labels, labels.Approved) {
		auto := false
		if t.cfg.Approval.Mode == config.ApprovalAuto {
			if auto, err = t.autoApproved(ctx, n); err != nil {
				return candidate{}, false, err
			}
		}
		if !auto {
			t.log.Info("worker.awaiting_approval", "issue", n, "role", role.Name)
			l.out.Skip(n, controller.SkipAwaitingApproval)
			return candidate{}, false, nil
		}
	}
	ok, err := t.recheck().Admitted(ctx, is)
	if err != nil || !ok {
		return candidate{}, false, err
	}
	return candidate{role: role, issue: is, priority: labels.Priority(is.Labels)}, true, nil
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

// autoApproved reports whether the triage gate recorded an auto-approval for
// issue n that no later triage close-out has replaced. The App never adds
// ard:approved; the gate's recorded decision stands in for it.
func (t *tick) autoApproved(ctx context.Context, n int) (bool, error) {
	d := t.l.d
	evs, err := d.Store.Events(ctx, state.EventFilter{Kind: state.EventGate, Issue: n})
	if err != nil {
		return false, fmt.Errorf("worker issue %d: gate events: %w", n, err)
	}
	var at time.Time
	found := false
	for i := len(evs) - 1; i >= 0; i-- {
		var data struct{ Reason string }
		if json.Unmarshal(evs[i].Data, &data) != nil {
			continue
		}
		found = data.Reason == "auto-approved"
		at = evs[i].At
		break
	}
	if !found {
		return false, nil
	}
	jobs, err := d.Store.CloseoutsOf(ctx, n, "triage")
	if err != nil {
		return false, fmt.Errorf("worker issue %d: triage close-outs: %w", n, err)
	}
	for _, j := range jobs {
		if j.CreatedAt.After(at) {
			return false, nil
		}
	}
	return true, nil
}
