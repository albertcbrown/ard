package ui

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/agent/claude"
)

// fixtureEntries parses the recorded stream-json fixture with the Claude adapter.
func fixtureEntries(t *testing.T) []logEntry {
	t.Helper()
	f, err := os.Open("../agent/claude/testdata/synthetic_transcript.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var es []logEntry
	a := claude.New(claude.Options{})
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		e := AgentEntry{Raw: sc.Text()}
		for _, dl := range a.Display(sc.Bytes()) {
			e.Lines = append(e.Lines, AgentLine{Kind: string(dl.Kind), Text: dl.Text, Tool: dl.Tool, Arg: dl.Arg,
				Body: dl.Body, Input: dl.Input, Detail: dl.Detail, Tokens: dl.Tokens, Time: dl.Time,
				Status: dl.Status, Turns: dl.Turns, DurationMS: dl.DurationMS, InputTokens: dl.InputTokens,
				OutputTokens: dl.OutputTokens, CacheTokens: dl.CacheTokens, CostUSD: dl.CostUSD, Result: dl.Result})
		}
		es = append(es, logEntry{e, time0, uint64(len(es) + 1)})
	}
	return es
}

func plainLines(ls []string) string { return ansi.Strip(strings.Join(ls, "\n")) + "\n" }

func TestTranscriptGoldens(t *testing.T) {
	es := fixtureEntries(t)
	for _, w := range []int{80, 120} {
		lines, seqs := transcriptLines(nil, es, false, w, false)
		if len(lines) != len(seqs) {
			t.Fatal("seqs mismatch")
		}
		for _, l := range lines {
			if ansi.StringWidth(l) > w {
				t.Errorf("width %d: line too wide: %q", w, ansi.Strip(l))
			}
		}
		got := plainLines(lines)
		p := filepath.Join("testdata", "transcript-"+map[int]string{80: "80", 120: "120"}[w]+".golden")
		if *update {
			if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("differs from %s:\n%s", p, got)
		}
	}
}

func TestTranscriptContent(t *testing.T) {
	out := plainLines(first(transcriptLines(nil, fixtureEntries(t), false, 100, false)))
	for _, want := range []string{
		"● I'll **write** the helper",
		"● Bash(cat > /tmp/x.go <<'EOF'",
		"… +3 lines)", // 8-line heredoc cut at 5
		"⎿  out 1",
		"… +6 lines", // 10-line result cut at 4
		"exit status 1",
		"⎿  +2 −1",
		"⎿  Wrote 3 lines",
		"✻ Thinking… (120 tokens)",
		"✻ Done in 4m 12s · 38 turns · $1.23",
		"── controller output ──",
		"go: downloading example.com/mod v1.2.3",
		"? {bad",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, bad := range []string{"unparsed line", "secret reasoning", "init", "has been updated"} {
		if strings.Contains(out, bad) {
			t.Errorf("must not show %q", bad)
		}
	}
	if n := strings.Count(out, "controller output"); n != 1 {
		t.Errorf("header count = %d", n)
	}
	if strings.Index(out, "controller output") < strings.Index(out, "Done in") {
		t.Error("header must follow the footer")
	}
}

func first(a []string, _ []uint64) []string { return a }

func TestTranscriptEdges(t *testing.T) {
	mk := func(ls ...AgentLine) []logEntry {
		var es []logEntry
		for i, l := range ls {
			es = append(es, logEntry{AgentEntry{Raw: "r", Lines: []AgentLine{l}}, time0, uint64(i + 1)})
		}
		return es
	}
	// Plain lines with no final result: no header.
	out := plainLines(first(transcriptLines(nil, mk(AgentLine{Kind: "plain", Text: "go vet"}), false, 80, false)))
	if strings.Contains(out, "controller output") || !strings.Contains(out, "go vet") {
		t.Errorf("plain only:\n%s", out)
	}
	// Empty result, CRLF, wide runes and a very long token.
	long := strings.Repeat("x", 300)
	lines, seqs := transcriptLines(nil, mk(
		AgentLine{Kind: "tool", Tool: "Bash", Input: "a\r\nb"},
		AgentLine{Kind: "result", Body: ""},
		AgentLine{Kind: "text", Text: "日本語です。" + strings.Repeat("日本語", 30) + long},
	), true, 60, true)
	out = plainLines(lines)
	if !strings.Contains(out, "(empty)") || !strings.Contains(out, "|_") || !strings.Contains(out, "* Bash(a") {
		t.Errorf("edges:\n%s", out)
	}
	for _, l := range lines {
		if ansi.StringWidth(l) > 60 {
			t.Errorf("too wide: %q", l)
		}
	}
	if seqs[0] != 0 || seqs[len(seqs)-1] != 3 {
		t.Errorf("seqs = %v", seqs)
	}
	// Collapsed thinking.
	out = plainLines(first(transcriptLines(nil, mk(AgentLine{Kind: "thinking"}, AgentLine{Kind: "thinking"}), false, 80, false)))
	if strings.Count(out, "Thinking") != 1 {
		t.Errorf("thinking:\n%s", out)
	}
}

func TestTranscriptModeCycle(t *testing.T) {
	m, _, _ := liveJob(t, 120, 30)
	m.jobLogMode = modeTranscript
	if !strings.Contains(jobLogMarker(m), "live · transcript") {
		t.Fatalf("marker = %q", jobLogMarker(m))
	}
	m, _ = press(m, "v")
	if m.jobLogMode != modeParsed || !strings.Contains(jobLogMarker(m), "parsed") {
		t.Fatalf("mode = %v", m.jobLogMode)
	}
	m, _ = press(m, "v")
	m, _ = press(m, "v")
	if m.jobLogMode != modeTranscript {
		t.Fatalf("cycle did not return: %v", m.jobLogMode)
	}
}

func TestParsedShowsPlainText(t *testing.T) {
	es := []logEntry{{AgentEntry{Raw: "x", Lines: []AgentLine{{Kind: "plain", Text: "go vet ./..."}, {Kind: "malformed", Text: "{bad"}}}, time0, 1}}
	out := plainLines(first(renderLogMode(nil, 0, es, modeParsed, false, 100, logPrefs{}, 0, false, logFilter{})))
	if !strings.Contains(out, "output") || !strings.Contains(out, "go vet ./...") || !strings.Contains(out, "{bad") || strings.Contains(out, "unparsed") {
		t.Fatalf("parsed:\n%s", out)
	}
}
