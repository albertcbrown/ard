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

// seedPolicy records a triage engineer done close-out carrying the policy keys.
func (h *harness) seedPolicy(n int, p closeout.Plan) {
	h.t.Helper()
	ctx := context.Background()
	sj, err := h.store.CreateJob(ctx, state.NewJob{Stage: "triage", Role: "engineer", Issue: n})
	if err != nil {
		h.t.Fatal(err)
	}
	p.Outcome = closeout.OutcomeDone
	b, _ := json.Marshal(closeout.Record{Version: closeout.RecordVersion, Phase: closeout.PhaseClosed,
		Job: closeout.Job{ID: sj.ID, Stage: "triage", Role: "engineer", Issue: n}, Plan: p})
	if err := h.store.SetCloseout(ctx, sj.ID, string(closeout.PhaseClosed), b); err != nil {
		h.t.Fatal(err)
	}
	if err := h.store.Complete(ctx, sj.ID, nil); err != nil {
		h.t.Fatal(err)
	}
}

func autoHarness(t *testing.T, opts ...option) *harness {
	h := gateHarness(t, true, opts...)
	h.cfg.Approval = config.ApprovalPolicy{Mode: config.ApprovalAuto, Auto: config.AutoApproval{
		MaxSize: "M", MaxRisk: "medium", HoldAreas: []string{"security", "privacy"}}}
	h.cfg.ProtectedPaths = []string{".ard/", ".github/", "go.mod"}
	return h
}

func TestGateAutoApprove(t *testing.T) {
	ok := func() closeout.Plan {
		return closeout.Plan{Size: "S", Risk: "low", Areas: []string{"api"}, Paths: []string{"internal/a.go"}}
	}
	mod := func(f func(*closeout.Plan)) closeout.Plan { p := ok(); f(&p); return p }
	tests := []struct {
		name   string
		plan   closeout.Plan
		mode   string
		bounce bool
		want   bool
	}{
		{"S low", ok(), config.ApprovalAuto, false, true},
		{"M medium", mod(func(p *closeout.Plan) { p.Size, p.Risk = "M", "medium" }), config.ApprovalAuto, false, true},
		{"L", mod(func(p *closeout.Plan) { p.Size = "L" }), config.ApprovalAuto, false, false},
		{"high risk", mod(func(p *closeout.Plan) { p.Risk = "high" }), config.ApprovalAuto, false, false},
		{"held area", mod(func(p *closeout.Plan) { p.Areas = []string{"Security"} }), config.ApprovalAuto, false, false},
		{"empty paths", mod(func(p *closeout.Plan) { p.Paths = nil }), config.ApprovalAuto, false, false},
		{"github path", mod(func(p *closeout.Plan) { p.Paths = []string{".github/workflows/x.yml"} }), config.ApprovalAuto, false, false},
		{"protected path", mod(func(p *closeout.Plan) { p.Paths = []string{"go.mod"} }), config.ApprovalAuto, false, false},
		{"missing size", mod(func(p *closeout.Plan) { p.Size = "" }), config.ApprovalAuto, false, false},
		{"network round", ok(), config.ApprovalAuto, true, false},
		{"manual", ok(), config.ApprovalManual, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := autoHarness(t)
			h.cfg.Approval.Mode = tc.mode
			n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
			if tc.bounce {
				h.seedWorkerCloseout(n, true)
			}
			h.seedPolicy(n, tc.plan)
			h.mustTick()
			if got := h.has(n, "ard:worker:engineer"); got != tc.want {
				t.Fatalf("worker requested = %v, want %v (labels %v)", got, tc.want, h.issue(n).Labels)
			}
			if h.has(n, "ard:approved") {
				t.Error("the App added ard:approved")
			}
			auto := commentsWith(h, n, "auto-approved")
			wait := commentsWith(h, n, "ready for approval")
			if tc.want && (auto != 1 || wait != 0) || !tc.want && (auto != 0 || wait != 1) {
				t.Errorf("comments: auto-approved %d, ready for approval %d", auto, wait)
			}
			if tc.want {
				es := h.events(state.EventGate)
				if len(es) != 1 || !strings.Contains(string(es[0].Data), `"reason":"auto-approved"`) {
					t.Errorf("events = %+v", es)
				}
				if !strings.Contains(h.comments(n)[0].Body, "ard:hold") {
					t.Error("comment does not say how to stop it")
				}
			} else if len(h.events(state.EventGate)) != 0 {
				t.Errorf("a waiting plan left an event: %+v", h.events(state.EventGate))
			}
		})
	}
}

func TestGateAutoApproveOffAndSecondTick(t *testing.T) {
	h := autoHarness(t)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	h.seedPolicy(n, closeout.Plan{Size: "S", Risk: "low", Paths: []string{"a.go"}})
	h.mustTick()
	w := h.writes()
	h.mustTick()
	if h.writes() != w || commentsWith(h, n, "auto-approved") != 1 {
		t.Errorf("second tick wrote or re-commented")
	}
}

func TestGateAutoApproveBlockedAndHold(t *testing.T) {
	h := autoHarness(t)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done", "ard:hold")
	h.seedPolicy(n, closeout.Plan{Size: "S", Risk: "low", Paths: []string{"a.go"}})
	h.mustTick()
	if h.has(n, "ard:worker:engineer") || commentsWith(h, n, "auto-approved") != 0 {
		t.Error("ard:hold did not stop auto-approval")
	}
}

func TestGateAutoApproveDryRun(t *testing.T) {
	h := autoHarness(t, dryRun)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	h.seedPolicy(n, closeout.Plan{Size: "S", Risk: "low", Paths: []string{"a.go"}})
	h.mustTick()
	if h.has(n, "ard:worker:engineer") || commentsWith(h, n, "auto-approved") != 0 || len(h.events(state.EventGate)) != 0 {
		t.Error("dry run changed state")
	}
}
