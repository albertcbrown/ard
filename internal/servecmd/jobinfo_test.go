package servecmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agent/claude"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/ui"
)

const testToken = "tok-PLANTED-"

func openStore(t *testing.T) *state.Store {
	t.Helper()
	s, err := state.Open(context.Background(), t.TempDir(), state.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func logName(j state.Job, off time.Duration) string {
	return fmt.Sprintf("%s-%s-%s.log", j.Stage, j.Role, j.CreatedAt.Add(off).UTC().Format("20060102T150405.000Z"))
}

// commitFiles commits files (path -> content) on main of a bare repo and
// returns it with the seed ref pointing at that commit.
func commitFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	bare, clone := gittest.NewRemote(t)
	for p, c := range files {
		full := filepath.Join(clone, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gittest.Run(t, clone, "add", "-A")
	gittest.Run(t, clone, "commit", "-m", "files")
	gittest.Run(t, clone, "push", "origin", "main")
	gittest.Run(t, bare, "update-ref", seedRef, "main")
	return bare
}

func newJob(t *testing.T, s *state.Store, issue int) state.Job {
	t.Helper()
	j, err := s.CreateJob(context.Background(), state.NewJob{Stage: "worker", Role: "engineer", Issue: issue, Branch: "ard/x"})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestJobInfoFacts(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	c := 0.25
	if _, err := s.RecordStepUsage(context.Background(), j.ID, "s1", state.StepUsage{Tokens: &state.Tokens{Input: 10, Output: 20}, CostUSD: &c}); err != nil {
		t.Fatal(err)
	}
	src := newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{"x": "y"}))
	f, _, err := src.Job(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if f.ID != j.ID || f.Stage != "worker" || f.Role != "engineer" || f.Branch != "ard/x" || f.CostUSD == nil || *f.CostUSD != 0.25 || f.Tokens == nil || f.Tokens.Output != 20 {
		t.Fatalf("facts = %+v", f)
	}
	if _, _, err := src.Job(context.Background(), "nope"); err == nil {
		t.Error("unknown job: want error")
	}
}

func TestJobInfoFiles(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	files := map[string]string{
		".ard/5/worker-engineer.md":                "closeout body",
		".ard/5/logs/" + logName(j, time.Second):   "redacted log",
		".ard/5/logs/" + logName(j, -time.Hour):    "older attempt",
		".ard/5/costs/" + j.ID + ".json":           "{}",
		".ard/5/logs/worker-engineer-bad.log":      "x",
		".ard/5/logs/worker-engineer-x-" + "1.log": "x",
	}
	src := newJobInfoSource(s, gitx.New(""), commitFiles(t, files))
	_, got, err := src.Job(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[2].Label != "prompt" || got[2].Present {
		t.Fatalf("files = %+v", got)
	}
	for _, f := range got {
		if f.Label != "prompt" && !f.Present {
			t.Errorf("%s not present: %+v", f.Label, f)
		}
	}
	if want := ".ard/5/logs/" + logName(j, time.Second); got[1].Path != want {
		t.Errorf("log = %q, want %q", got[1].Path, want)
	}
	c, ok, err := src.File(context.Background(), j.ID, got[1].Path)
	if err != nil || !ok || c != "redacted log" {
		t.Fatalf("File log = %q %v %v", c, ok, err)
	}

	// No committed log: Present false, "no redacted copy yet".
	src = newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{".ard/5/worker-engineer.md": "x"}))
	_, got, err = src.Job(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got[1].Present || got[1].Note != ui.NoRedactedCopy || got[3].Present {
		t.Fatalf("files = %+v", got)
	}
	if _, ok, err := src.File(context.Background(), j.ID, got[1].Path); ok || err == nil {
		t.Errorf("File of missing log = %v %v, want an error", ok, err)
	}
}

// TestJobInfoRedaction plants a token in a raw host log and commits only the
// redacted copy: the source returns the copy and never touches the host log.
func TestJobInfoRedaction(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	token := testToken + strings.Repeat("Z", 8)
	home := t.TempDir()
	host := filepath.Join(home, ".ard", "work", "o", "r", "logs", "5")
	if err := os.MkdirAll(host, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(host, logName(j, 0)), []byte("secret "+token), 0o644); err != nil {
		t.Fatal(err)
	}
	src := newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{".ard/5/logs/" + logName(j, 0): "secret [REDACTED]"}))
	_, files, err := src.Job(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	c, ok, err := src.File(context.Background(), j.ID, files[1].Path)
	if err != nil || !ok || strings.Contains(c, token) || !strings.Contains(c, "[REDACTED]") {
		t.Fatalf("File = %q %v %v", c, ok, err)
	}
	// Without a committed copy, nothing from the host log appears.
	src = newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{"x": "y"}))
	_, files, _ = src.Job(context.Background(), j.ID)
	for _, p := range []string{filepath.Join(host, logName(j, 0)), files[1].Path} {
		if c, ok, _ := src.File(context.Background(), j.ID, p); ok || strings.Contains(c, token) {
			t.Errorf("File(%q) = %q %v", p, c, ok)
		}
	}
}

