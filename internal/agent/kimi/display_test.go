package kimi

import (
	"bufio"
	"os"
	"reflect"
	"testing"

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

func TestDisplayToolCall(t *testing.T) {
	got := displayFile(t, "real_2.10.0_toolcall.jsonl")
	want := [][]agent.DisplayLine{
		nil, // system.version
		{{Kind: agent.KindTool, Tool: "Write", Arg: "hello.txt", Input: "hello.txt"}},
		{{Kind: agent.KindResult, Text: "Wrote 3 bytes to hello.txt", Body: "Wrote 3 bytes to hello.txt"}},
		{{Kind: agent.KindText, Text: "done"}},
		nil, // session.resume_hint
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestDisplayErrorAndMalformed(t *testing.T) {
	var kinds []agent.LineKind
	for _, ls := range displayFile(t, "synthetic_error.jsonl") {
		for _, l := range ls {
			kinds = append(kinds, l.Kind)
		}
	}
	if !reflect.DeepEqual(kinds, []agent.LineKind{agent.KindError, agent.KindText}) {
		t.Fatalf("kinds = %v", kinds)
	}
	for _, ls := range displayFile(t, "synthetic_malformed.jsonl") {
		for _, l := range ls {
			if l.Kind != agent.KindPlain && l.Kind != agent.KindMalformed && l.Kind != agent.KindMeta && l.Kind != agent.KindText && l.Kind != agent.KindError {
				t.Fatalf("unexpected %+v", l)
			}
		}
	}
	if got := (&Adapter{}).Display([]byte("{nope")); len(got) != 1 || got[0].Kind != agent.KindMalformed {
		t.Fatalf("malformed = %+v", got)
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
	}
	want := []agent.LineKind{agent.KindText, agent.KindTool, agent.KindResult, agent.KindText, agent.KindPlain, agent.KindMalformed}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("kinds = %v", kinds)
	}
	if all[1].Input != "cat a.txt\nls" || all[2].Body != "hello\nworld" || all[4].Text != "go vet ./..." {
		t.Fatalf("got %+v", all)
	}
}

func TestDisplayTimeZero(t *testing.T) {
	for _, l := range New(Options{}).Display([]byte(`{"role":"assistant","content":"hi"}`)) {
		if !l.Time.IsZero() {
			t.Errorf("time %v", l.Time)
		}
	}
}
