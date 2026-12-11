package claude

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

func TestDisplaySynthetic(t *testing.T) {
	got := displayFile(t, "synthetic_display.jsonl")
	want := [][]agent.DisplayLine{
		{{Kind: agent.KindThinking, Text: "The test failure is in fit()."}},
		{{Kind: agent.KindText, Text: "I'll change the layout."}},
		{{Kind: agent.KindTool, Tool: "Read", Arg: "internal/ui/dashboard.go"}},
		{{Kind: agent.KindResult, Text: "a (3 lines)"}},
		{{Kind: agent.KindError, Text: "boom"}},
		{{Kind: agent.KindError, Text: "hit the turn cap"}},
		{{Kind: agent.KindError, Text: "api retry: rate_limit"}},
		nil,
		{{Kind: agent.KindMeta, Text: "unparsed line"}},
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
