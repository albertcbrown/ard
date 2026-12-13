package servecmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/logtail"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/ui"
)

type fakeJobs struct{ jobs map[string]state.Job }

func (f fakeJobs) Job(_ context.Context, id string) (state.Job, error) { return f.jobs[id], nil }
func (f fakeJobs) JobUsage(context.Context, string) (state.JobUsage, error) {
	return state.JobUsage{}, nil
}

func (f fakeJobs) IssueJobs(context.Context, int) ([]state.Job, error) { return nil, nil }

type fakeCommitted struct {
	content string
	ok      bool
}

func (f fakeCommitted) CommittedLog(context.Context, string) (string, bool, error) {
	return f.content, f.ok, nil
}

func TestAgentLogNeverOpensRawLog(t *testing.T) {
	secret := "tok" + "en-" + strings.Repeat("Zx9", 6)
	dir := t.TempDir()
	jobs := fakeJobs{jobs: map[string]state.Job{}}
	add := func(id string, status state.Status, tail string) {
		lp := filepath.Join(dir, id+".log")
		h, _ := json.Marshal(executor.Handle{JobID: id, LogPath: lp})
		jobs.jobs[id] = state.Job{ID: id, Stage: "worker", Role: "engineer", Status: status, Handle: h}
		// The raw log is unreadable: any attempt to open it fails the call.
		if err := os.WriteFile(lp, []byte(`{"type":"assistant","message":{"content":[{"type":"text","text":"RAW `+secret+`"}]}}`), 0o000); err != nil {
			t.Fatal(err)
		}
		if tail != "" {
			if err := os.WriteFile(lp+logtail.Suffix, []byte(tail), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	line := `{"type":"assistant","message":{"content":[{"type":"text","text":"tail text"}]}}`
	add("run", state.StatusRunning, line+"\n")
	add("runnotail", state.StatusRunning, "")
	add("done", state.StatusDone, line) // a tail left behind is ignored once finished
	jobs.jobs["scan"] = state.Job{ID: "scan", Stage: "scanner", Role: "cve", Status: state.StatusRunning}

	src := newAgentLogSource(jobs, fakeCommitted{content: `{"role":"assistant","content":"filtered"}` + "\n", ok: true})
	res, err := src.AgentLog(t.Context(), "run")
	if err != nil || res.State != ui.LogRunning || len(res.Entries) != 1 || res.Entries[0].Lines[0].Text != "tail text" {
		t.Fatalf("running: %+v %v", res, err)
	}
	if res, err = src.AgentLog(t.Context(), "runnotail"); err != nil || res.State != ui.LogRunning || len(res.Entries) != 0 {
		t.Fatalf("running without tail: %+v %v", res, err)
	}
	res, err = src.AgentLog(t.Context(), "done")
	if err != nil || res.State != ui.LogRedacted || len(res.Entries) != 1 || res.Entries[0].Lines[0].Text != "filtered" {
		t.Fatalf("finished: %+v %v", res, err)
	}
	for _, e := range res.Entries {
		if strings.Contains(e.Raw, secret) || strings.Contains(e.Raw, "tail text") {
			t.Errorf("finished entry leaks raw content: %+v", e)
		}
	}
	src.committed = fakeCommitted{}
	if res, _ = src.AgentLog(t.Context(), "done"); res.State != ui.LogWithheld || len(res.Entries) != 0 {
		t.Errorf("not committed: %+v", res)
	}
	if res, _ = src.AgentLog(t.Context(), "scan"); res.State != ui.LogNone {
		t.Errorf("scanner job: %+v", res)
	}
}
