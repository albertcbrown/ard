package closeout

import (
	"context"
	"os"
	"strings"
	"testing"
)

const (
	claudeStream = `{"type":"system","subtype":"init","session_id":"s1","tools":["Bash"]}
{"type":"assistant","timestamp":"2026-01-01T23:30:05Z","message":{"content":[{"type":"text","text":"Running the build."}]}}
{"type":"assistant","timestamp":"2026-01-01T23:30:06Z","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go test ./..."}}]}}
{"type":"user","timestamp":"2026-01-01T23:30:20Z","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok pkg1"}]}}
`
	kimiStream = `{"role":"assistant","content":"Looking at the file.","tool_calls":[{"function":{"name":"Shell","arguments":"{\"command\":\"cat a.txt\"}"}}]}
{"role":"tool","content":"hello"}
{"role":"assistant","content":"done"}
`
)

// prepareStream stages a job whose host log holds stream and returns the plan.
func prepareStream(t *testing.T, stream string) (*env, Record) {
	t.Helper()
	e := newEnv(t)
	j := e.claim(StageTriage, "lead")
	e.write(".ard/7/triage-lead.md", roleFile("lead", "done"))
	if err := os.WriteFile(j.LogPath, []byte(stream), 0o600); err != nil {
		t.Fatal(err)
	}
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	return e, rec
}

const (
	logFile   = ".ard/7/logs/triage-lead-20260102T030405Z.log"
	jsonlFile = ".ard/7/logs/triage-lead-20260102T030405Z.jsonl"
)

func TestPrepareLogWritesBothFiles(t *testing.T) {
	for _, tc := range []struct {
		name, stream, agent, want string
	}{
		{"claude", claudeStream, "agent:   claude", "Bash(go test ./...)"},
		{"kimi", kimiStream, "agent:   kimi", "Looking at the file."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, rec := prepareStream(t, tc.stream)
			if got := staged(t, rec.Plan, jsonlFile); got != tc.stream {
				t.Errorf(".jsonl = %q, want the stream", got)
			}
			got := staged(t, rec.Plan, logFile)
			for _, w := range []string{tc.agent, "stage:   triage/lead", "job:     ", tc.want} {
				if !strings.Contains(got, w) {
					t.Errorf(".log lacks %q:\n%s", w, got)
				}
			}
			if strings.Contains(got, `"type"`) || strings.Contains(got, `"role"`) {
				t.Errorf(".log still holds raw JSON:\n%s", got)
			}
			if rec.Plan.LogPath != logFile || rec.Plan.LogWithheld {
				t.Errorf("plan = %+v", rec.Plan)
			}
		})
	}
}

func TestPrepareLogUnparsedLineVerbatim(t *testing.T) {
	_, rec := prepareStream(t, claudeStream+"{not json\nmake: plain output\n")
	got := staged(t, rec.Plan, logFile)
	for _, w := range []string{"{not json", "make: plain output"} {
		if !strings.Contains(got, w) {
			t.Errorf(".log dropped %q:\n%s", w, got)
		}
	}
}

func TestPrepareLogEmpty(t *testing.T) {
	_, rec := prepareStream(t, "")
	if staged(t, rec.Plan, jsonlFile) != "" || rec.Plan.LogWithheld {
		t.Errorf("plan = %+v", rec.Plan)
	}
}

func TestPrepareLogFirstScanFlagsWithholdsBoth(t *testing.T) {
	_, rec := prepareStream(t, claudeStream+`{"type":"assistant","message":{"content":[{"type":"text","text":"`+planted()+`"}]}}`+"\n")
	assertWithheld(t, rec)
}

func TestPrepareLogSecretAfterUnescape(t *testing.T) {
	// "s" written as a JSON escape: only the decoded, rendered text holds the token.
	tok := strings.Replace(planted(), "s", `\u0073`, 1)
	stream := claudeStream + `{"type":"assistant","message":{"content":[{"type":"text","text":"key ` + tok + `"}]}}` + "\n"
	_, rec := prepareStream(t, stream)
	assertWithheld(t, rec)
}

func assertWithheld(t *testing.T, rec Record) {
	t.Helper()
	if !rec.Plan.LogWithheld || rec.Plan.LogPath != "" {
		t.Errorf("plan = %+v", rec.Plan)
	}
	for _, p := range paths(rec.Plan) {
		if strings.Contains(p, "/logs/") {
			t.Errorf("%s committed", p)
		}
	}
	for _, f := range rec.Plan.Files {
		if strings.HasSuffix(f.Path, ".jsonl") {
			t.Errorf("%s committed", f.Path)
		}
	}
}

func TestPrepareLogScannerDownWithholdsBoth(t *testing.T) {
	e := newEnv(t)
	e.d.NewRedactor = func(Job) (Redactor, error) { return brokenRedactor{}, nil }
	j := e.claim(StageTriage, "lead")
	e.write(".ard/7/triage-lead.md", roleFile("lead", "done"))
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	assertWithheld(t, rec)
}

func TestPrepareLogCap(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(claudeStream)
	line := `{"type":"assistant","timestamp":"2026-01-01T23:31:00Z","message":{"content":[{"type":"text","text":"` + strings.Repeat("word ", 200) + `"}]}}` + "\n"
	for sb.Len() < 3<<20 {
		sb.WriteString(line)
	}
	_, rec := prepareStream(t, sb.String())
	jl := staged(t, rec.Plan, jsonlFile)
	if len(jl) > maxFileBytes || !strings.Contains(jl, "log truncated") {
		t.Fatalf(".jsonl: %d bytes, truncated marker %v", len(jl), strings.Contains(jl, "log truncated"))
	}
	lg := staged(t, rec.Plan, logFile)
	if !strings.HasSuffix(lg, "word\n") {
		t.Errorf(".log does not end on a whole block: %q", lg[len(lg)-80:])
	}
	if !strings.Contains(lg, "log truncated") {
		t.Error("the truncation marker was dropped from the .log")
	}
}

func TestPrepareExtraLogWritesBothFiles(t *testing.T) {
	e := newEnv(t)
	j := e.claim(StageWorker, "engineer")
	j.PR, j.Worker = 9, &WorkerResult{PR: 9, Tests: TestsPassed}
	e.write(".ard/7/worker-engineer.md", roleFile("engineer", "done"))
	extra := strings.Replace(j.LogPath, "030405Z", "030300Z", 1)
	if err := os.WriteFile(extra, []byte(claudeStream), 0o600); err != nil {
		t.Fatal(err)
	}
	j.ExtraLogs = []string{extra}
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	if got := staged(t, rec.Plan, ".ard/7/logs/worker-engineer-20260102T030300Z.jsonl"); got != claudeStream {
		t.Errorf("extra .jsonl = %q", got)
	}
	if !strings.Contains(staged(t, rec.Plan, ".ard/7/logs/worker-engineer-20260102T030300Z.log"), "Bash(go test") {
		t.Error("extra .log not rendered")
	}
}
