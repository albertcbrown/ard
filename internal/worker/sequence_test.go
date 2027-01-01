package worker

import (
	"context"
	"fmt"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/state"
)

// twoStage configures workers.order [test-engineer, engineer] and seeds an
// issue that requests role.
func twoStage(h *harness, role string) int {
	tw := config.Role{Kind: config.KindWorker, Name: "test-engineer", Dir: ".ard/workers/test-engineer", Agent: "claude", Timeout: h.cfg.Roles[0].Timeout,
		Reviewers: []string{"eng-review"}, Tests: "sh check.sh", DiffWarnLines: 1000, DiffMaxLines: 2000}
	h.cfg.Roles = append(h.cfg.Roles, tw)
	h.cfg.WorkerOrder = []string{"test-engineer", "engineer"}
	return h.gh.SeedIssue(github.Issue{Title: "Crash on start", Body: "b", Author: self,
		Labels: []string{labels.Request(labels.StageWorker, role), labels.Approved}, CreatedAt: t0, UpdatedAt: t0})
}

// stageAgent writes files and the test-engineer role file.
func (h *harness) stageAgent(files map[string]string) {
	h.ex.run = func(kind string, j executor.Job, hd executor.Handle) int {
		if kind == "test" {
			h.t.Errorf("a non-final stage ran tests")
			return 0
		}
		for p, c := range files {
			writeFile(h.t, hd.Worktree, p, c)
		}
		writeFile(h.t, hd.Worktree, fmt.Sprintf(".ard/%d/worker-test-engineer.md", j.Issue),
			"---\nrole: test-engineer\nstatus: done\nattempt: 1\n---\nWrote the tests.\n")
		return 0
	}
}

func TestFirstStageHandsOff(t *testing.T) {
	h := newHarness(t)
	n := twoStage(h, "test-engineer")
	h.code.shas[0] = h.commitFiles(map[string]string{"t_test.txt": "x"})
	h.stageAgent(map[string]string{"t_test.txt": "x"})
	h.mustTick()

	fc := h.only()
	w := fc.Opts.Worker
	if w == nil || w.Next != "engineer" || w.Hold != "" || w.PR != 0 || len(w.Reviewers) != 0 || w.Tests != closeout.TestsNone {
		t.Fatalf("worker result = %+v", w)
	}
	if len(h.prs()) != 0 {
		t.Errorf("a PR was opened by a non-final stage: %+v", h.prs())
	}
	if want := fmt.Sprintf("worker/engineer-%d-crash-on-start", n); h.code.br[0] != want {
		t.Errorf("branch = %q, want %q", h.code.br[0], want)
	}
}

func TestFinalStageOpensOnePR(t *testing.T) {
	h := newHarness(t, noTests)
	n := twoStage(h, "engineer")
	h.code.shas[0] = h.commitFiles(map[string]string{"a.txt": "x"})
	h.agentWrites(map[string]string{"a.txt": "x"}, roleDone, nil)
	h.mustTick()

	w := h.only().Opts.Worker
	if w == nil || w.Next != "" || w.PR == 0 {
		t.Fatalf("worker result = %+v", w)
	}
	if len(h.prs()) != 1 {
		t.Errorf("prs = %d, want 1", len(h.prs()))
	}
	if want := fmt.Sprintf("worker/engineer-%d-crash-on-start", n); h.code.br[0] != want {
		t.Errorf("branch = %q, want %q", h.code.br[0], want)
	}
}

func TestFirstStageHoldHandsOffNothing(t *testing.T) {
	h := newHarness(t)
	twoStage(h, "test-engineer")
	h.stageAgent(nil)
	h.mustTick()
	if w := h.only().Opts.Worker; w == nil || w.Next != "" || w.Hold == "" || len(h.prs()) != 0 {
		t.Errorf("worker result = %+v, prs %d", w, len(h.prs()))
	}
}

// TestNonFinalFinishWithPRNeverOpensPR covers the paths that end a job after a
// push: a non-final stage hands off (no hold) or holds, and opens no PR.
func TestNonFinalFinishWithPRNeverOpensPR(t *testing.T) {
	for _, tc := range []struct {
		name, hold string
		pushed     bool
		wantNext   string
		wantNil    bool
		wantHold   bool
	}{
		{"pushed, no hold hands off", "", true, "engineer", false, false},
		{"pushed, hold hands off nothing", "diff guard: x", true, "", false, true},
		{"not pushed, no hold", "", false, "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			n := twoStage(h, "test-engineer")
			jb := &job{l: h.loop, cfg: h.cfg, role: h.cfg.Roles[0], log: quiet, next: "engineer", pushed: tc.pushed,
				is: h.getIssue(n), sj: state.Job{ID: "j1", Issue: n}}
			jb.finishWithPR(context.Background(), step{}, tc.hold, closeout.Cause{})
			w := h.only().Opts.Worker
			switch {
			case tc.wantNil:
				if w != nil {
					t.Fatalf("worker result = %+v, want nil", w)
				}
			case w == nil || w.Next != tc.wantNext || (w.Hold != "") != tc.wantHold || w.PR != 0:
				t.Fatalf("worker result = %+v", w)
			}
			if len(h.prs()) != 0 {
				t.Errorf("PR opened: %+v", h.prs())
			}
		})
	}
}