func TestJobInfoFilePathRejected(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	other := newJob(t, s, 6)
	src := newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{".ard/6/worker-engineer.md": "o", ".ard/5/plan.md": "p"}))
	for _, p := range []string{"../x", ".ard/5/../6/worker-engineer.md", "/etc/passwd", "/home/u/.ard/work/o/r/logs/5/a.log", ".ard/6/worker-engineer.md", ".ard/5/plan.md", ""} {
		if c, ok, err := src.File(context.Background(), j.ID, p); err == nil {
			t.Errorf("File(%q) = %q %v, want error", p, c, ok)
		}
	}
	if _, ok, err := src.File(context.Background(), other.ID, ".ard/6/worker-engineer.md"); !ok || err != nil {
		t.Errorf("own file: %v %v", ok, err)
	}
}

func TestJobInfoOversize(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	src := newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{".ard/5/worker-engineer.md": strings.Repeat("a", maxJobFile+1)}))
	if _, _, err := src.File(context.Background(), j.ID, ".ard/5/worker-engineer.md"); err == nil {
		t.Fatal("oversize: want error")
	}
}

func TestJobInfoAttemptsPickNearest(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	files := map[string]string{
		".ard/5/logs/" + logName(j, 2*time.Second):  "near",
		".ard/5/logs/" + logName(j, 5*time.Minute):  "far",
		".ard/5/logs/" + logName(j, -3*time.Minute): "other",
	}
	src := newJobInfoSource(s, gitx.New(""), commitFiles(t, files))
	_, got, err := src.Job(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	c, ok, err := src.File(context.Background(), j.ID, got[1].Path)
	if err != nil || !ok || c != "near" {
		t.Fatalf("log = %q %v %v", c, ok, err)
	}
}

var _ committedLogs = (*jobInfoSource)(nil)

func TestJobInfoCommittedLog(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	tests := []struct {
		name    string
		id      string
		files   map[string]string
		want    string
		wantOK  bool
		wantErr bool
	}{
		{"log committed", j.ID, map[string]string{".ard/5/logs/" + logName(j, time.Second): "redacted log"}, "redacted log", true, false},
		{"jsonl sibling preferred", j.ID, map[string]string{
			".ard/5/logs/" + logName(j, time.Second):                                        "readable",
			".ard/5/logs/" + strings.TrimSuffix(logName(j, time.Second), ".log") + ".jsonl": "raw"}, "raw", true, false},
		{"jsonl alone is not a log", j.ID, map[string]string{".ard/5/logs/" + strings.TrimSuffix(logName(j, time.Second), ".log") + ".jsonl": "raw"}, "", false, false},
		{"old jsonl-only .log", j.ID, map[string]string{".ard/5/logs/" + logName(j, time.Second): `{"type":"x"}`}, `{"type":"x"}`, true, false},
		{"no log committed", j.ID, map[string]string{".ard/5/worker-engineer.md": "x"}, "", false, false},
		{"log outside window", j.ID, map[string]string{".ard/5/logs/" + logName(j, -time.Hour): "old"}, "", false, false},
		{"unknown job", "nope", map[string]string{".ard/5/worker-engineer.md": "x"}, "", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := newJobInfoSource(s, gitx.New(""), commitFiles(t, tt.files))
			got, ok, err := src.CommittedLog(context.Background(), tt.id)
			if (err != nil) != tt.wantErr || ok != tt.wantOK || got != tt.want {
				t.Fatalf("CommittedLog = %q, %v, %v; want %q, %v, err=%v", got, ok, err, tt.want, tt.wantOK, tt.wantErr)
			}
		})
	}
}

func TestIssueJobsMapping(t *testing.T) {
	ctx := context.Background()
	s := openStore(t)
	done := newJob(t, s, 5)
	c := 0.5
	if err := s.SetPR(ctx, done.ID, 9); err != nil {
		t.Fatal(err)
	}
	if err := s.Complete(ctx, done.ID, &c); err != nil {
		t.Fatal(err)
	}
	run := newJob(t, s, 5)
	newJob(t, s, 6)
	src := newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{"x": "y"}))
	got, err := src.IssueJobs(ctx, 5)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %d jobs, err %v", len(got), err)
	}
	d, r := got[0], got[1]
	if d.JobID != done.ID || d.Status != "done" || d.PR != 9 || d.CostUSD == nil || *d.CostUSD != 0.5 || d.End.IsZero() || d.Duration != d.End.Sub(d.Start) {
		t.Errorf("done job = %+v", d)
	}
	if r.JobID != run.ID || r.Status != "running" || r.Duration != 0 || !r.End.IsZero() || r.CostUSD != nil || r.Stage != "worker" || r.Role != "engineer" {
		t.Errorf("running job = %+v", r)
	}
}

