package merger

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

var (
	ciRule = github.RequiredCheck{Context: "ci"}
	ciOK   = github.CheckRun{ID: 2, Name: "ci", Status: "completed", Conclusion: "success", CompletedAt: t0}
	ciBad  = github.CheckRun{ID: 2, Name: "ci", Status: "completed", Conclusion: "failure", CompletedAt: t0}
	ciRun  = github.CheckRun{ID: 2, Name: "ci", Status: "in_progress"}
)

func (h *harness) queueHarness(opts ...option) *harness {
	h.gh.SetRequiredChecks("main", ciRule)
	return h
}

// TestQueueStrictOrder: B's checks finish first, but A is the head; nothing
// merges, and B and C are not updated.
func TestQueueStrictOrder(t *testing.T) {
	h := newHarness(t).queueHarness()
	a, b, c := h.newPR(), h.newPR(), h.newPR()
	h.gh.SetCheckRuns(a.head, ciRun)
	h.gh.SetCheckRuns(b.head, ciOK)
	h.gh.SetCheckRuns(c.head, ciRun)
	out := h.mustTick()
	if len(h.mergeCalls()) != 0 || len(h.calls("UpdateBranch")) != 0 {
		t.Fatalf("merged or updated with the head pending:\n%s", out)
	}
	// Main moves: only A is updated.
	h.commit("main", "main_only.go", "package m\n")
	h.mustTick()
	ups := h.calls("UpdateBranch")
	if len(ups) != 1 || ups[0].Args[0] != a.n {
		t.Fatalf("UpdateBranch calls: %+v", ups)
	}
	sha := h.updateBranch(a.n, a.branch)
	h.gh.SetCheckRuns(sha, ciOK)
	h.mustTick()
	if !h.merged(a.n) || h.merged(b.n) {
		t.Fatalf("a merged = %v, b merged = %v", h.merged(a.n), h.merged(b.n))
	}
	_ = c
}

// TestQueueHeadFailsCI: A's checks go red; B is the head in the same tick and
// A rejoins behind C.
func TestQueueHeadFailsCI(t *testing.T) {
	h := newHarness(t).queueHarness()
	a, b, c := h.newPR(), h.newPR(), h.newPR()
	h.gh.SetCheckRuns(a.head, ciBad)
	h.gh.SetCheckRuns(b.head, ciOK)
	h.gh.SetCheckRuns(c.head, ciOK)
	h.mustTick()
	if !h.has(a.n, labels.NeedsHuman) || !h.merged(b.n) {
		t.Fatalf("a needs-human = %v, b merged = %v", h.has(a.n, labels.NeedsHuman), h.merged(b.n))
	}
	// A is fixed and ready again: it queues behind C.
	h.restoreHuman(a.n)
	h.gh.SetCheckRuns(a.head, ciOK)
	h.mustTick()
	if !h.merged(c.n) || h.merged(a.n) {
		t.Fatalf("c merged = %v, a merged = %v", h.merged(c.n), h.merged(a.n))
	}
	h.mustTick()
	if !h.merged(a.n) {
		t.Fatal("a did not merge last")
	}
}

func (h *harness) restoreHuman(n int) {
	h.t.Helper()
	if err := h.fx.RemoveLabel(ctxBG, n, labels.NeedsHuman); err != nil {
		h.t.Fatal(err)
	}
}

// TestQueueHeadConflict: a conflicting head leaves the queue and B proceeds.
func TestQueueHeadConflict(t *testing.T) {
	h := newHarness(t)
	a := h.newPR(func(s *spec) { s.mergeSt = "dirty" })
	b := h.newPR()
	h.settle()
	h.mustTick()
	if !h.has(a.n, labels.NeedsHuman) || !h.merged(b.n) {
		t.Fatalf("a needs-human = %v, b merged = %v", h.has(a.n, labels.NeedsHuman), h.merged(b.n))
	}
}

