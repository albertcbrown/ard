package triage

import (
	"context"
	"errors"
	"fmt"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/intake"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/state"
)

// admitResult is the outcome of admit.
type admitResult int

const (
	admitOK      admitResult = iota // the claim may go on
	admitDropped                    // nothing is claimed; the string says why
)

// admit runs in the claimed job. It checks the live issue is still what the
// mirror showed (open, not a PR, request label, no excluded or held label),
// then runs the admission gate for a candidate that needs it. On admitOK the
// returned candidate carries the live issue and the admission record. On
// admitDropped the string names the reason; nothing has been claimed.
func (l *Loop) admit(ctx context.Context, t *tick, c candidate, is github.Issue) (candidate, admitResult, string, error) {
	role, n := c.role, is.Number
	switch {
	case is.State != github.StateOpen:
		return c, admitDropped, "closed", nil
	case is.IsPR:
		return c, admitDropped, "pull_request", nil
	case !hasLabel(is.Labels, labels.Request(labels.StageTriage, role.Name)):
		return c, admitDropped, "request_label_gone", nil
	case hasAny(is.Labels, excluded(role.Name)):
		return c, admitDropped, "excluded_label", nil
	}
	if _, held := heldBy(role, is.Labels); held {
		return c, admitDropped, "held", nil
	}
	c.issue = is
	c.priority = labels.Priority(is.Labels)
	if !c.needsGate {
		return c, admitOK, "", nil
	}

	// The gate, moved from the tick unchanged.
	hash := agentjob.BodyHash(is)
	var stored *state.Admission
	if a, err := l.d.Store.Admission(ctx, n); err == nil {
		stored = &a
	} else if !errors.Is(err, state.ErrNotFound) {
		return c, admitDropped, "", fmt.Errorf("triage issue %d: read admission: %w", n, err)
	}
	lead := role.Name == leadRole
	if !lead && (stored == nil || stored.BodyHash == hash) {
		if stored == nil {
			t.log.Info("triage.not_admitted", "issue", n, "role", role.Name)
			l.out.Skip(n, controller.SkipNotAdmitted)
			return c, admitDropped, "not_admitted", nil
		}
		c.reason = intake.ReasonAdmitted
		return c, admitOK, "", nil
	}
	var err error
	j := t.judge(is)
	var d, lr intake.Decision
	if lead {
		if d, err = j.decide(ctx, t.cfg.Intake); err != nil {
			return c, admitDropped, "", err
		}
	}
	if stored != nil && stored.BodyHash != hash {
		if t.cfg.Intake.Mode == config.IntakeLabel && lead {
			lr = d
		} else if lr, err = j.decide(ctx, config.Intake{Mode: config.IntakeLabel, Label: t.cfg.Intake.Label}); err != nil {
			return c, admitDropped, "", err
		}
	}
	tmpl := state.Admission{Issue: n, Mode: string(t.cfg.Intake.Mode), BodyHash: hash, LabeledAt: later(is.CreatedAt, is.UpdatedAt)}
	v, rec := gate(lead, stored, d, lr, tmpl)
	t.log.Info("triage.gate", "issue", n, "role", role.Name, "verdict", v.String(), "outcome", string(d.Outcome), "reason", string(d.Reason), "actor", d.Actor)
	switch v {
	case vRefuse:
		return c, admitDropped, "refused", t.refuse(ctx, is, d)
	case vRegate:
		return c, admitDropped, "regated", t.regate(ctx, is, hash)
	case vSkip:
		return c, admitDropped, "gate_skip", nil
	}
	c.rec = rec
	if rec != nil {
		c.reason = intake.Reason(rec.Reason)
	} else {
		c.reason = intake.ReasonAdmitted // passed on the stored admission: the body hash still matches
	}
	return c, admitOK, "", nil
}
