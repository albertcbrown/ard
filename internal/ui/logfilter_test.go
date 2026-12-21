package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// fkey sends one named key or, for any other string, its runes as text.
func fkey(m Model, keys ...string) Model {
	for _, s := range keys {
		var k tea.KeyPressMsg
		switch s {
		case "esc":
			k = tea.KeyPressMsg{Code: tea.KeyEscape}
		case "enter":
			k = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "tab":
			k = tea.KeyPressMsg{Code: tea.KeyTab}
		case "ctrl+f":
			k = tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl}
		default:
			k = tea.KeyPressMsg{Code: rune(s[0]), Text: s}
		}
		m, _ = m.handleKey(k)
	}
	return m
}

// typed sends s as text, one key per rune.
func typed(m Model, s string) Model {
	for _, r := range s {
		m = fkey(m, string(r))
	}
	return m
}

func TestCompileFilter(t *testing.T) {
	re, msg := compileFilter("err.*x")
	if msg != "" || !re.MatchString("ERR foo X") {
		t.Fatalf("valid pattern: %v %q", re, msg)
	}
	if re, msg := compileFilter("("); re != nil || msg == "" || strings.ContainsAny(msg, "\x1b\n") {
		t.Fatalf("invalid pattern: %v %q", re, msg)
	}
	if re, msg := compileFilter(""); re != nil || msg != "" {
		t.Fatal("empty pattern must clear")
	}
	re, _ = compileFilter(strings.Repeat("a", 300))
	if re == nil || len(re.String()) != len("(?i)")+200 {
		t.Fatalf("pattern not capped to 200 runes: %v", re)
	}
	re, _ = compileFilter("a\x1b[31mb")
	if re == nil || strings.Contains(re.String(), "\x1b") {
		t.Fatal("escape sequence not cleaned")
	}
}

func TestHighlightLine(t *testing.T) {
	re, _ := compileFilter("x*")
	if got := highlightLine("abc", re); got != "abc" {
		t.Fatalf("empty match highlighted: %q", got)
	}
	re, _ = compileFilter("b")
	got := highlightLine("abc", re)
	if ansi.Strip(got) != "abc" || !strings.Contains(got, hlOpen) {
		t.Fatalf("highlight: %q", got)
	}
	// A match inside a grapheme cluster takes the whole cluster.
	for _, s := range []string{"e\u0301x", "👨\u200d👩\u200d👧x", "語x"} {
		first := []rune(s)[0]
		re, _ := compileFilter(regexpQuote(string(first)))
		got := highlightLine(s, re)
		if ansi.Strip(got) != s {
			t.Fatalf("text changed: %q", got)
		}
		if i := strings.Index(got, "x"); i < 0 || !strings.Contains(got[:i], hlOpen) {
			t.Fatalf("cluster %q not whole: %q", s, got)
		}
	}
	// Wrap and cut keep the styling.
	re, _ = compileFilter("日本")
	styled := highlightLine("a日本語b", re)
	cut := ansi.Cut(styled, 1, 5)
	if !strings.Contains(cut, hlOpen) || ansi.Strip(cut) != "日本" {
		t.Fatalf("cut lost the highlight: %q", cut)
	}
}

func regexpQuote(s string) string { return strings.NewReplacer(".", `\.`).Replace(s) }

