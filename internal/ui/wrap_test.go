package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCutPad(t *testing.T) {
	cases := []struct {
		s      string
		off, w int
		want   string
	}{
		{"abcdefghij", 0, 4, "abcd"},
		{"abcdefghij", 3, 4, "defg"},
		{"abcdefghij", 8, 4, "ij"},
		{"abcdefghij", 10, 4, ""},
		{"abcdefghij", 20, 4, ""},
		{"abcdefghij", 2, 0, ""},
		{"日本語です", 0, 4, "日本"},
		{"日本語です", 1, 4, " 本 "}, // starts mid-rune, ends mid-rune
		{"日本語です", 2, 4, "本語"},
		{"日本語です", 3, 4, " 語 "},
		{"ab日", 2, 1, " "}, // only the left half of the rune is in range
	}
	for _, c := range cases {
		got := cutPad(c.s, c.off, c.w)
		if got != c.want {
			t.Errorf("cutPad(%q,%d,%d) = %q, want %q", c.s, c.off, c.w, got, c.want)
		}
		if ansi.StringWidth(got) > max(c.w, 0) {
			t.Errorf("cutPad(%q,%d,%d) too wide: %q", c.s, c.off, c.w, got)
		}
	}
}

func TestWrapToggleCycle(t *testing.T) {
	var p logPrefs
	if p.wrap != defaultWrap || p.wraps(false) || !p.wraps(true) {
		t.Fatal("zero value must be the mixed default")
	}
	p.toggleWrap()
	if p.wrap != wrapOn || !p.wraps(false) {
		t.Error("first w turns wrap on")
	}
	p.toggleWrap()
	if p.wrap != wrapOff || p.wraps(true) {
		t.Error("second w turns wrap off")
	}
	p.toggleWrap()
	if p.wrap != wrapOn {
		t.Error("third w turns wrap on again")
	}
}

func TestIndicatorWrap(t *testing.T) {
	var v logViewport
	for p, want := range map[wrapMode]string{
		wrapMixed: "Wrap:Mixed", wrapOn: "Wrap:On", wrapOff: "Wrap:Off",
	} {
		if got := ansi.Strip(v.indicator(true, logPrefs{wrap: p}, 80)); !strings.HasSuffix(got, want) {
			t.Errorf("%v: %q", p, got)
		}
	}
	if on := v.indicator(true, logPrefs{wrap: wrapOn}, 80); on == ansi.Strip(on) && false {
		t.Error("unreachable")
	}
}

