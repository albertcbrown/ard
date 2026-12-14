package triage

import (
	"context"
	"errors"
	"fmt"
	"sort"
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

// candidate is an issue a role may claim, with the fresh re-read of the issue
// and the admission record the claim must write (nil when none changes).
type candidate struct {
	role   config.Role
	issue  github.Issue
	rec    *state.Admission
	reason intake.Reason
	// priority is labels.Priority of the issue's labels (0 = ard:p0).
	priority int
}

// candidates finds, per triage role (the lead first), the issues that request
// it and pass the gate. At most one candidate per issue is returned, and none
// for an issue that already has a running triage job.
func (t *tick) candidates(ctx context.Context) ([]candidate, []error) {
	l := t.l
	running, err := l.d.Store.RunningJobs(ctx)
	if err != nil {
		return nil, []error{fmt.Errorf("triage: list running jobs: %w", err)}
	}
	busy := map[int]bool{}
	for _, j := range running {
		// A running worker job is busy too: a re-run of triage would rewrite
		// plan.md under it.
		if j.Stage == stageTriage || j.Stage == "worker" {
			busy[j.Issue] = true
		}
	}
	if !l.d.Mirror.Loaded() {
		return nil, nil
	}
	roles := t.cfg.RolesOf(config.KindTriage)
	sort.SliceStable(roles, func(i, j int) bool {
		return roles[i].Name == leadRole && roles[j].Name != leadRole
	})
	var out []candidate
	var errs []error
	for _, role := range roles {
		hits := l.d.Mirror.Candidates(mirror.Filter{
			Has:     []string{labels.Request(labels.StageTriage, role.Name)},
			Without: []string{labels.Running(labels.StageTriage, role.Name), labels.Done(labels.StageTriage, role.Name), labels.ExecutorFailed, labels.NeedsHuman, labels.Hold},
		})
		for _, hit := range hits {
			if busy[hit.Number] {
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

// consider re-reads issue n live (the mirror may be stale; a disagreement aborts the claim), then gates it.
func (t *tick) consider(ctx context.Context, role config.Role, n int) (candidate, bool, error) {
	l := t.l
	is, err := l.d.Reader.GetIssue(ctx, n)
	if err != nil {
		if errors.Is(err, github.ErrNotFound) {
			return candidate{}, false, nil
		}
		return candidate{}, false, fmt.Errorf("triage issue %d: re-read: %w", n, err)
	}
	if is.State != github.StateOpen || is.IsPR || !hasLabel(is.Labels, labels.Request(labels.StageTriage, role.Name)) ||
		hasAny(is.Labels, excluded(role.Name)) {
		return candidate{}, false, nil
	}
	if dep, held := heldBy(role, is.Labels); held {
		// Not a candidate, so it does not mark the issue busy: the prerequisite
		// may still claim it this tick. Held before intake, so it costs no reads.
		t.log.Info("triage.held", "issue", n, "role", role.Name, "waiting_for", dep)
		l.out.Skip(n, controller.SkipHeld)
		return candidate{}, false, nil
	}
	c := candidate{role: role, issue: is, priority: labels.Priority(is.Labels)}
	if strings.EqualFold(is.Author, t.self) { // scanner issues: the App rewrites its own bodies
		c.reason = intake.ReasonAppAuthored
		return c, true, nil
	}
	hash := agentjob.BodyHash(is)
	var stored *state.Admission
	if a, err := l.d.Store.Admission(ctx, n); err == nil {
		stored = &a
	} else if !errors.Is(err, state.ErrNotFound) {
		return candidate{}, false, fmt.Errorf("triage issue %d: read admission: %w", n, err)
	}
	lead := role.Name == leadRole
	if !lead && (stored == nil || stored.BodyHash == hash) {
		if stored == nil {
			t.log.Info("triage.not_admitted", "issue", n, "role", role.Name)
			l.out.Skip(n, controller.SkipNotAdmitted)
			return candidate{}, false, nil
		}
		c.reason = intake.ReasonAdmitted
		return c, true, nil
	}
	j := t.judge(is)
	var d, lr intake.Decision
	if lead {
		if d, err = j.decide(ctx, t.cfg.Intake); err != nil {
			return candidate{}, false, err
		}
	}
	if stored != nil && stored.BodyHash != hash {
		if t.cfg.Intake.Mode == config.IntakeLabel && lead {
			lr = d
		} else if lr, err = j.decide(ctx, config.Intake{Mode: config.IntakeLabel, Label: t.cfg.Intake.Label}); err != nil {
			return candidate{}, false, err
		}
	}
	tmpl := state.Admission{Issue: n, Mode: string(t.cfg.Intake.Mode), BodyHash: hash, LabeledAt: later(is.CreatedAt, is.UpdatedAt)}
	v, rec := gate(lead, stored, d, lr, tmpl)
	t.log.Info("triage.gate", "issue", n, "role", role.Name, "verdict", v.String(), "outcome", string(d.Outcome), "reason", string(d.Reason), "actor", d.Actor)
	switch v {
	case vRefuse:
		return candidate{}, false, t.refuse(ctx, is, d)
	case vRegate:
		return candidate{}, false, t.regate(ctx, is, hash)
	case vSkip:
		return candidate{}, false, nil
	}
	c.rec = rec
	if rec != nil {
		c.reason = intake.Reason(rec.Reason)
	} else {
		c.reason = intake.ReasonAdmitted // passed on the stored admission: the body hash still matches
	}
	return c, true, nil
}

// later returns the later of two times. In all mode an admission has no
// labeled event, so its LabeledAt is the issue's updated_at: any label event
// before the admission is at or before it.
func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