func filterLogModel(t *testing.T, w, h int) Model {
	es := []AgentEntry{
		ent(AgentLine{Kind: "text", Text: "alpha one"}),
		ent(AgentLine{Kind: "tool", Tool: "Read", Arg: "beta.go"}),
		ent(AgentLine{Kind: "text", Text: "gamma Alpha two"}),
		ent(AgentLine{Kind: "text", Text: "delta"}),
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	return load(t, logModel(w, h, "running", src))
}

func TestFilterInputCapturesKeys(t *testing.T) {
	m := filterLogModel(t, 120, 40)
	m = fkey(m, "/")
	if !m.logFilter.typing {
		t.Fatal("/ did not open the input")
	}
	m = typed(m, "q1sv")
	if !m.logFilter.typing || m.logFilter.input != "q1sv" || m.confirmQuit || m.view != 3 || m.logMode != modeParsed {
		t.Fatalf("keys leaked: %+v", m.logFilter)
	}
	m = fkey(m, "esc")
	if m.logFilter.typing || m.logFilter.active() {
		t.Fatal("esc did not cancel")
	}
	m = typed(fkey(m, "/"), "alpha")
	m = fkey(m, "enter")
	if m.logFilter.typing || !m.logFilter.hides() {
		t.Fatal("enter did not keep the filter")
	}
}

func TestFilterHidesLinesAndRaw(t *testing.T) {
	m := filterLogModel(t, 120, 40)
	m = fkey(typed(fkey(m, "/"), "alpha"), "enter")
	out := plain(m)
	if !strings.Contains(out, "alpha one") || !strings.Contains(out, "gamma Alpha two") || strings.Contains(out, "delta") || strings.Contains(out, "beta.go") {
		t.Fatalf("filter:\n%s", out)
	}
	if !strings.Contains(out, "/alpha") {
		t.Fatalf("active filter not shown:\n%s", out)
	}
	if !strings.Contains(Render(m), hlOpen) {
		t.Fatal("matches not highlighted")
	}
	m = fkey(m, "v") // transcript -> raw
	m = fkey(m, "v")
	if m.logMode != modeRaw {
		t.Skipf("unexpected mode cycle: %v", m.logMode)
	}
	out = plain(m)
	if strings.Contains(out, "delta") || !strings.Contains(out, "alpha one") {
		t.Fatalf("raw filter:\n%s", out)
	}
}

func TestInvalidFilterKeepsOld(t *testing.T) {
	m := filterLogModel(t, 120, 40)
	m = fkey(typed(fkey(m, "/"), "alpha"), "enter")
	m = fkey(typed(fkey(m, "/"), "["), "enter")
	if m.logFilter.pat != "alpha" || m.logFilter.err == "" {
		t.Fatalf("old filter lost or no error: %+v", m.logFilter)
	}
	if out := plain(m); !strings.Contains(out, "bad pattern") || strings.Contains(out, "delta") {
		t.Fatalf("error view:\n%s", out)
	}
}

func TestSearchKeepsLinesAndJumps(t *testing.T) {
	m := filterLogModel(t, 120, 40)
	m = fkey(typed(fkey(m, "ctrl+f"), "alpha"), "enter")
	out := plain(m)
	for _, w := range []string{"alpha one", "beta.go", "gamma Alpha two", "delta", "search: alpha"} {
		if !strings.Contains(out, w) {
			t.Fatalf("search dropped %q:\n%s", w, out)
		}
	}
	_, seqs := m.logAllLines(m.width)
	lines, _ := m.logAllLines(m.width)
	ms := matchLines(lines, m.logFilter.re, true)
	if len(ms) != 2 {
		t.Fatalf("matches = %v", ms)
	}
	// Few lines fit on the screen, so shrink the pane to scroll.
	m.height = 14
	_, rows := m.logWidthRows()
	if bottomOf(len(seqs), rows) == 0 {
		t.Skip("log fits on screen")
	}
	m = fkey(m, "g")
	first := m.logVP.top(seqs, rows)
	m = fkey(m, "n")
	second := m.logVP.top(seqs, rows)
	if second == first {
		t.Fatal("n did not move")
	}
	m = fkey(m, "N")
	if m.logVP.top(seqs, rows) == second {
		t.Fatal("N did not move back")
	}
}

func TestJumpMatchWraps(t *testing.T) {
	re, _ := compileFilter("m")
	lines := []string{"a", "m1", "b", "m2", "c"}
	seqs := seqRange(5)
	var v logViewport
	v.setTop(seqs, 0)
	v.jumpMatch(lines, seqs, 2, 1, re, false)
	if v.top(seqs, 2) != 1 {
		t.Fatalf("n: %d", v.top(seqs, 2))
	}
	v.jumpMatch(lines, seqs, 2, 1, re, false)
	v.jumpMatch(lines, seqs, 2, 1, re, false)
	if v.top(seqs, 2) != 1 {
		t.Fatalf("n wrap: %d", v.top(seqs, 2))
	}
	v.jumpMatch(lines, seqs, 2, -1, re, false)
	if v.top(seqs, 2) != 3 {
		t.Fatalf("N wrap: %d", v.top(seqs, 2))
	}
	re2, _ := compileFilter("zzz")
	before := v
	v.jumpMatch(lines, seqs, 2, 1, re2, false)
	if v != before {
		t.Fatal("no match must not move")
	}
}

func TestEscOrderWithFilter(t *testing.T) {
	m := filterLogModel(t, 120, 40)
	m = fkey(m, "f")
	m = fkey(typed(fkey(m, "/"), "alpha"), "enter")
	m = fkey(fkey(m, "/"), "x") // typing: esc only cancels the input
	m = fkey(m, "esc")
	if m.logFilter.typing || !m.logFilter.active() || !m.logPrefs.full {
		t.Fatal("esc while typing must only cancel the input")
	}
	m = fkey(m, "esc")
	if m.logFilter.active() || !m.logPrefs.full {
		t.Fatal("second esc must clear the filter and keep full screen")
	}
	m = fkey(m, "esc")
	if m.logPrefs.full {
		t.Fatal("third esc must leave full screen")
	}
}

func TestFilterOnJobAndScannerPages(t *testing.T) {
	m, _, _ := liveJob(t, 120, 40)
	m = fkey(typed(fkey(m, "/"), "q1"), "enter")
	if !m.jobPage || !m.jobView || m.confirmQuit || m.logFilter.pat != "q1" {
		t.Fatalf("job page: %+v", m.logFilter)
	}
	m = fkey(m, "esc")
	if m.logFilter.active() || !m.jobView {
		t.Fatal("esc must clear the filter first")
	}
	s := openedScanner(t, baseScanners())
	s, _ = press(s, "j")
	s, cmd := press(s, "enter")
	s = scRun(s, cmd)
	s = fkey(typed(fkey(s, "/"), "line"), "enter")
	out := plain(s)
	if !s.scLog || !strings.Contains(out, "line two") || !strings.Contains(out, "/line") {
		t.Fatalf("scanner log filter:\n%s", out)
	}
	s = fkey(s, "esc")
	s = fkey(typed(fkey(s, "/"), "two"), "enter")
	if out := plain(s); strings.Contains(out, "line one") || !strings.Contains(out, "line two") {
		t.Fatalf("scanner filter did not hide:\n%s", out)
	}
	s = fkey(s, "esc", "esc")
	if s.scLog || !s.scPage {
		t.Fatal("esc order on the scanner page")
	}
}

func TestLogCacheFilterKey(t *testing.T) {
	m := filterLogModel(t, 120, 40)
	m.logAllLines(m.width)
	b := m.logCache.builds
	m = fkey(m, "g")
	m.logAllLines(m.width)
	if m.logCache.builds != b {
		t.Fatal("scroll rebuilt the cache")
	}
	m = fkey(typed(fkey(m, "/"), "alpha"), "enter")
	m.logAllLines(m.width)
	if m.logCache.builds != b+1 {
		t.Fatalf("pattern change: builds %d -> %d", b, m.logCache.builds)
	}
	m = fkey(fkey(fkey(m, "/"), "tab"), "enter") // same pattern, search mode
	m.logAllLines(m.width)
	if m.logCache.builds != b+2 {
		t.Fatalf("mode change: builds %d", m.logCache.builds)
	}
}

func TestFilterGoldens(t *testing.T) {
	cases := map[string]Model{}
	m := filterLogModel(t, 120, 40)
	cases["view3-log-filter-120x40"] = fkey(typed(fkey(m, "/"), "alpha"), "enter")
	cases["view3-log-search-120x40"] = fkey(typed(fkey(m, "ctrl+f"), "alpha"), "enter")
	for name, m := range cases {
		t.Run(name, func(t *testing.T) {
			out := Render(m)
			checkFrame(t, out, m.width, m.height)
			got := ansi.Strip(out) + "\n"
			p := filepath.Join("testdata", name+".golden")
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
				t.Errorf("frame differs from %s:\n%s", p, got)
			}
		})
	}
	_ = fmt.Sprint
}