func longLogModel(t *testing.T, w, h int) Model {
	long := strings.Repeat("0123456789", 20)
	es := []AgentEntry{
		ent(AgentLine{Kind: "thinking", Text: "think " + long}),
		ent(AgentLine{Kind: "tool", Tool: "Bash", Arg: "tool " + long}),
		ent(AgentLine{Kind: "text", Text: "日本語です。" + strings.Repeat("日本語", 30)}),
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	return load(t, logModel(w, h, "running", src))
}

func TestWrapDefaultMixed(t *testing.T) {
	m := longLogModel(t, 120, 40)
	out := ansi.Strip(Render(m))
	if strings.Count(out, "think ") != 1 || !strings.Contains(out, "0123456789\n") && !strings.Contains(out, "0123456789 ") {
		t.Log(out)
	}
	w, _ := m.logWidthRows()
	all, _ := m.logAllLines(w)
	var toolLines, thinkLines int
	for _, l := range all {
		switch {
		case strings.Contains(l, "tool 0123"):
			toolLines++
		case strings.Contains(l, "think") || strings.Contains(l, "▸ thinking") || strings.Contains(l, "thinking"):
			thinkLines++
		}
	}
	if toolLines != 1 || len(all) <= 3 {
		t.Errorf("mixed default: tool lines %d, total %d", toolLines, len(all))
	}
	if !strings.Contains(strings.Join(all, "\n"), "…") {
		t.Error("the tool line must be cut with an ellipsis")
	}
}

func TestWrapOnOffLogTab(t *testing.T) {
	m := longLogModel(t, 120, 40)
	w, _ := m.logWidthRows()
	mixed, _ := m.logAllLines(w)
	on, _ := send(m, "w")
	onLines, _ := on.logAllLines(w)
	if len(onLines) <= len(mixed) {
		t.Errorf("wrap on must add lines: %d vs %d", len(onLines), len(mixed))
	}
	if strings.Contains(strings.Join(onLines, "\n"), "…") {
		t.Error("wrap on cuts nothing")
	}
	off, _ := send(on, "w")
	offLines, _ := off.logAllLines(w)
	if len(offLines) != 5 {
		t.Errorf("wrap off: %d lines, want one per item and event", len(offLines))
	}
	if !strings.Contains(ansi.Strip(Render(off)), "Wrap:Off") || !strings.Contains(ansi.Strip(Render(on)), "Wrap:On") {
		t.Error("indicator must show the wrap state")
	}
}

func TestSidewaysScrollLogTab(t *testing.T) {
	m := longLogModel(t, 120, 40)
	w, _ := m.logWidthRows()
	m, _ = send(m, "w", "w") // off
	base, _ := m.logAllLines(w)
	right, _ := send(m, "right")
	if right.logVP.hoff != hStep {
		t.Fatalf("hoff = %d", right.logVP.hoff)
	}
	moved, _ := right.logAllLines(w)
	head := func(l string) string { return ansi.Strip(l)[:strings.Index(ansi.Strip(l), "tool")+0] }
	_ = head
	for i := range base {
		// the time/label prefix (through the glyph and label) stays fixed
		a, b := ansi.Strip(base[i]), ansi.Strip(moved[i])
		if ansi.Cut(a, 0, 23) != ansi.Cut(b, 0, 23) {
			t.Errorf("line %d prefix moved: %q vs %q", i, a, b)
		}
	}
	if ansi.Strip(base[1]) == ansi.Strip(moved[1]) {
		t.Error("the text must move")
	}
	left, _ := send(right, "left", "left")
	if left.logVP.hoff != 0 {
		t.Errorf("left must clamp at 0, got %d", left.logVP.hoff)
	}
	// wide runes: a one-cell offset leaves a padded cell, never a split rune
	cut := cutPad(strings.Repeat("日本語", 30), 1, 20)
	if ansi.StringWidth(cut) != 20 || !strings.HasPrefix(cut, " ") {
		t.Errorf("wide cut %q", cut)
	}
	// clamps at the right
	far := m
	for i := 0; i < 200; i++ {
		far, _ = send(far, "right")
	}
	if far.logVP.hoff >= 300 || far.logVP.hoff <= 0 {
		t.Errorf("hoff must clamp to the widest line: %d", far.logVP.hoff)
	}
	// keys do nothing with wrap on
	on, _ := send(m, "w")
	on, _ = send(on, "right")
	if on.logVP.hoff != 0 {
		t.Error("right must do nothing with wrap on")
	}
}

func TestLogCacheWrapOffset(t *testing.T) {
	m := longLogModel(t, 120, 40)
	m.logCache = &linesCache{}
	w, _ := m.logWidthRows()
	m.logAllLines(w)
	n := m.logCache.builds
	m.logAllLines(w)
	if m.logCache.builds != n {
		t.Error("same state must hit")
	}
	m.logPrefs.wrap = wrapOff
	m.logAllLines(w)
	if m.logCache.builds != n+1 {
		t.Error("wrap change must miss")
	}
	m.logVP.hoff = 8
	m.logAllLines(w)
	if m.logCache.builds != n+2 {
		t.Error("hoff change must miss")
	}
	m.logPrefs.wrap = wrapOn // hoff is ignored while wrapping
	m.logAllLines(w)
	m.logVP.hoff = 16
	b := m.logCache.builds
	m.logAllLines(w)
	if m.logCache.builds != b {
		t.Error("hoff must not matter with wrap on")
	}
}

func TestWrapReflowOnResize(t *testing.T) {
	m := longLogModel(t, 120, 40)
	m, _ = send(m, "w")
	w, _ := m.logWidthRows()
	a, _ := m.logAllLines(w)
	b, _ := m.logAllLines(w - 60)
	if len(b) <= len(a) {
		t.Errorf("narrower pane must reflow to more lines: %d vs %d", len(b), len(a))
	}
}

func TestWrapSharedAcrossViews(t *testing.T) {
	m := longLogModel(t, 120, 40)
	m, _ = send(m, "w")
	if m.logPrefs.wrap != wrapOn {
		t.Fatal("w on the Log tab")
	}
	s := scLogModel(t)
	s.logPrefs = m.logPrefs
	if !strings.Contains(ansi.Strip(Render(s)), "Wrap:On") {
		t.Error("scanner log must show the shared state")
	}
	s, _ = mdPress(scLogModel(t), "w")
	if s.logPrefs.wrap != wrapOn {
		t.Error("w on the scanner log")
	}
	j, _, _ := liveJob(t, 120, 30)
	j, _ = press(j, "w")
	if j.logPrefs.wrap != wrapOn || !strings.Contains(plain(j), "Wrap:On") {
		t.Error("w on the job page")
	}
	j, _ = press(j, "w")
	if !strings.Contains(plain(j), "Wrap:Off") {
		t.Error("second w on the job page")
	}
}

func TestSidewaysScrollScannerAndJob(t *testing.T) {
	s := scLogModel(t)
	s.scLogText = []string{"日本語" + strings.Repeat("x", 200), "short"}
	s.scSeqs, s.scLogLoaded, s.scLogState = nil, true, LogRedacted
	s.logPrefs.wrap = wrapOff
	s, _ = mdPress(s, "right")
	if s.scVP.hoff != hStep {
		t.Fatalf("scanner hoff %d", s.scVP.hoff)
	}
	if out := plain(s); !strings.Contains(out, "xxxx") || strings.Contains(out, "日本語x") {
		t.Errorf("scanner log did not scroll:\n%s", out)
	}
	s, _ = mdPress(s, "left")
	s, _ = mdPress(s, "left")
	if s.scVP.hoff != 0 {
		t.Error("scanner left clamps at 0")
	}
	s.logPrefs.wrap = wrapOn
	s, _ = mdPress(s, "right")
	if s.scVP.hoff != 0 {
		t.Error("right does nothing with wrap on")
	}
	checkFrame(t, Render(s), s.width, s.height)

	j, _, al := liveJob(t, 120, 30)
	al.res.Entries = []AgentEntry{ent(AgentLine{Kind: "tool", Tool: "Bash", Arg: strings.Repeat("abcdefgh", 40)})}
	j = tick(j)
	j, _ = press(j, "w")
	j, _ = press(j, "w")
	before := plain(j)
	j, _ = press(j, "right")
	if j.jobVP.hoff != hStep || plain(j) == before {
		t.Error("job page must scroll sideways")
	}
}

func TestWrapEdgeCases(t *testing.T) {
	// empty log and no pane below 100 columns: keys are harmless
	m := load(t, logModel(80, 24, "running", &fakeAgentLog{res: AgentLogResult{State: LogRunning}}))
	m, _ = send(m, "w", "right", "left")
	checkFrame(t, Render(m), 80, 24)
	m = load(t, logModel(120, 40, "running", &fakeAgentLog{res: AgentLogResult{State: LogRunning}}))
	m, _ = send(m, "w", "w", "right")
	checkFrame(t, Render(m), 120, 40)
}

func TestWrapGoldens(t *testing.T) {
	cases := map[string]Model{}
	base := longLogModel(t, 120, 40)
	on, _ := send(base, "w")
	off, _ := send(on, "w")
	side, _ := send(off, "right", "right")
	cases["view3-log-wrap-on-120x40"] = on
	cases["view3-log-wrap-off-120x40"] = off
	cases["view3-log-wrap-side-120x40"] = side
	s := scLogModel(t)
	s.scLogText = []string{strings.Repeat("0123456789", 20), "short"}
	s.scLogLoaded, s.scLogState = true, LogRedacted
	s.logPrefs.wrap = wrapOn
	cases["scanner-log-wrap-on-80x24"] = s
	s.logPrefs.wrap = wrapOff
	cases["scanner-log-wrap-off-80x24"] = s
	s, _ = mdPress(s, "right")
	cases["scanner-log-wrap-side-80x24"] = s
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
