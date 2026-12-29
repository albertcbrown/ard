package triage

import (
	"context"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/github"
)

func TestGateBlockers(t *testing.T) {
	closed := func(r github.StateReason) github.Issue {
		return github.Issue{Title: "b", Author: self, State: github.StateClosed, StateReason: r, CreatedAt: t0, UpdatedAt: t0}
	}
	open := github.Issue{Title: "b", Author: self, State: github.StateOpen, CreatedAt: t0, UpdatedAt: t0}
	ref := func(n int) github.IssueRef { return github.IssueRef{Number: n} }

	cases := []struct {
		name     string
		setup    func(h *harness, n int)
		extra    []string // labels on the issue
		worker   bool
		waiting  bool
		human    bool
		comments string // substring expected in exactly one comment
	}{
		{name: "no-blockers", setup: func(*harness, int) {}, worker: true},
		{name: "one-open", setup: func(h *harness, n int) {
			b := h.gh.SeedIssue(open)
			h.gh.SetBlockedBy(n, ref(b))
		}, waiting: true, comments: "Waiting on #"},
		{name: "all-closed-completed", extra: []string{"ard:waiting"}, setup: func(h *harness, n int) {
			b := h.gh.SeedIssue(closed(github.ReasonCompleted))
			h.gh.SetBlockedBy(n, ref(b))
		}, worker: true},
		{name: "closed-not-planned", setup: func(h *harness, n int) {
			b := h.gh.SeedIssue(closed(github.ReasonNotPlanned))
			h.gh.SetBlockedBy(n, ref(b))
		}, human: true, comments: "closed as not planned"},
		{name: "closed-duplicate", setup: func(h *harness, n int) {
			b := h.gh.SeedIssue(closed(github.ReasonDuplicate))
			h.gh.SetBlockedBy(n, ref(b))
		}, human: true, comments: "closed as duplicate"},
		{name: "self-cycle", setup: func(h *harness, n int) {
			h.gh.SetBlockedBy(n, ref(n))
		}, human: true, comments: "cycle"},
		{name: "cycle-2", setup: func(h *harness, n int) {
			b := h.gh.SeedIssue(open)
			h.gh.SetBlockedBy(n, ref(b))
			h.gh.SetBlockedBy(b, ref(n))
		}, human: true, comments: "cycle"},
		{name: "cycle-3", setup: func(h *harness, n int) {
			b := h.gh.SeedIssue(open)
			c := h.gh.SeedIssue(open)
			h.gh.SetBlockedBy(n, ref(b))
			h.gh.SetBlockedBy(b, ref(c))
			h.gh.SetBlockedBy(c, ref(n))
		}, human: true, comments: "cycle"},
		{name: "cross-repo-readable-open", setup: func(h *harness, n int) {
			h.gh.SetBlockedBy(n, github.IssueRef{Number: 5, Repo: "o/other", State: github.StateOpen})
		}, waiting: true, comments: "Waiting on o/other#5"},
		{name: "cross-repo-unreadable", setup: func(h *harness, n int) {
			h.gh.SetBlockedBy(n, github.IssueRef{Number: 5, Repo: "o/other"})
		}, waiting: true, comments: "cannot read o/other#5"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := gateHarness(t, false)
			n := h.ready(append([]string{"ard:triage:engineer", "ard:triage:engineer:done"}, c.extra...)...)
			c.setup(h, n)
			h.mustTick()
			if got := h.has(n, "ard:worker:engineer"); got != c.worker {
				t.Errorf("worker label = %v, want %v (%v)", got, c.worker, h.issue(n).Labels)
			}
			if got := h.has(n, "ard:waiting"); got != c.waiting {
				t.Errorf("waiting label = %v, want %v", got, c.waiting)
			}
			if got := h.has(n, "ard:needs-human"); got != c.human {
				t.Errorf("needs-human = %v, want %v", got, c.human)
			}
			if c.comments != "" && commentsWith(h, n, c.comments) != 1 {
				t.Errorf("want one comment with %q, got %v", c.comments, h.comments(n))
			}
			if c.waiting || c.human {
				w := h.writes()
				h.mustTick()
				if h.writes() != w {
					t.Errorf("second tick wrote: %v", h.gh.Writes()[w:])
				}
			}
		})
	}
}

