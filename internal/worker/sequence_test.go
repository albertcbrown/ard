package worker

import (
	"fmt"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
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
