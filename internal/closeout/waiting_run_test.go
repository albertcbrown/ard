package closeout

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/state"
)

func (e *env) blockedLead(blockers map[int][]github.IssueRef) Job {
	e.write(".ard/7/triage-lead.md", roleFile("lead", "blocked"))
	e.d.BlockedBy = refsReader(blockers)
	e.d.AppendEvent = e.store.AppendEvent
	return e.claim(StageTriage, "lead")
}

func (e *env) blockedEvents() []state.Event {
	e.t.Helper()
	evs, err := e.store.Events(context.Background(), state.EventFilter{})
	if err != nil {
		e.t.Fatal(err)
	}
	var out []state.Event
	for _, ev := range evs {
		if ev.Kind == state.EventTriageBlocked {
			out = append(out, ev)
		}
	}
	return out
}

func TestRunTriageBlockedWaits(t *testing.T) {
	open := func(n int) github.IssueRef { return github.IssueRef{Number: n, State: github.StateOpen} }
	e := newEnv(t)
	j := e.blockedLead(map[int][]github.IssueRef{7: {open(5)}, 5: {}})
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeWaiting {
		t.Fatalf("Run = %s, %v", out, err)
	}
	l := e.labels(7)
	if !l["ard:waiting"] || l["ard:needs-human"] || l["ard:triage:lead:running"] || l["ard:triage:lead:done"] {
		t.Errorf("labels = %v", l)
	}
	if n := e.markerComments(7, j.ID); n != 1 {
		t.Errorf("marker comments = %d, want 1", n)
	}
	evs := e.blockedEvents()
	if len(evs) != 1 || evs[0].Issue != 7 || !strings.Contains(string(evs[0].Data), "5") {
		t.Errorf("events = %+v", evs)
	}
}

func TestRunTriageBlockedNoWait(t *testing.T) {
	closedNP := github.IssueRef{Number: 5, State: github.StateClosed, StateReason: github.ReasonNotPlanned}
	open := github.IssueRef{Number: 6, State: github.StateOpen}
	for name, refs := range map[string]map[int][]github.IssueRef{
		"no link":         {7: {}},
		"dropped blocker": {7: {open, closedNP}, 6: {}},
		"read fails":      {},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			j := e.blockedLead(refs)
			out, err := New(e.d).Run(context.Background(), j)
			if err != nil || out != OutcomeNeedsHuman {
				t.Fatalf("Run = %s, %v", out, err)
			}
			if l := e.labels(7); !l["ard:needs-human"] || l["ard:waiting"] {
				t.Errorf("labels = %v", l)
			}
			if evs := e.blockedEvents(); len(evs) != 0 {
				t.Errorf("events = %+v", evs)
			}
		})
	}
}

func TestRunTriageBlockedUnlinkedPrerequisite(t *testing.T) {
	e := newEnv(t)
	e.write(".ard/7/triage-engineer.md", roleFile("engineer", "blocked", "blocked_by:\n  - issue: 9\n    kind: prerequisite"))
	e.d.BlockedBy = refsReader(map[int][]github.IssueRef{7: {{Number: 5, State: github.StateOpen}}, 5: {}})
	e.d.AppendEvent = e.store.AppendEvent
	j := e.claim(StageTriage, "engineer")
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeNeedsHuman {
		t.Fatalf("Run = %s, %v", out, err)
	}
	if l := e.labels(7); l["ard:waiting"] {
		t.Errorf("labels = %v", l)
	}
	if len(e.blockedEvents()) != 0 {
		t.Error("event recorded")
	}
}

func TestRunTriageBlockedDryRun(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	dr, err := effects.NewDryRun(effects.DryRunOptions{LedgerPath: filepath.Join(dir, "effects.jsonl"), Log: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := dr.Close(); err != nil {
			t.Errorf("dr.Close: %v", err)
		}
	}()
	e.d.Effects = dr
	j := e.blockedLead(map[int][]github.IssueRef{7: {{Number: 5, State: github.StateOpen}}, 5: {}})
	before := len(e.gh.Writes())
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeWaiting {
		t.Fatalf("Run = %s, %v", out, err)
	}
	if len(e.gh.Writes()) != before {
		t.Error("dry-run wrote to GitHub")
	}
	if len(e.blockedEvents()) != 0 {
		t.Error("dry-run recorded an event")
	}
	b, err := os.ReadFile(filepath.Join(dir, "effects.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "ard:waiting") {
		t.Errorf("ledger lacks ard:waiting: %s", b)
	}
}
