package worker

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/state"
)

func (h *harness) human(title, body string, lbls ...string) int {
	base := []string{labels.Request(labels.StageWorker, "engineer"), labels.Approved}
	return h.gh.SeedIssue(github.Issue{Title: title, Body: body, Author: "alice", Labels: append(base, lbls...), CreatedAt: t0, UpdatedAt: t0})
}

func (h *harness) admit(n int, hash string) {
	h.t.Helper()
	if err := h.store.SetAdmission(context.Background(), state.Admission{Issue: n, Mode: "label", Reason: "authorised-labeler", LabeledBy: "maint", BodyHash: hash, LabeledAt: t0}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) claimed() bool { return len(h.ex.ids()) > 0 }

func TestCandidates(t *testing.T) {
	run := func(t *testing.T, setup func(h *harness) int) *harness {
		h := newHarness(t, noTests)
		setup(h)
		h.agentWrites(map[string]string{"a.txt": "x"}, roleDone, nil)
		h.mustTick()
		return h
	}
	for name, tc := range map[string]struct {
		setup func(h *harness) int
		want  bool
	}{
		"app-authored passes without a record": {func(h *harness) int { return h.issue("t") }, true},
		"excluded: running": {func(h *harness) int {
			return h.issue("t", labels.Running(labels.StageWorker, "engineer"))
		}, false},
		"excluded: done":            {func(h *harness) int { return h.issue("t", labels.Done(labels.StageWorker, "engineer")) }, false},
		"excluded: executor failed": {func(h *harness) int { return h.issue("t", labels.ExecutorFailed) }, false},
		"excluded: needs-human":     {func(h *harness) int { return h.issue("t", labels.NeedsHuman) }, false},
		"excluded: hold":            {func(h *harness) int { return h.issue("t", labels.Hold) }, false},
		"approval required, missing": {func(h *harness) int {
			return h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{labels.Request(labels.StageWorker, "engineer")}, CreatedAt: t0})
		}, false},
		"approval not required": {func(h *harness) int {
			h.cfg.RequireApproval = false
			return h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{labels.Request(labels.StageWorker, "engineer")}, CreatedAt: t0})
		}, true},
		"human issue, no record": {func(h *harness) int { return h.human("t", "b") }, false},
		"human issue, equal hash": {func(h *harness) int {
			n := h.human("t", "b")
			h.admit(n, agentjob.BodyHash(h.getIssue(n)))
			return n
		}, true},
		"running triage job": {func(h *harness) int {
			n := h.issue("t")
			if _, err := h.store.CreateJob(context.Background(), state.NewJob{Stage: "triage", Role: "lead", Issue: n}); err != nil {
				t.Fatal(err)
			}
			return n
		}, false},
		"running review job": {func(h *harness) int {
			n := h.issue("t")
			if _, err := h.store.CreateJob(context.Background(), state.NewJob{Stage: "review", Role: "eng-review", Issue: n, PR: 99, Branch: "b"}); err != nil {
				t.Fatal(err)
			}
			return n
		}, false},
		"running worker job of another role": {func(h *harness) int {
			n := h.issue("t")
			if _, err := h.store.CreateJob(context.Background(), state.NewJob{Stage: "worker", Role: "other", Issue: n}); err != nil {
				t.Fatal(err)
			}
			return n
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := run(t, tc.setup)
			if h.claimed() != tc.want {
				t.Errorf("claimed = %v, want %v", h.claimed(), tc.want)
			}
		})
	}
	t.Run("closed issue", func(t *testing.T) {
		h := newHarness(t, noTests)
		h.gh.SeedIssue(github.Issue{Title: "t", Author: self, State: github.StateClosed, Labels: []string{labels.Request(labels.StageWorker, "engineer"), labels.Approved}, CreatedAt: t0})
		h.mustTick()
		if h.claimed() {
			t.Error("claimed a closed issue")
		}
	})
}

func TestChangedBodyIsRegatedOnce(t *testing.T) {
	h := newHarness(t, noTests)
	n := h.human("t", "edited body")
	h.admit(n, agentjob.BodyHash(github.Issue{Title: "t", Body: "original body"}))
	h.mustTick()
	h.mustTick()
	if h.claimed() || !h.has(n, labels.NeedsHuman) {
		t.Fatal("a changed issue must be parked")
	}
	cs := h.comments(n)
	if len(cs) != 1 || !strings.HasPrefix(cs[0].Body, "<!-- ard:worker regate body=") || !strings.Contains(cs[0].Body, labels.Pending) {
		t.Errorf("comments = %+v", cs)
	}
	a, err := h.store.Admission(context.Background(), n)
	if err != nil || a.RegatedHash != agentjob.BodyHash(h.getIssue(n)) {
		t.Errorf("admission = %+v, %v", a, err)
	}
}