func TestKeepStyledMatching(t *testing.T) {
	styled := "\x1b[31merror\x1b[0m here"
	tests := []struct {
		name  string
		lines []string
		seqs  []uint64
		re    string
		want  []string
		wseqs []uint64
	}{
		{"styled line matched on visible text", []string{styled, "ok"}, []uint64{10, 11}, "error", []string{styled}, []uint64{10}},
		{"escape codes are not matched", []string{styled, "ok"}, []uint64{10, 11}, `31m|\x1b`, []string{}, []uint64{}},
		{"no match", []string{"a", "b"}, []uint64{1, 2}, "zzz", []string{}, []uint64{}},
		{"all match", []string{"ab", "cb"}, []uint64{1, 2}, "b", []string{"ab", "cb"}, []uint64{1, 2}},
		{"empty input", nil, nil, "x", []string{}, []uint64{}},
		{"seqs stay aligned", []string{"x1", "y", "x2"}, []uint64{5, 6, 7}, "x", []string{"x1", "x2"}, []uint64{5, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, seqs := keepStyledMatching(tt.lines, tt.seqs, regexp.MustCompile(tt.re))
			if got == nil || seqs == nil {
				t.Fatalf("got nil slices: %v %v", got, seqs)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.want) || fmt.Sprint(seqs) != fmt.Sprint(tt.wseqs) {
				t.Errorf("got %q %v, want %q %v", got, seqs, tt.want, tt.wseqs)
			}
		})
	}
}