func TestJobInfoPrompt(t *testing.T) {
	s := openStore(t)
	j := newJob(t, s, 5)
	const rp = ".ard/workers/engineer/prompt.txt"
	bare := commitFiles(t, map[string]string{rp: "old prompt\nrules"})
	base := strings.TrimSpace(gittest.Run(t, bare, "rev-parse", "main"))
	src := newJobInfoSource(s, gitx.New(""), bare)
	ctx := context.Background()

	// No handle: the current committed copy, with a note.
	_, files, err := src.Job(ctx, j.ID)
	if err != nil || len(files) != 4 || files[2].Label != "prompt" || !files[2].Present {
		t.Fatalf("files = %+v %v", files, err)
	}
	p, err := src.Prompt(ctx, j.ID)
	if err != nil || !p.RolePromptOK || p.RolePrompt != "old prompt\nrules" || !strings.Contains(p.Note, "config snapshot not found") {
		t.Fatalf("fallback = %+v %v", p, err)
	}
	want := claude.UserMessage(agent.Spec{Stage: "worker", Role: "engineer", Issue: 5, PromptFile: "engineer/prompt.txt", Untrusted: p.Inputs})
	if p.UserMessage != want || p.UserMessageOK || len(p.Inputs) != 2 || p.Inputs[0] != ".ard-input/5/issue.md" {
		t.Errorf("message/inputs = %+v", p)
	}

	// A handle with a base SHA the clone has: that snapshot is read.
	if err := s.SetHandle(ctx, j.ID, json.RawMessage(`{"BaseSHA":"`+base+`"}`)); err != nil {
		t.Fatal(err)
	}
	p, err = src.Prompt(ctx, j.ID)
	if err != nil || !p.RolePromptOK || strings.Contains(p.Note, "config snapshot not found") {
		t.Fatalf("snapshot = %+v %v", p, err)
	}
	// An unknown base SHA falls back.
	if err := s.SetHandle(ctx, j.ID, json.RawMessage(`{"BaseSHA":"`+strings.Repeat("0", 40)+`"}`)); err != nil {
		t.Fatal(err)
	}
	if p, _ = src.Prompt(ctx, j.ID); !p.RolePromptOK || !strings.Contains(p.Note, "config snapshot not found") {
		t.Errorf("unknown sha = %+v", p)
	}

	// No blob: a note, not an error; no prompt file present.
	src = newJobInfoSource(s, gitx.New(""), commitFiles(t, map[string]string{"x": "y"}))
	p, err = src.Prompt(ctx, j.ID)
	if err != nil || p.RolePromptOK || !strings.Contains(p.Note, "role prompt not found") {
		t.Fatalf("missing = %+v %v", p, err)
	}
	if _, files, _ = src.Job(ctx, j.ID); files[2].Present {
		t.Error("prompt must not be present without a blob")
	}

	// Stage paths.
	for stage, dir := range map[string]string{"triage": "triage", "worker": "workers", "review": "reviewers"} {
		if got := promptPath(state.Job{Stage: stage, Role: "r1", Issue: 1}); got != ".ard/"+dir+"/r1/prompt.txt" {
			t.Errorf("%s: %q", stage, got)
		}
	}
	if promptPath(state.Job{Stage: "scanner", Role: "x"}) != "" || promptPath(state.Job{Stage: "worker", Role: "../x", Issue: 1}) != "" {
		t.Error("scanner and bad roles have no prompt")
	}
}

func TestCommittedPathREAcceptsJSONL(t *testing.T) {
	for p, want := range map[string]bool{
		".ard/5/logs/worker-engineer-20260102T030405Z.jsonl": true,
		".ard/5/logs/worker-engineer-20260102T030405Z.log":   true,
		".ard/5/logs/worker-engineer-20260102T030405Z.txt":   false,
		".ard/5/logs/../x.jsonl":                             false,
		".ard/5/logs/A/b.jsonl":                              false,
	} {
		if got := committedPathRE.MatchString(p); got != want {
			t.Errorf("committedPathRE(%q) = %v, want %v", p, got, want)
		}
	}
}