func TestDryRunClaimsNothing(t *testing.T) {
	h := newHarness(t, noTests, dryRun)
	n := h.issue("t")
	h.agentWrites(map[string]string{"a.txt": "x"}, roleDone, nil)
	h.mustTick()
	if h.claimed() || len(h.jobs()) != 0 || h.has(n, labels.Running(labels.StageWorker, "engineer")) || len(h.prs()) != 0 {
		t.Error("dry-run claimed something")
	}
	if h.pool.offers != 1 || len(h.pool.last) != 0 {
		t.Errorf("offers %d last %v", h.pool.offers, h.pool.last)
	}
	if b, _ := os.ReadFile(h.ledger); len(b) != 0 {
		t.Errorf("ledger = %s", b)
	}
}

func TestNoWorkerRolesOffersNothing(t *testing.T) {
	h := newHarness(t)
	h.cfg.Roles = h.cfg.Roles[1:]
	h.issue("t")
	h.mustTick()
	if h.pool.offers != 1 || len(h.pool.last) != 0 || h.claimed() {
		t.Errorf("offers %d last %v", h.pool.offers, h.pool.last)
	}
}

func TestCandidatePriority(t *testing.T) {
	h := newHarness(t, noTests)
	p3 := h.issue("p3", labels.P3)
	plain := h.issue("plain")
	p1 := h.issue("p1", labels.P1)
	h.mustTick()
	prios := map[int]int{}
	for _, c := range h.pool.last {
		prios[c.Number] = c.Priority
	}
	want := map[int]int{p3: 3, plain: 2, p1: 1}
	for n, w := range want {
		if got, ok := prios[n]; !ok || got != w {
			t.Errorf("issue %d priority = %d (offered %v), want %d", n, got, ok, w)
		}
	}
}

func TestP0BeyondOldest50IsFound(t *testing.T) {
	h := newHarness(t, noTests)
	for i := 0; i < 55; i++ {
		h.issue("plain")
	}
	p0 := h.issue("urgent", labels.P0)
	h.mustTick()
	var found bool
	for _, c := range h.pool.last {
		if c.Number == p0 {
			found = c.Priority == 0
		}
	}
	if !found {
		t.Fatalf("the P0 issue %d was not offered with priority 0", p0)
	}
	seen := map[int]bool{}
	for _, c := range h.pool.last {
		if seen[c.Number] {
			t.Errorf("issue %d offered twice", c.Number)
		}
		seen[c.Number] = true
	}
}

func TestCandidatesAutoApproval(t *testing.T) {
	gate := func(t *testing.T, h *harness, n int, reason string) {
		t.Helper()
		data := `{"verdict":"start","reason":"` + reason + `","worker":"engineer"}`
		e := state.Event{Kind: state.EventGate, Issue: n, Stage: "triage", Role: "lead", Data: []byte(data), At: t0.Add(-time.Hour)}
		if err := h.store.AppendEvent(context.Background(), e); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range map[string]struct {
		mode   string
		reason string // "" records no event
		replan bool
		want   bool
	}{
		"auto with a recorded decision":    {config.ApprovalAuto, "auto-approved", false, true},
		"auto without a decision":          {config.ApprovalAuto, "", false, false},
		"auto, latest gate event is other": {config.ApprovalAuto, "start", false, false},
		"decision older than a new triage": {config.ApprovalAuto, "auto-approved", true, false},
		"manual ignores the decision":      {config.ApprovalManual, "auto-approved", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, noTests)
			h.cfg.Approval.Mode = tc.mode
			n := h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{labels.Request(labels.StageWorker, "engineer")}, CreatedAt: t0})
			if tc.reason != "" {
				gate(t, h, n, tc.reason)
			}
			if tc.replan {
				j, err := h.store.CreateJob(context.Background(), state.NewJob{Stage: "triage", Role: "engineer", Issue: n})
				if err != nil {
					t.Fatal(err)
				}
				if err := h.store.SetCloseout(context.Background(), j.ID, "closed", []byte(`{}`)); err != nil {
					t.Fatal(err)
				}
			}
			h.agentWrites(map[string]string{"a.txt": "x"}, roleDone, nil)
			h.mustTick()
			if h.claimed() != tc.want {
				t.Errorf("claimed = %v, want %v", h.claimed(), tc.want)
			}
		})
	}
}
