package claude

import (
	"bufio"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
)

func displayFile(t *testing.T, name string) [][]agent.DisplayLine {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var out [][]agent.DisplayLine
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		out = append(out, (&Adapter{}).Display(sc.Bytes()))
	}
	return out
}

func TestDisplaySynthetic(t *testing.T) {
	got := displayFile(t, "synthetic_display.jsonl")
	want := [][]agent.DisplayLine{
		{{Kind: agent.KindThinking, Text: "The test failure is in fit()."}},
		{{Kind: agent.KindText, Text: "I'll change the layout."}},
		{{Kind: agent.KindTool, Tool: "Read", Arg: "internal/ui/dashboard.go", Input: "internal/ui/dashboard.go"}},
		{{Kind: agent.KindResult, Text: "a (3 lines)", Body: "a\nb\nc"}},
		{{Kind: agent.KindError, Text: "boom", Body: "boom"}},
		{{Kind: agent.KindError, Text: "hit the turn cap", Body: "hit the turn cap"}},
		{{Kind: agent.KindError, Text: "api retry: rate_limit"}},
		nil,
		{{Kind: agent.KindMalformed, Text: "{not json"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestDisplayRealSuccess(t *testing.T) {
	var kinds []agent.LineKind
	for _, ls := range displayFile(t, "real_success.jsonl") {
		for _, l := range ls {
			kinds = append(kinds, l.Kind)
		}
	}
	// The empty thinking block shows nothing; the Write call and its result do.
	if len(kinds) < 2 || kinds[0] != agent.KindTool || kinds[1] != agent.KindResult {
		t.Fatalf("kinds = %v", kinds)
	}
}

func TestDisplayTranscriptFixture(t *testing.T) {
	var all []agent.DisplayLine
	for _, ls := range displayFile(t, "synthetic_transcript.jsonl") {
		all = append(all, ls...)
	}
	var kinds []agent.LineKind
	for _, l := range all {
		kinds = append(kinds, l.Kind)
		if l.Text == "unparsed line" {
			t.Fatal("unparsed line")
		}
	}
	want := []agent.LineKind{agent.KindThinking, agent.KindText, agent.KindTool, agent.KindResult, agent.KindTool, agent.KindError,
		agent.KindTool, agent.KindResult, agent.KindTool, agent.KindResult, agent.KindDone,
		agent.KindPlain, agent.KindPlain, agent.KindMalformed}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("kinds = %v", kinds)
	}
	if all[0].Tokens != 120 {
		t.Fatalf("tokens = %d", all[0].Tokens)
	}
	if n := strings.Count(all[2].Input, "\n"); n != 7 {
		t.Fatalf("heredoc lines = %d", n+1)
	}
	if all[6].Detail != "+2 −1" || all[8].Detail != "Wrote 3 lines" {
		t.Fatalf("details = %q %q", all[6].Detail, all[8].Detail)
	}
	if all[10].Text != "Done in 4m 12s · 38 turns · $1.23" {
		t.Fatalf("footer = %q", all[10].Text)
	}
}

func TestDisplayTime(t *testing.T) {
	a := New(Options{})
	want := time.Date(2026, 1, 1, 23, 30, 0, 0, time.UTC)
	for name, line := range map[string]string{
		"timestamp":  `{"type":"assistant","timestamp":"2026-01-01T23:30:00Z","message":{"content":"hi"}}`,
		"written_at": `{"type":"assistant","written_at":"2026-01-01T23:30:00Z","message":{"content":"hi"}}`,
	} {
		got := a.Display([]byte(line))
		if len(got) != 1 || !got[0].Time.Equal(want) {
			t.Errorf("%s: %+v", name, got)
		}
	}
	for _, line := range []string{
		`{"type":"assistant","message":{"content":"hi"}}`,
		`{"type":"assistant","timestamp":"nonsense","message":{"content":"hi"}}`,
	} {
		if got := a.Display([]byte(line)); len(got) != 1 || !got[0].Time.IsZero() {
			t.Errorf("%s: %+v", line, got)
		}
	}
}

func TestDisplayDoneFields(t *testing.T) {
	got := New(Options{}).Display([]byte(`{"type":"result","subtype":"success","duration_ms":61000,"num_turns":4,"total_cost_usd":0.42,"result":"ok","usage":{"input_tokens":10,"output_tokens":20,"cache_read_input_tokens":30,"cache_creation_input_tokens":5}}`))
	if len(got) != 1 {
		t.Fatalf("%+v", got)
	}
	d := got[0]
	if d.Status != "success" || d.Turns != 4 || d.DurationMS != 61000 || d.InputTokens != 10 || d.OutputTokens != 20 || d.CacheTokens != 35 || d.CostUSD != 0.42 || d.Result != "ok" {
		t.Errorf("%+v", d)
	}
}
