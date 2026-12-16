package transcript

import (
	"bufio"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agent/claude"
	"github.com/albertcbrown/ard/internal/agent/kimi"
)

var update = flag.Bool("update", false, "rewrite golden files")

func load(t *testing.T, d agent.Displayer, name string) []Entry {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var es []Entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		es = append(es, Entry{Seq: uint64(len(es) + 1), Raw: sc.Text(), Lines: d.Display(sc.Bytes())})
	}
	return es
}

func TestRenderGolden(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	for _, tc := range []struct {
		name string
		d    agent.Displayer
	}{{"claude", claude.New(claude.Options{})}, {"kimi", kimi.New(kimi.Options{})}} {
		t.Run(tc.name, func(t *testing.T) {
			got := Render(Build(load(t, tc.d, tc.name), Options{Loc: ny}))
			p := filepath.Join("testdata", tc.name+".golden")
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
		})
	}
}

func claudeOut(t *testing.T, o Options) string {
	return Render(Build(load(t, claude.New(claude.Options{}), "claude"), o))
}

func TestTimestampZone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	if got := claudeOut(t, Options{Loc: ny}); !strings.Contains(got, "[18:30:00] ✻ thinking (42 tokens)") {
		t.Errorf("zone: %s", got)
	}
	if got := claudeOut(t, Options{}); !strings.Contains(got, "[23:30:00] ✻ thinking") {
		t.Errorf("utc: %s", got)
	}
}

func TestKimiInheritsTime(t *testing.T) {
	ts := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	es := []Entry{
		{Seq: 1, Lines: []agent.DisplayLine{{Kind: agent.KindText, Text: "before"}}},
		{Seq: 2, Lines: []agent.DisplayLine{{Kind: agent.KindText, Text: "known", Time: ts}}},
		{Seq: 3, Lines: []agent.DisplayLine{{Kind: agent.KindText, Text: "after"}}},
	}
	bs := Build(es, Options{})
	if bs[0].Stamp != "" || bs[1].Stamp != "[10:00:00]" || bs[2].Stamp != "[10:00:00]" {
		t.Errorf("stamps: %q %q %q", bs[0].Stamp, bs[1].Stamp, bs[2].Stamp)
	}
}

func TestNewBuilderMatchesBuild(t *testing.T) {
	ts := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	es := []Entry{
		{Seq: 1, Lines: []agent.DisplayLine{{Kind: agent.KindText, Text: "before"}}},
		{Seq: 2, Lines: []agent.DisplayLine{{Kind: agent.KindText, Text: "known", Time: ts}}},
		{Seq: 3, Lines: []agent.DisplayLine{{Kind: agent.KindText, Text: "after"}}},
	}
	b := NewBuilder(Options{})
	var got []Block
	for _, e := range es {
		got = append(got, b.Add(e)...)
	}
	if want := Build(es, Options{}); !reflect.DeepEqual(got, want) {
		t.Errorf("incremental %+v, want %+v", got, want)
	}
	if len(got) != 3 || got[0].Gap || !got[1].Gap || !got[2].Gap {
		t.Errorf("gaps: %+v", got)
	}
	if bs := NewBuilder(Options{}).Add(es[0]); len(bs) != 1 || bs[0].Gap {
		t.Errorf("fresh builder shares state: %+v", bs)
	}
	if bs := NewBuilder(Options{}).Add(Entry{Seq: 9}); len(bs) != 0 {
		t.Errorf("empty entry: %+v", bs)
	}
}

func TestResultLinesOption(t *testing.T) {
	long := agent.DisplayLine{Kind: agent.KindResult, Body: strings.TrimSpace(strings.Repeat("x\n", 25))}
	es := []Entry{{Seq: 1, Lines: []agent.DisplayLine{long}}}
	if got := Render(Build(es, Options{})); !strings.Contains(got, "… +5 lines") {
		t.Errorf("default: %s", got)
	}
	got := Render(Build(es, Options{ResultLines: 3}))
	if strings.Count(got, "x\n") != 3 || !strings.Contains(got, "… +22 lines") {
		t.Errorf("limit 3: %s", got)
	}
}

func TestNoFilter(t *testing.T) {
	tok := "ghp_" + strings.Repeat("a1", 18)
	es := []Entry{{Seq: 1, Lines: []agent.DisplayLine{{Kind: agent.KindText, Text: "key " + tok}}}}
	if got := Render(Build(es, Options{})); !strings.Contains(got, tok) {
		t.Errorf("filtered: %s", got)
	}
}

func TestEdges(t *testing.T) {
	if got := Render(Build(nil, Options{})); got != "" {
		t.Errorf("empty: %q", got)
	}
	es := []Entry{{Seq: 1, Lines: []agent.DisplayLine{{Kind: agent.KindPlain, Text: "a"}, {Kind: agent.KindPlain, Text: "b"}}}}
	if got := Render(Build(es, Options{})); got != "a\nb\n" {
		t.Errorf("plain: %q", got)
	}
	es = []Entry{{Seq: 1, Lines: []agent.DisplayLine{{Kind: agent.KindDone, Text: "Done"}}}}
	if got := Render(Build(es, Options{})); got != "           ✻ Done\n" && !strings.Contains(got, "✻ Done") {
		t.Errorf("done: %q", got)
	}
}