func TestGateBlockersMakeNoLiveCall(t *testing.T) {
	h := gateHarness(t, false)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	b := h.gh.SeedIssue(github.Issue{Title: "b", Author: self, State: github.StateOpen, CreatedAt: t0, UpdatedAt: t0})
	h.gh.SetBlockedBy(n, github.IssueRef{Number: b})
	h.mustTick()
	if got := h.gh.BlockedByCalls(n); got != 0 {
		t.Errorf("BlockedBy(%d) called %d times, want 0", n, got)
	}
	if !h.has(n, "ard:waiting") {
		t.Errorf("not waiting: %v", h.issue(n).Labels)
	}
}

func TestGateBlockersDryRun(t *testing.T) {
	h := gateHarness(t, false, dryRun)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	b := h.gh.SeedIssue(github.Issue{Title: "b", Author: self, State: github.StateOpen, CreatedAt: t0, UpdatedAt: t0})
	h.gh.SetBlockedBy(n, github.IssueRef{Number: b})
	h.mustTick()
	if h.writes() != 0 || strings.Contains(strings.Join(h.issue(n).Labels, ","), "waiting") {
		t.Errorf("dry run wrote: %v", h.gh.Writes())
	}
}

func TestGateParkedBlocker(t *testing.T) {
	parkedIssue := func(label string) github.Issue {
		return github.Issue{Title: "b", Author: self, State: github.StateOpen, Labels: []string{label}, CreatedAt: t0, UpdatedAt: t0}
	}
	for _, label := range []string{"ard:hold", "ard:needs-human"} {
		t.Run("releases "+label, func(t *testing.T) {
			h := gateHarness(t, false)
			n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
			b := h.gh.SeedIssue(parkedIssue(label))
			h.gh.SetBlockedBy(n, github.IssueRef{Number: b})
			calls := 0
			h.loop.d.ReleaseParked = func(_ context.Context, got int) {
				calls++
				if got != n {
					t.Errorf("released issue %d, want %d", got, n)
				}
				h.gh.SetBlockedBy(n) // the link is dropped
			}
			h.mustTick()
			if calls != 1 {
				t.Fatalf("ReleaseParked called %d times", calls)
			}
			if !h.has(n, "ard:worker:engineer") || h.has(n, "ard:waiting") {
				t.Fatalf("not started after the release: %v", h.issue(n).Labels)
			}
		})
	}
	t.Run("all parked waits and logs the reason, release asked once", func(t *testing.T) {
		h := gateHarness(t, false)
		n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
		b := h.gh.SeedIssue(parkedIssue("ard:hold"))
		h.gh.SetBlockedBy(n, github.IssueRef{Number: b}) // a link the release cannot change
		calls := 0
		h.loop.d.ReleaseParked = func(context.Context, int) { calls++ }
		out := h.tickLogged()
		out += h.tickLogged()
		if calls != 1 {
			t.Fatalf("ReleaseParked called %d times over two ticks", calls)
		}
		if !h.has(n, "ard:waiting") || h.has(n, "ard:worker:engineer") {
			t.Fatalf("labels: %v", h.issue(n).Labels)
		}
		if !strings.Contains(out, "triage.gate_wait") || !strings.Contains(out, "reason=blocked_by_parked") {
			t.Fatalf("no gate_wait log in:\n%s", out)
		}
	})
	t.Run("a plain open blocker is not parked", func(t *testing.T) {
		h := gateHarness(t, false)
		n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
		b := h.gh.SeedIssue(github.Issue{Title: "b", Author: self, State: github.StateOpen, CreatedAt: t0, UpdatedAt: t0})
		h.gh.SetBlockedBy(n, github.IssueRef{Number: b})
		h.loop.d.ReleaseParked = func(context.Context, int) { t.Error("ReleaseParked called for an unparked blocker") }
		if out := h.tickLogged(); strings.Contains(out, "blocked_by_parked") {
			t.Fatalf("logged parked wait:\n%s", out)
		}
	})
	t.Run("nil hook keeps waiting", func(t *testing.T) {
		h := gateHarness(t, false)
		n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
		b := h.gh.SeedIssue(parkedIssue("ard:hold"))
		h.gh.SetBlockedBy(n, github.IssueRef{Number: b})
		h.mustTick()
		if !h.has(n, "ard:waiting") {
			t.Fatalf("labels: %v", h.issue(n).Labels)
		}
	})
}
