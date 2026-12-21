package triage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/state"
)

func TestDecideEscalation(t *testing.T) {
	all := config.NeedsHuman{MinSize: "L", MinRisk: "high", Areas: []string{"security", "privacy"}}
	tests := []struct {
		name       string
		rules      config.NeedsHuman
		a          closeout.Assessment
		have       bool
		wantReason string
		wantText   string
	}{
		{"no rules, missing values", config.NeedsHuman{}, closeout.Assessment{}, false, "", ""},
		{"no rules, high values", config.NeedsHuman{}, closeout.Assessment{Size: "XL", Risk: "high", Areas: []string{"security"}}, true, "", ""},
		{"under thresholds", all, closeout.Assessment{Size: "M", Risk: "medium", Areas: []string{"data-loss"}}, true, "", ""},
		{"size at min", all, closeout.Assessment{Size: "L", Risk: "low"}, true, "size", "size L ≥ min_size L"},
		{"size above min", all, closeout.Assessment{Size: "XL", Risk: "low"}, true, "size", "size XL ≥ min_size L"},
		{"risk at min", all, closeout.Assessment{Size: "S", Risk: "high"}, true, "risk", "risk high ≥ min_risk high"},
		{"area", all, closeout.Assessment{Size: "S", Risk: "low", Areas: []string{"credentials", "privacy"}}, true, "area", "area privacy"},
		{"size wins over risk", all, closeout.Assessment{Size: "L", Risk: "high"}, true, "size", "size L ≥ min_size L"},
		{"only min_size set", config.NeedsHuman{MinSize: "M"}, closeout.Assessment{Size: "M", Risk: "high"}, true, "size", "size M ≥ min_size M"},
		{"only areas set, no hit", config.NeedsHuman{Areas: []string{"security"}}, closeout.Assessment{Size: "XL", Risk: "high"}, true, "", ""},
		{"no engineer record", all, closeout.Assessment{}, false, "no-size-risk", ""},
		{"missing size", all, closeout.Assessment{Risk: "low"}, true, "no-size-risk", ""},
		{"missing risk", all, closeout.Assessment{Size: "S"}, true, "no-size-risk", ""},
		{"invalid size", all, closeout.Assessment{Size: "huge", Risk: "low"}, true, "no-size-risk", ""},
		{"missing risk with only min_size", config.NeedsHuman{MinSize: "L"}, closeout.Assessment{Size: "S"}, true, "no-size-risk", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason, text, hit := decideEscalation(tt.rules, tt.a, tt.have)
			if hit != (tt.wantReason != "") || reason != tt.wantReason {
				t.Fatalf("got (%q, %q, %v), want reason %q", reason, text, hit, tt.wantReason)
			}
			if tt.wantText != "" && text != tt.wantText {
				t.Errorf("text = %q, want %q", text, tt.wantText)
			}
		})
	}
}

// seedAssessed records a closed triage engineer done with an assessment and
// returns the job ID.
func (h *harness) seedAssessed(n int, a closeout.Assessment) string {
	h.t.Helper()
	ctx := context.Background()
	sj, err := h.store.CreateJob(ctx, state.NewJob{Stage: "triage", Role: "engineer", Issue: n})
	if err != nil {
		h.t.Fatal(err)
	}
	b, _ := json.Marshal(closeout.Record{Version: closeout.RecordVersion, Phase: closeout.PhaseClosed,
		Job:  closeout.Job{ID: sj.ID, Stage: "triage", Role: "engineer", Issue: n},
		Plan: closeout.Plan{Outcome: closeout.OutcomeDone, Size: a.Size, Risk: a.Risk, Areas: a.Areas}})
	if err := h.store.SetCloseout(ctx, sj.ID, string(closeout.PhaseClosed), b); err != nil {
		h.t.Fatal(err)
	}
	if err := h.store.Complete(ctx, sj.ID, nil); err != nil {
		h.t.Fatal(err)
	}
	return sj.ID
}

