package kimi

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/agent"
)

func parseFile(t *testing.T, name string, exit int) (agent.Result, error) {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	return New(Options{}).Parse(f, exit)
}

func TestParseSuccess(t *testing.T) {
	r, err := parseFile(t, "synthetic_success.jsonl", 0)
	if err != nil || !r.OK || r.Summary != "Wrote the report." || r.CLIVersion != "2.9.1" || r.SessionID != "sess-synthetic-1" {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
	if r.Turns != nil || r.CostUSD != nil || r.Usage != nil || r.LimitHit != nil {
		t.Fatalf("kimi reports none of turns, cost, usage: %+v", r)
	}
}

// TestParseRealCapture parses a scrubbed real run of the CLI (see
// testdata/CAPTURE.md): a Write tool call, its result and the final text.
func TestParseRealCapture(t *testing.T) {
	r, err := parseFile(t, "real_2.10.0_toolcall.jsonl", 0)
	if err != nil || !r.OK || r.Summary != "done" || r.CLIVersion != "2.10.0" ||
		r.SessionID != "session_scrubbed-0001" || r.SkippedLines != 0 {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
	if r.Turns != nil || r.CostUSD != nil || r.Usage != nil || r.LimitHit != nil {
		t.Fatalf("kimi reports none of turns, cost, usage: %+v", r)
	}
}

// TestRealCapturesScrubbed fails if a committed real capture still holds
// something the scrub should have replaced.
func TestRealCapturesScrubbed(t *testing.T) {
	bad := regexp.MustCompile(`/Users/|/home/|/var/folders/|@[a-z0-9-]+\.|sk-|(?i)bearer|(?i)token|` +
		`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-|[0-9a-fA-F]{16,}|[A-Za-z0-9+/_-]{24,}`)
	files, err := filepath.Glob("testdata/real_*.jsonl")
	if err != nil || len(files) == 0 {
		t.Fatalf("no real captures: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := bad.Find(b); m != nil {
			t.Errorf("%s: unscrubbed text %q", f, m)
		}
	}
}

func TestParseNonZeroExit(t *testing.T) {
	r, err := parseFile(t, "synthetic_error.jsonl", 1)
	if err != nil || r.OK || r.ExitCode != 1 {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
	// Agent text that looks like a limit message must not set LimitHit.
	if r.LimitHit != nil {
		t.Fatalf("LimitHit set from agent text: %+v", r.LimitHit)
	}
}

func TestParseNoResult(t *testing.T) {
	r, err := parseFile(t, "synthetic_no_result.jsonl", 0)
	if !errors.Is(err, agent.ErrNoResult) || r.OK || r.CLIVersion != "2.9.1" {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
}

func TestParseMalformedAndOverlong(t *testing.T) {
	r, err := parseFile(t, "synthetic_malformed.jsonl", 0)
	if err != nil || !r.OK || r.Summary != "Done." || r.SkippedLines != 3 {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
	long := strings.Repeat("x", maxLine+10)
	in := `{"role":"assistant","content":"ok"}` + "\n" + long + "\n"
	r, err = New(Options{}).Parse(strings.NewReader(in), 0)
	if err != nil || r.Summary != "ok" || r.SkippedLines != 1 {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
}

func TestParseSummaryTruncated(t *testing.T) {
	in := `{"role":"assistant","content":"` + strings.Repeat("é", 3000) + `"}` + "\n"
	r, _ := New(Options{}).Parse(strings.NewReader(in), 0)
	if n := len([]rune(r.Summary)); n != maxSummary {
		t.Fatalf("summary runes = %d", n)
	}
}
