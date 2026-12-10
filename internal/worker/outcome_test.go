package worker

import (
	"testing"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

// The command center reads each claiming loop's last tick through this.
var _ controller.OutcomeReporter = (*Loop)(nil)

func TestOutcomeBeforeFirstTick(t *testing.T) {
	if o := New(Deps{}).Outcome(); !o.At.IsZero() || o.Claims != 0 {
		t.Errorf("outcome before a tick = %+v", o)
	}
}

func TestOutcomeCountsClaimsAndSkips(t *testing.T) {
	h := newHarness(t, noTests)
	h.issue("Crash on start", "type:bug")
	// Requested but not approved: a candidate the loop must skip.
	unapproved := h.gh.SeedIssue(github.Issue{Title: "Wait", Body: "b", Author: self,
		Labels: []string{labels.Request(labels.StageWorker, "engineer")}, CreatedAt: t0, UpdatedAt: t0})
	h.agentWrites(map[string]string{"hello.txt": "bye"}, roleDone, nil)
	h.mustTick()

	o := h.loop.Outcome()
	if o.At.IsZero() || o.Err != "" {
		t.Fatalf("outcome = %+v", o)
	}
	if o.Claims != 1 || o.Candidates != 1 {
		t.Errorf("candidates %d claims %d, want 1 and 1", o.Candidates, o.Claims)
	}
	if o.Skips[controller.SkipAwaitingApproval] != 1 || len(o.Items) != 1 || o.Items[0].Number != unapproved {
		t.Errorf("skips %v items %+v, want one awaiting_approval for #%d", o.Skips, o.Items, unapproved)
	}
}
