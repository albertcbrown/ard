package closeout

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPrepareConflictRoundMainPaths: in a conflict round a path equal to its
// content at the merged main tip is not a worker write.
func TestPrepareConflictRoundMainPaths(t *testing.T) {
	type tc struct {
		name    string
		noTip   bool
		badTip  string
		after   func(e *env) // worker edits after the merge
		outcome Outcome
		reason  string
	}
	tests := []tc{
		{name: "main-only changes are skipped", outcome: OutcomeDone},
		{name: "worker edits a costs file", outcome: OutcomeNeedsHuman,
			after:  func(e *env) { e.write(".ard/7/costs/a.json", "{\"w\":1}") },
			reason: ".ard/7/costs/a.json (not writable by worker:engineer)"},
		{name: "worker edits plan.md", outcome: OutcomeNeedsHuman,
			after:  func(e *env) { e.write(".ard/7/plan.md", "worker rewrite\n") },
			reason: ".ard/7/plan.md"},
		{name: "worker edits another role's file", outcome: OutcomeNeedsHuman,
			after:  func(e *env) { e.write(".ard/7/triage-lead.md", "x") },
			reason: ".ard/7/triage-lead.md"},
		{name: "worker deletes a file main changed", outcome: OutcomeNeedsHuman,
			after: func(e *env) {
				if err := os.Remove(filepath.Join(e.repo, ".ard/7/other.md")); err != nil {
					t.Fatal(err)
				}
			},
			reason: ".ard/7/other.md"},
		{name: "not a conflict round", noTip: true, outcome: OutcomeNeedsHuman, reason: "not writable by worker:engineer"},
		{name: "malformed tip is ignored", badTip: "main", outcome: OutcomeNeedsHuman, reason: "not writable by worker:engineer"},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			j := e.claim(StageWorker, "engineer")
			j.BaseSHA = e.base
			j.PR = 5
			// main moves on: ard's committer and a maintainer write under .ard/7/.
			e.write(".ard/7/costs/a.json", "{\"main\":1}")
			e.write(".ard/7/plan.md", "# Plan for #7\n\n## Design\nmain edit\n")
			e.write(".ard/7/other.md", "main changed it")
			tip := e.commitAll("main")
			j.Worker = &WorkerResult{PR: 5, Tests: TestsNone, MainTip: tip}
			if c.noTip {
				j.Worker.MainTip = ""
			}
			if c.badTip != "" {
				j.Worker.MainTip = c.badTip
			}
			e.write(".ard/7/worker-engineer.md", roleFile("engineer", "done"))
			if c.after != nil {
				c.after(e)
			}
			rec, err := Prepare(context.Background(), j, e.d)
			if err != nil {
				t.Fatal(err)
			}
			if rec.Plan.Outcome != c.outcome {
				t.Fatalf("outcome = %s (%s), want %s", rec.Plan.Outcome, rec.Plan.Reason, c.outcome)
			}
			if c.reason != "" && !strings.Contains(rec.Plan.Reason, c.reason) {
				t.Errorf("reason = %q, want %q", rec.Plan.Reason, c.reason)
			}
			if c.outcome == OutcomeDone {
				for _, p := range paths(rec.Plan) {
					if p != ".ard/7/worker-engineer.md" && !strings.HasPrefix(p, ".ard/7/logs/") {
						t.Errorf("committed main-only path %s", p)
					}
				}
			}
		})
	}
}

func TestPrepareConflictRoundMainTipReadFails(t *testing.T) {
	e := newEnv(t)
	j := e.claim(StageWorker, "engineer")
	j.BaseSHA = e.base
	j.PR = 5
	e.write(".ard/7/costs/a.json", "{}")
	tip := e.commitAll("main")
	j.Worker = &WorkerResult{PR: 5, Tests: TestsNone, MainTip: tip}
	e.write(".ard/7/worker-engineer.md", roleFile("engineer", "done"))
	e.d.BaseFile = func(context.Context, string, string, string, int64) ([]byte, bool, error) {
		return nil, false, errors.New("boom")
	}
	if _, err := Prepare(context.Background(), j, e.d); err == nil {
		t.Fatal("want an error when main's file cannot be read")
	}
}

func TestPrepareConflictRoundManyMainPaths(t *testing.T) {
	e := newEnv(t)
	j := e.claim(StageWorker, "engineer")
	j.BaseSHA = e.base
	j.PR = 5
	for i := 0; i <= maxFiles; i++ {
		e.write(".ard/7/costs/"+strings.Repeat("a", i+1)+".json", "{}")
	}
	tip := e.commitAll("main")
	j.Worker = &WorkerResult{PR: 5, Tests: TestsNone, MainTip: tip}
	e.write(".ard/7/worker-engineer.md", roleFile("engineer", "done"))
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Plan.Outcome != OutcomeDone {
		t.Fatalf("outcome = %s (%s)", rec.Plan.Outcome, rec.Plan.Reason)
	}
}
