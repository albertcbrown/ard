package closeout

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/state"
)

func TestParseWorkerList(t *testing.T) {
	fm := func(w string) string {
		return "---\nrole: lead\nstatus: done\nattempt: 1\nworker: " + w + "\n---\nsummary\n"
	}
	rf, err := Parse([]byte(fm("[a, b]")))
	if err != nil || !reflect.DeepEqual(rf.WorkerList, []string{"a", "b"}) || rf.Worker != "" {
		t.Fatalf("list: %+v %v", rf, err)
	}
	rf, err = Parse([]byte(fm("a")))
	if err != nil || rf.Worker != "a" || rf.WorkerList != nil {
		t.Fatalf("text: %+v %v", rf, err)
	}
	for in, want := range map[string]string{
		"[]":              "a list needs 1 to 4 different names",
		"[a, b, c, d, e]": "a list needs 1 to 4 different names",
		"[a, a]":          "a list needs 1 to 4 different names",
		"[a, 1]":          "field worker: wrong type",
		"{x: y}":          "field worker: wrong type",
	} {
		if _, err := Parse([]byte(fm(in))); !errors.Is(err, ErrMalformed) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", in, err, want)
		}
	}
}

func TestBuildWorkerList(t *testing.T) {
	rs := roles{"triage/lead": true, "worker/engineer": true, "worker/test-engineer": true}
	lead := Job{Stage: StageTriage, Role: "lead", Issue: 7}
	p := Build(lead, RoleFile{Status: "done", WorkerList: []string{"test-engineer", "engineer"}}, rs)
	if !reflect.DeepEqual(p.WorkerList, []string{"test-engineer", "engineer"}) || p.Worker != "test-engineer" {
		t.Errorf("plan %+v", p)
	}
	p = Build(lead, RoleFile{Status: "done", WorkerList: []string{"engineer", "ghost"}}, rs)
	if p.WorkerList != nil || p.Worker != "" || len(p.Skipped) != 1 || p.Skipped[0].Entry != "worker:ghost" || p.Skipped[0].Why != "no such role" {
		t.Errorf("unknown name: %+v", p)
	}
}

func TestLeadWorkers(t *testing.T) {
	mk := func(pl Plan) state.Job {
		b, _ := json.Marshal(Record{Version: recordVersion, Phase: PhaseClosed, Job: Job{ID: "A", Role: "lead", Stage: StageTriage}, Plan: pl})
		return state.Job{ID: "A", CloseoutPlan: b}
	}
	names, list, _, ok, err := LeadWorkers(context.Background(), fakeCloseouts{[]state.Job{mk(Plan{Outcome: OutcomeDone, Worker: "a", WorkerList: []string{"a", "b"}})}}, 7)
	if err != nil || !ok || !list || !reflect.DeepEqual(names, []string{"a", "b"}) {
		t.Errorf("list: %v %v %v %v", names, list, ok, err)
	}
	names, list, _, ok, err = LeadWorkers(context.Background(), fakeCloseouts{[]state.Job{mk(Plan{Outcome: OutcomeDone, Worker: "a"})}}, 7)
	if err != nil || !ok || list || !reflect.DeepEqual(names, []string{"a"}) {
		t.Errorf("old record: %v %v %v %v", names, list, ok, err)
	}
}

func TestBuildWorkerHandOff(t *testing.T) {
	rs := roles{"worker/engineer": true, "worker/test-engineer": true, "reviewer/eng-review": true}
	j := Job{Stage: StageWorker, Role: "test-engineer", Issue: 7}
	rf := RoleFile{Status: "done", Next: []string{"review:eng-review"}}

	j.Worker = &WorkerResult{Next: "engineer", Reviewers: []string{"eng-review"}}
	p := Build(j, rf, rs)
	if p.Outcome != OutcomeDone {
		t.Fatalf("outcome %s %s", p.Outcome, p.Reason)
	}
	if got := lbls(p.Clear); !reflect.DeepEqual(got, []string{"7:ard:worker:engineer:done"}) {
		t.Errorf("clear %v", got)
	}
	if got := lbls(p.Requests); !reflect.DeepEqual(got, []string{"7:ard:worker:engineer"}) {
		t.Errorf("requests %v", got)
	}
	if got := lbls(p.Terminal); !reflect.DeepEqual(got, []string{"7:ard:worker:test-engineer:done"}) {
		t.Errorf("terminal %v", got)
	}
	if got := lbls(p.Remove); !reflect.DeepEqual(got, []string{"7:ard:worker:test-engineer:running"}) {
		t.Errorf("remove %v", got)
	}
	if len(p.Skipped) != 1 || p.Skipped[0].Why != "not the last worker" {
		t.Errorf("skipped %+v", p.Skipped)
	}
	lines := strings.Join(workerLines(j), "\n")
	if !strings.Contains(lines, "Handed off to the `engineer` worker") || strings.Contains(lines, "Tests:") || strings.Contains(lines, "PR:") {
		t.Errorf("lines %q", lines)
	}

	j.Worker = &WorkerResult{Next: "engineer", Hold: "diff guard: x"}
	if p := Build(j, rf, rs); p.Outcome != OutcomeNeedsHuman || len(p.Requests) != 0 {
		t.Errorf("hold: %+v", p)
	}
	j.Worker = &WorkerResult{Next: "gone"}
	if p := Build(j, rf, rs); p.Outcome != OutcomeNeedsHuman || !strings.Contains(p.Reason, "next worker gone is not a worker role") {
		t.Errorf("gone: %+v", p)
	}
}
