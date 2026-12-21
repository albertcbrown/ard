package triage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/triagelevel"
)

// decideEscalation applies triage.needs_human to the engineer's assessment.
// Pure. have is false when no triage engineer record exists. With no rule set
// it never hits. With any rule set it fails closed: a missing or invalid size
// or risk is reason no-size-risk. Then size, risk and area are checked in that
// order. text names the rule only, never agent text.
func decideEscalation(rules config.NeedsHuman, a closeout.Assessment, have bool) (reason, text string, hit bool) {
	if !rules.Any() {
		return "", "", false
	}
	if !have || triagelevel.SizeRank(a.Size) < 0 || triagelevel.RiskRank(a.Risk) < 0 {
		return triagelevel.ReasonNoSizeRisk, "the triage engineer gave no valid size and risk", true
	}
	if rules.MinSize != "" && triagelevel.SizeRank(a.Size) >= triagelevel.SizeRank(rules.MinSize) {
		return triagelevel.ReasonSize, fmt.Sprintf("size %s ≥ min_size %s", a.Size, rules.MinSize), true
	}
	if rules.MinRisk != "" && triagelevel.RiskRank(a.Risk) >= triagelevel.RiskRank(rules.MinRisk) {
		return triagelevel.ReasonRisk, fmt.Sprintf("risk %s ≥ min_risk %s", a.Risk, rules.MinRisk), true
	}
	for _, want := range rules.Areas {
		for _, got := range a.Areas {
			if got == want {
				return triagelevel.ReasonArea, "area " + want, true
			}
		}
	}
	return "", "", false
}

// escalationKey identifies an assessment for the release check: a human who
// removed ard:needs-human is not asked again for the same engineer job and
// values.
func escalationKey(jobID string, a closeout.Assessment) string {
	return jobID + "|" + a.Size + "|" + a.Risk + "|" + strings.Join(a.Areas, ",")
}

// gateEscalate runs the needs_human rules before the approval ask or a worker
// start. It reports whether the issue was escalated (or would be, in dry-run);
// the caller then stops.
func (t *tick) gateEscalate(ctx context.Context, n int) (bool, error) {
	rules := t.cfg.TriageNeedsHuman
	if !rules.Any() {
		return false, nil
	}
	a, engJob, have, err := closeout.TriageOf(ctx, t.l.d.Store, n)
	if err != nil {
		return false, fmt.Errorf("triage gate: %w", err)
	}
	reason, text, hit := decideEscalation(rules, a, have)
	if !hit {
		return false, nil
	}
	if engJob == "" {
		engJob = "none"
	}
	key := escalationKey(engJob, a)
	if t.dry {
		t.log.Info("triage.would_escalate", "issue", n, "reason", reason, "rule", text)
		return true, nil
	}
	released, err := t.escalationReleased(ctx, n, reason, key)
	if err != nil {
		return false, err
	}
	if released {
		return false, nil
	}
	marker := fmt.Sprintf("<!-- %striage gate=escalate reason=%s job=%s -->", labels.Prefix, reason, engJob)
	body := needsHumanHead + "The plan matches a `triage.needs_human` rule (" + text + "), so ard will not start a worker or ask for approval. " +
		"After reading the plan, a maintainer removes `" + labels.NeedsHuman + "`" + approveHint(t.cfg.RequireApproval) + " to continue."
	if err := t.postOnce(ctx, n, marker, body); err != nil {
		return false, err
	}
	if err := t.l.d.Effects.AddLabels(ctx, n, labels.NeedsHuman); err != nil {
		return false, fmt.Errorf("triage gate issue %d: add %s: %w", n, labels.NeedsHuman, err)
	}
	data, _ := json.Marshal(map[string]any{"verdict": "human", "reason": reason, "key": key,
		"job": engJob, "size": a.Size, "risk": a.Risk, "areas": a.Areas})
	e := state.Event{Kind: state.EventGate, Issue: n, Stage: stageTriage, Role: leadRole, Data: data}
	if err := t.l.d.Store.AppendEvent(ctx, e); err != nil {
		t.log.Warn("triage.event_failed", "issue", n, "action", "gate", "error", err)
	}
	t.log.Info("triage.gate", "issue", n, "verdict", "human", "reason", reason)
	return true, nil
}

func approveHint(requireApproval bool) string {
	if requireApproval {
		return " and adds `" + labels.Approved + "`"
	}
	return ""
}

// escalationReleased reports whether the newest escalation event of the issue
// has the same reason and key: a human already released this exact plan.
func (t *tick) escalationReleased(ctx context.Context, n int, reason, key string) (bool, error) {
	es, err := t.l.d.Store.Events(ctx, state.EventFilter{Kind: state.EventGate, Issue: n})
	if err != nil {
		return false, fmt.Errorf("triage gate issue %d: read gate events: %w", n, err)
	}
	for i := len(es) - 1; i >= 0; i-- {
		var d struct {
			Reason string `json:"reason"`
			Key    string `json:"key"`
		}
		if json.Unmarshal(es[i].Data, &d) != nil || !triagelevel.IsEscalation(d.Reason) {
			continue
		}
		return d.Reason == reason && d.Key == key, nil
	}
	return false, nil
}
