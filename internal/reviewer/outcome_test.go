package reviewer

import (
	"testing"

	"github.com/albertcbrown/ard/internal/controller"
)

// The command center reads each claiming loop's last tick through this.
var _ controller.OutcomeReporter = (*Loop)(nil)

func TestOutcomeBeforeFirstTick(t *testing.T) {
	if o := New(Deps{}).Outcome(); !o.At.IsZero() || o.Claims != 0 {
		t.Errorf("outcome before a tick = %+v", o)
	}
}

func TestOutcomeCountsAClaim(t *testing.T) {
	h := newHarness(t)
	h.git.patch = " a.go | 1 +\n"
	h.scenario()
	h.mustTick()

	o := h.loop.Outcome()
	if o.At.IsZero() || o.Err != "" {
		t.Fatalf("outcome = %+v", o)
	}
	if o.Candidates != 1 || o.Claims != 1 || len(o.Skips) != 0 {
		t.Errorf("candidates %d claims %d skips %v, want 1, 1, none", o.Candidates, o.Claims, o.Skips)
	}
}