// A conflict round (the branch exists) of a two-role sequence is claimed by the
// final role only, on the branch named for it, and hands off to nobody.
func TestConflictRoundClaimedByFinalRoleOnly(t *testing.T) {
	h := newHarness(t, noTests)
	tw := config.Role{Kind: config.KindWorker, Name: "test-engineer", Dir: ".ard/workers/test-engineer", Agent: "claude", Timeout: h.cfg.Roles[0].Timeout, DiffWarnLines: 1000, DiffMaxLines: 2000}
	h.cfg.Roles = append(h.cfg.Roles, tw)
	h.cfg.WorkerOrder = []string{"test-engineer", "engineer"}
	n, _, _ := conflictSetup(t, h, []string{"a.txt"}, true)
	requestConflictRound(t, h, n)
	h.agentWrites(map[string]string{"a.txt": "resolved\n"}, roleDone, nil)
	h.code.shas[0] = h.commitFiles(map[string]string{"a.txt": "resolved\n"})
	// Both roles are requested: only the final one may claim the round.
	if err := h.gh.AddLabels(context.Background(), n, labels.Request(labels.StageWorker, "test-engineer")); err != nil {
		t.Fatal(err)
	}
	h.mustTick()
	for _, f := range h.fin.got() {
		if f.Opts.Worker != nil && f.Opts.Worker.Next != "" {
			t.Errorf("a fix round handed off: %+v", f.Opts.Worker)
		}
	}
	if len(h.ex.jobs) == 0 {
		t.Fatal("nothing ran")
	}
	for _, j := range h.ex.jobs {
		if j.Role == "test-engineer" {
			t.Errorf("the first role claimed a conflict round")
		}
	}
}

// An unreadable lead record blocks a claim when workers.order is set, and is
// ignored (single worker) when it is not.
func TestUnreadableLeadRecord(t *testing.T) {
	for _, tc := range []struct {
		name  string
		order bool
		runs  bool
	}{{"with order", true, false}, {"without order", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, noTests)
			var n int
			if tc.order {
				n = twoStage(h, "engineer")
			} else {
				n = h.issue("Crash on start")
			}
			ctx := context.Background()
			sj, err := h.store.CreateJob(ctx, state.NewJob{Stage: "triage", Role: "lead", Issue: n})
			if err != nil {
				t.Fatal(err)
			}
			if err := h.store.SetCloseout(ctx, sj.ID, "closed", []byte(`{"Version":1,"Phase":"closed","Plan":{"Worker":5}}`)); err != nil {
				t.Fatal(err)
			}
			if err := h.store.Complete(ctx, sj.ID, nil); err != nil {
				t.Fatal(err)
			}
			h.code.shas[0] = h.commitFiles(map[string]string{"a.txt": "x"})
			h.agentWrites(map[string]string{"a.txt": "x"}, roleDone, nil)
			h.mustTick()
			if ran := len(h.fin.got()) == 1; ran != tc.runs {
				t.Errorf("job ran = %v, want %v", ran, tc.runs)
			}
		})
	}
}

// A maintainer adds the later role's request by hand while the earlier role's
// request label is still on the issue: only the later role is claimed, and the
// earlier one stays skipped after the later stage closes.
func TestEarlierRoleSkippedWhenLaterRequested(t *testing.T) {
	h := newHarness(t)
	n := twoStage(h, "engineer")
	h.gh.SeedIssue(github.Issue{Title: "Other", Body: "b", Author: self, State: github.StateClosed, CreatedAt: t0, UpdatedAt: t0})
	_ = n
	h.code.shas[0] = h.commitFiles(map[string]string{"t_test.txt": "x"})
	h.stageAgent(map[string]string{"t_test.txt": "x"})
	// Both requests are on the issue; the earlier role must not be claimed.
	h.gh.SeedIssue(github.Issue{Title: "Both", Body: "b", Author: self,
		Labels: []string{labels.Request(labels.StageWorker, "test-engineer"), labels.Request(labels.StageWorker, "engineer"), labels.Approved}, CreatedAt: t0, UpdatedAt: t0})
	h.mustTick()
	for _, fc := range h.fin.got() {
		if fc.Opts.Worker != nil && fc.Opts.Worker.Next != "" {
			t.Fatalf("the earlier role ran: %+v", fc.Opts.Worker)
		}
	}
}