func TestGateEscalation(t *testing.T) {
	rules := config.NeedsHuman{MinSize: "L", MinRisk: "high", Areas: []string{"security"}}
	tests := []struct {
		name     string
		rules    config.NeedsHuman
		approval bool
		seed     *closeout.Assessment // nil: no engineer record
		wantHeld bool
		reason   string
	}{
		{"under thresholds starts", rules, false, &closeout.Assessment{Size: "S", Risk: "low"}, false, ""},
		{"size", rules, false, &closeout.Assessment{Size: "XL", Risk: "low"}, true, "size"},
		{"risk", rules, false, &closeout.Assessment{Size: "S", Risk: "high"}, true, "risk"},
		{"area", rules, false, &closeout.Assessment{Size: "S", Risk: "low", Areas: []string{"security"}}, true, "area"},
		{"size, approval on", rules, true, &closeout.Assessment{Size: "L", Risk: "low"}, true, "size"},
		{"missing values", rules, false, &closeout.Assessment{}, true, "no-size-risk"},
		{"no engineer record", rules, false, nil, true, "no-size-risk"},
		{"no rules, missing values, today's behaviour", config.NeedsHuman{}, false, &closeout.Assessment{}, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := gateHarness(t, tt.approval)
			h.cfg.TriageNeedsHuman = tt.rules
			n := h.ready()
			if tt.seed != nil {
				h.seedAssessed(n, *tt.seed)
			}
			h.mustTick()
			if h.has(n, "ard:needs-human") != tt.wantHeld || h.has(n, "ard:worker:engineer") == tt.wantHeld {
				t.Fatalf("labels = %v, wantHeld %v", h.issue(n).Labels, tt.wantHeld)
			}
			if !tt.wantHeld {
				return
			}
			if c := commentsWith(h, n, "triage.needs_human"); c != 1 {
				t.Errorf("escalation comments = %d, want 1", c)
			}
			if commentsWith(h, n, "ready for approval") != 0 {
				t.Error("approval asked before the escalation")
			}
			es := h.events(state.EventGate)
			if len(es) != 1 || !strings.Contains(string(es[0].Data), `"reason":"`+tt.reason+`"`) {
				t.Fatalf("events = %+v", es)
			}
			h.mustTick()
			if c := commentsWith(h, n, "triage.needs_human"); c != 1 {
				t.Errorf("comment repeated: %d", c)
			}
		})
	}
}

func TestGateEscalationCommentHasNoAgentText(t *testing.T) {
	h := gateHarness(t, false)
	h.cfg.TriageNeedsHuman = config.NeedsHuman{MinSize: "M"}
	n := h.ready()
	h.seedAssessed(n, closeout.Assessment{Size: "L", Risk: "low"})
	h.mustTick()
	if c := commentsWith(h, n, "size L ≥ min_size M"); c != 1 {
		t.Fatalf("rule text comments = %d", c)
	}
}

func TestGateEscalationRelease(t *testing.T) {
	h := gateHarness(t, false)
	h.cfg.TriageNeedsHuman = config.NeedsHuman{MinSize: "L"}
	n := h.ready()
	h.seedAssessed(n, closeout.Assessment{Size: "L", Risk: "low"})
	h.mustTick()
	if !h.has(n, "ard:needs-human") {
		t.Fatal("not escalated")
	}
	// A human releases it: same job and values, so no second escalation.
	if err := h.gh.RemoveLabel(context.Background(), n, "ard:needs-human"); err != nil {
		t.Fatal(err)
	}
	h.mustTick()
	if h.has(n, "ard:needs-human") || !h.has(n, "ard:worker:engineer") {
		t.Fatalf("released issue: labels %v", h.issue(n).Labels)
	}
	if c := commentsWith(h, n, "triage.needs_human"); c != 1 {
		t.Errorf("comments = %d, want 1", c)
	}
}

func TestGateEscalationRechecksNewJob(t *testing.T) {
	h := gateHarness(t, false)
	h.cfg.TriageNeedsHuman = config.NeedsHuman{MinSize: "L"}
	n := h.ready()
	h.seedAssessed(n, closeout.Assessment{Size: "L", Risk: "low"})
	h.mustTick()
	if err := h.gh.RemoveLabel(context.Background(), n, "ard:needs-human"); err != nil {
		t.Fatal(err)
	}
	// A plan refresh: a newer engineer job with new values.
	h.seedAssessed(n, closeout.Assessment{Size: "XL", Risk: "low"})
	h.mustTick()
	if !h.has(n, "ard:needs-human") || h.has(n, "ard:worker:engineer") {
		t.Fatalf("new values not re-checked: labels %v", h.issue(n).Labels)
	}
	if c := commentsWith(h, n, "size XL ≥ min_size L"); c != 1 {
		t.Errorf("second escalation comments = %d", c)
	}
}

func TestGateEscalationDryRun(t *testing.T) {
	h := gateHarness(t, false, dryRun)
	h.cfg.TriageNeedsHuman = config.NeedsHuman{MinSize: "L"}
	n := h.ready()
	h.seedAssessed(n, closeout.Assessment{Size: "XL", Risk: "low"})
	h.mustTick()
	if h.has(n, "ard:needs-human") || h.has(n, "ard:worker:engineer") || h.writes() != 0 {
		t.Error("dry run wrote")
	}
	if len(h.events(state.EventGate)) != 0 {
		t.Error("dry run recorded an event")
	}
}