// TestQueuePriorityP0: a P0 PR that becomes ready goes ahead of older normal
// PRs, but not ahead of a head whose CI runs.
func TestQueuePriorityP0(t *testing.T) {
	t.Run("does not pre-empt a running head", func(t *testing.T) {
		h := newHarness(t).queueHarness()
		a := h.newPR()
		h.gh.SetCheckRuns(a.head, ciRun)
		h.mustTick()
		p0 := h.newPR(func(s *spec) { s.issueLbl = []string{labels.P0} })
		h.gh.SetCheckRuns(p0.head, ciOK)
		out := h.mustTick()
		if len(h.mergeCalls()) != 0 {
			t.Fatalf("P0 pre-empted the head:\n%s", out)
		}
		h.gh.SetCheckRuns(a.head, ciOK)
		h.mustTick()
		if !h.merged(a.n) || h.merged(p0.n) {
			t.Fatalf("a merged = %v, p0 merged = %v", h.merged(a.n), h.merged(p0.n))
		}
	})
	t.Run("heads the queue otherwise", func(t *testing.T) {
		h := newHarness(t).queueHarness()
		a := h.newPR()
		p0 := h.newPR(func(s *spec) { s.issueLbl = []string{labels.P0} })
		h.gh.SetCheckRuns(a.head, ciOK)
		h.gh.SetCheckRuns(p0.head, ciOK)
		h.mustTick()
		if !h.merged(p0.n) || h.merged(a.n) {
			t.Fatalf("p0 merged = %v, a merged = %v", h.merged(p0.n), h.merged(a.n))
		}
	})
}

// TestQueueDepthTwo: A and B are updated together; B merges only after A; C waits.
func TestQueueDepthTwo(t *testing.T) {
	h := newHarness(t).queueHarness()
	h.cfg.Merge.QueueDepth = 2
	a, b, c := h.newPR(), h.newPR(), h.newPR()
	h.commit("main", "main_only.go", "package m\n")
	h.mustTick()
	ups := h.calls("UpdateBranch")
	if len(ups) != 2 || ups[0].Args[0] != a.n || ups[1].Args[0] != b.n {
		t.Fatalf("UpdateBranch calls: %+v", ups)
	}
	ash := h.updateBranch(a.n, a.branch)
	bsh := h.updateBranch(b.n, b.branch)
	h.gh.SetCheckRuns(ash, ciRun)
	h.gh.SetCheckRuns(bsh, ciOK)
	h.mustTick()
	if len(h.mergeCalls()) != 0 {
		t.Fatal("b merged ahead of a")
	}
	h.gh.SetCheckRuns(ash, ciOK)
	h.mustTick()
	if !h.merged(a.n) || h.merged(b.n) {
		t.Fatalf("a merged = %v, b merged = %v", h.merged(a.n), h.merged(b.n))
	}
	_ = c
}

// TestQueueDryRun: only the head logs would_update and would_merge.
func TestQueueDryRun(t *testing.T) {
	h := newHarness(t, dryRun)
	h.newPR()
	h.newPR()
	h.commit("main", "main_only.go", "package m\n")
	out := h.mustTick()
	if strings.Count(out, "merge.would_update") != 1 {
		t.Fatalf("would_update count:\n%s", out)
	}
}

// TestQueueLogsPosition: merge.queued is logged on a change only.
func TestQueueLogsPosition(t *testing.T) {
	h := newHarness(t).queueHarness()
	a, b := h.newPR(), h.newPR()
	h.gh.SetCheckRuns(a.head, ciRun)
	h.gh.SetCheckRuns(b.head, ciRun)
	out := h.mustTick()
	if strings.Count(out, "msg=merge.queued") != 2 {
		t.Fatalf("first tick:\n%s", out)
	}
	if out = h.mustTick(); strings.Contains(out, "msg=merge.queued") {
		t.Fatalf("unchanged positions logged again:\n%s", out)
	}
	h.gh.SetCheckRuns(a.head, ciBad)
	out = h.mustTick()
	if strings.Count(out, "msg=merge.queued") != 1 || !strings.Contains(out, "position=1") {
		t.Fatalf("b did not move up:\n%s", out)
	}
	if q := h.loop.Outcome().Queue; len(q) != 1 || q[0].Number != b.n || q[0].Position != 1 {
		t.Fatalf("outcome queue: %+v", q)
	}
}

