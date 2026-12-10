package merger

import (
	"testing"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
)

// The command center reads each claiming loop's last tick through this.
var _ controller.OutcomeReporter = (*Loop)(nil)

func TestOutcomeBeforeFirstTick(t *testing.T) {
	if o := New(Deps{}).Outcome(); !o.At.IsZero() || o.Claims != 0 {
		t.Errorf("outcome before a tick = %+v", o)
	}
}

func TestOutcomeCountsAMerge(t *testing.T) {
	h := newHarness(t)
	h.newPR()
	h.settle()
	h.mustTick()

	o := h.loop.Outcome()
	if o.At.IsZero() || o.Err != "" {
		t.Fatalf("outcome = %+v", o)
	}
	if o.Candidates != 1 || o.Claims != 1 || len(o.Skips) != 0 {
		t.Errorf("candidates %d claims %d skips %v, want 1, 1, none", o.Candidates, o.Claims, o.Skips)
	}
}

func TestOutcomeCountsASkip(t *testing.T) {
	h := newHarness(t)
	p := h.newPR()
	h.gh.SetCheckRuns(p.head, github.CheckRun{ID: 1, Name: "ci", Status: "queued"})
	h.settle()
	h.mustTick()

	o := h.loop.Outcome()
	if o.Claims != 0 || o.Skips["checks_pending"] != 1 || len(o.Items) != 1 || o.Items[0].Number != p.n {
		t.Errorf("claims %d skips %v items %+v, want one checks_pending for #%d", o.Claims, o.Skips, o.Items, p.n)
	}
}