// TestQueueStableOrder: another PR's CI finishing first does not change the order.
func TestQueueStableOrder(t *testing.T) {
	h := newHarness(t).queueHarness()
	a, b := h.newPR(), h.newPR()
	h.gh.SetCheckRuns(a.head, ciRun)
	h.gh.SetCheckRuns(b.head, ciRun)
	h.mustTick()
	h.gh.SetCheckRuns(b.head, ciOK)
	for range 3 {
		h.mustTick()
	}
	if len(h.mergeCalls()) != 0 {
		t.Fatal("b merged ahead of a")
	}
}

// TestHeadTimeoutMovesBack: a head with pending checks past head_timeout goes
// behind the next PR, which is then updated.
func TestHeadTimeoutMovesBack(t *testing.T) {
	h := newHarness(t).queueHarness()
	a, b := h.newPR(), h.newPR()
	h.gh.SetCheckRuns(a.head, ciRun)
	h.gh.SetCheckRuns(b.head, ciRun)
	h.mustTick()
	h.now = h.now.Add(31 * time.Minute)
	out := h.mustTick()
	if strings.Count(out, "msg=merge.head_timeout") != 1 || !strings.Contains(out, "pr="+itoa(a.n)) {
		t.Fatalf("head_timeout log:\n%s", out)
	}
	// B is the head now; main moves, so B is updated and A is not.
	h.commit("main", "main_only.go", "package m\n")
	h.mustTick()
	ups := h.calls("UpdateBranch")
	if len(ups) != 1 || ups[0].Args[0] != b.n {
		t.Fatalf("UpdateBranch calls: %+v", ups)
	}
	if out = h.mustTick(); strings.Contains(out, "msg=merge.head_timeout") {
		t.Fatalf("timeout repeated:\n%s", out)
	}
	// A rejoins normally and merges once it is the head and green.
	h.gh.SetCheckRuns(b.head, ciBad)
	h.gh.SetCheckRuns(h.updateBranch(a.n, a.branch), ciOK)
	h.mustTick()
	if !h.merged(a.n) {
		t.Fatal("a did not merge after rejoining")
	}
}

func TestHeadTimeoutResetsOnNewSHA(t *testing.T) {
	h := newHarness(t).queueHarness()
	a := h.newPR()
	h.gh.SetCheckRuns(a.head, ciRun)
	h.mustTick()
	h.now = h.now.Add(29 * time.Minute)
	h.commit("main", "main_only.go", "package m\n")
	h.mustTick() // behind: updated
	sha := h.updateBranch(a.n, a.branch)
	h.gh.SetCheckRuns(sha, ciRun)
	h.mustTick() // new SHA restarts the clock
	h.now = h.now.Add(29 * time.Minute)
	if out := h.mustTick(); strings.Contains(out, "merge.head_timeout") {
		t.Fatalf("timed out despite the new head:\n%s", out)
	}
	h.now = h.now.Add(2 * time.Minute)
	if out := h.mustTick(); !strings.Contains(out, "merge.head_timeout") {
		t.Fatalf("no timeout after the limit:\n%s", out)
	}
}

func TestHeadTimeoutGreenBeforeLimit(t *testing.T) {
	h := newHarness(t).queueHarness()
	a := h.newPR()
	h.gh.SetCheckRuns(a.head, ciRun)
	h.mustTick()
	h.now = h.now.Add(20 * time.Minute)
	h.gh.SetCheckRuns(a.head, ciOK)
	out := h.mustTick()
	if !h.merged(a.n) || strings.Contains(out, "merge.head_timeout") {
		t.Fatalf("merged = %v\n%s", h.merged(a.n), out)
	}
}

var ctxBG = context.Background()
