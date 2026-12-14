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

	"github.com/albertcbrown/ard/internal/snapshot"
)

func TestHelpForViewTwoGroups(t *testing.T) {
	var titles []string
	for _, s := range helpFor(2) {
		titles = append(titles, s.Title)
	}
	for _, want := range []string{"Move", "Look", "Change the issue (asks y/N)", "Choose what you see", "Everywhere"} {
		found := false
		for _, g := range titles {
			found = found || g == want
		}
		if !found {
			t.Errorf("group %q missing from %v", want, titles)
		}
	}
	if strings.Contains(strings.Join(helpLines(2), "\n"), "[ / ]") {
		t.Error("view 2 help lists [ / ]")
	}
}

func helpListsKey(lines []string, k string) bool {
	re := regexp.MustCompile(`(^ +|  |/)` + regexp.QuoteMeta(k) + `( |/|$)`)
	for _, l := range lines {
		if re.MatchString(l) {
			return true
		}
	}
	return false
}

func stagesFullModel() Model {
	s := busyStages()
	m := stagesModel(160, 45, s)
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m = m.WithRunNow(func(string, string) (string, error) { return "woke", nil })
	m.open = func(string) error { return nil }
	m.stage = stYou
	return m
}

func effectKey(m Model) string {
	return fmt.Sprint(m.stage, m.card, m.cardWhy, m.confirmApprove != nil, m.confirmHold != nil,
		m.confirmQuit, m.help, m.cfgScreen, m.toast, m.status, m.detail, m.view)
}

func TestStagesKeyConsistency(t *testing.T) {
	lines := helpLines(2)
	// Every key the help names works (each is tried on a card that allows it).
	for _, k := range []string{"left", "right", "j", "k", "enter", "w", "o", "h", "H", "a", "n"} {
		m := stagesFullModel()
		if k == "n" {
			m.stage = stWork
		}
		if k == "left" || k == "right" {
			m.stage = stWork
		}
		if k == "k" {
			m.card = 1
		}
		before := effectKey(m)
		n, cmd := press(m, k)
		if effectKey(n) == before && cmd == nil {
			t.Errorf("key %q has no effect on view 2", k)
		}
	}
	// Every letter with an effect is in the help.
	for c := 'a'; c <= 'z'; c++ {
		for _, k := range []string{string(c), strings.ToUpper(string(c))} {
			listed := helpListsKey(lines, k)
			for _, st := range []int{stIntake, stYou, stWork, stDone} {
				m := stagesFullModel()
				m.stage = st
				before := effectKey(m)
				n, cmd := press(m, k)
				if (effectKey(n) != before || cmd != nil) && !listed {
					t.Errorf("key %q works on view 2 (stage %d) but is not in the help", k, st)
				}
			}
		}
	}
}

func TestStagesFooterWidths(t *testing.T) {
	for _, w := range []int{80, 120, 160} {
		m := stagesFullModel()
		m.width = w
		m.card = 0
		f := m.footer()
		if ansi.StringWidth(f) > w {
			t.Errorf("w=%d footer %d cells: %q", w, ansi.StringWidth(f), f)
		}
		if !strings.Contains(f, "? help") || !strings.Contains(f, "enter open") {
			t.Errorf("w=%d footer %q", w, f)
		}
	}
	m := stagesModel(80, 24, idleStages())
	if f := m.footer(); !strings.Contains(f, "enter: nothing to open") {
		t.Errorf("empty board footer %q", f)
	}
}

func TestStagesHoldPromptKeepsBoard(t *testing.T) {
	for _, k := range []string{"h", "H"} {
		m, _ := press(stagesFullModel(), k)
		if m.confirmHold == nil {
			t.Fatalf("%s: no prompt", k)
		}
		lines := strings.Split(ansi.Strip(Render(m)), "\n")
		if !strings.Contains(lines[2], "#659") {
			t.Errorf("%s: prompt not on body line 1: %q", k, lines[2])
		}
		if !strings.Contains(strings.Join(lines, "\n"), "┃") {
			t.Errorf("%s: board not drawn", k)
		}
	}
}

func TestStagesNWakesLoop(t *testing.T) {
	var kind, name string
	m := stagesFullModel().WithRunNow(func(k, n string) (string, error) { kind, name = k, n; return "woke " + n, nil })
	for st, want := range map[int]string{stWork: "workers", stReview: "reviewers", stMerge: "merger"} {
		kind, name = "", ""
		m.stage, m.card = st, 0
		_, cmd := press(m, "n")
		if cmd == nil {
			t.Fatalf("column %d: no command", st)
		}
		cmd()
		if kind != "loop" || name != want {
			t.Fatalf("column %d: woke %q %q, want %q", st, kind, name, want)
		}
	}
	for _, st := range []int{stYou, stDone} {
		m.stage, m.toast = st, ""
		m2, cmd := press(m, "n")
		if cmd != nil || m2.toast != "no loop for this column" {
			t.Fatalf("column %d: cmd=%v toast=%q", st, cmd != nil, m2.toast)
		}
	}
	m = stagesFullModel()
	m.runNow = nil
	m.stage = stWork
	if m, cmd := press(m, "n"); cmd != nil || m.toast != "" {
		t.Fatal("n without runNow did something")
	}
}

func TestStagesOpenPR(t *testing.T) {
	var got string
	var err error
	m := stagesFullModel()
	m.open = func(u string) error { got = u; return err }
	m.stage = stMerge
	m.card = 0
	if m.cardIssue() != 0 || m.cardPR() != 643 {
		t.Fatalf("card issue %d pr %d", m.cardIssue(), m.cardPR())
	}
	m, _ = press(m, "o")
	if got != "https://github.com/o/r/pull/643" || m.toast != "opened #643 in the browser" {
		t.Fatalf("pr: %q %q", got, m.toast)
	}
	m.stage, m.card = stYou, 0
	m, _ = press(m, "o")
	if got != "https://github.com/o/r/issues/659" {
		t.Fatalf("issue: %q", got)
	}
	err = fmt.Errorf("no opener")
	m, _ = press(m, "o")
	if m.toast != "could not open the browser: https://github.com/o/r/issues/659" {
		t.Fatalf("toast %q", m.toast)
	}
}

func TestStagesApproveNoPlan(t *testing.T) {
	m := stagesFullModel()
	m.snap.Queue = nil
	m.snap.Open = append(m.snap.Open, snapshot.OpenIssue{Number: 700, Title: "x"})
	m.stage = stYou
	n := m.cardIssue()
	if n == 0 {
		m.stage = stWork
		n = m.cardIssue()
	}
	m, _ = press(m, "a")
	if m.confirmApprove != nil || !strings.Contains(m.toast, "has no plan waiting for approval") {
		t.Fatalf("toast %q for #%d", m.toast, n)
	}
}

func TestStagesHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := stagesModel(sz[0], sz[1], busyStages())
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := helpAboveGlossary(ansi.Strip(out)) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("stages-help-%dx%d.golden", sz[0], sz[1]))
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
	}
}

// helpAboveGlossary drops the rows between a help frame's "Blocking
// reasons" row and its bottom border, so the help goldens hold only the
// page's own rows: a new glossary entry (snapshot.Glossary) does not make
// them stale. TestHelpDrawsGlossary checks the glossary rows. A frame
// without the heading is returned whole.
func helpAboveGlossary(frame string) string {
	lines := strings.Split(frame, "\n")
	for i, l := range lines {
		if strings.Contains(l, "Blocking reasons") && i+1 < len(lines) {
			return strings.Join(append(lines[:i+1:i+1], lines[len(lines)-1]), "\n")
		}
	}
	return frame
}

func TestHelpDrawsGlossary(t *testing.T) {
	for _, view := range []int{1, 2, 3, 4, 5} {
		m := stagesModel(200, 120, busyStages())
		m.view, m.help = view, true
		out := ansi.Strip(Render(m))
		if !strings.Contains(out, "Blocking reasons") {
			t.Fatalf("view %d: help has no Blocking reasons heading", view)
		}
		for _, g := range snapshot.Glossary {
			if !strings.Contains(out, g.Code+": ") {
				t.Errorf("view %d: help does not list glossary code %q", view, g.Code)
			}
		}
	}
}

func TestStagesRetryKeyListedAndWorks(t *testing.T) {
	if !helpListsKey(helpLines(2), "t") {
		t.Fatal("view 2 help does not list t")
	}
	m := stagesFullModel()
	for st := 0; st < stageCount; st++ {
		m.stage, m.card = st, 0
		n := m.cardIssue()
		if n == 0 {
			continue
		}
		m.snap.Open = append([]snapshot.OpenIssue(nil), m.snap.Open...)
		found := false
		for i := range m.snap.Open {
			if m.snap.Open[i].Number == n {
				m.snap.Open[i].Labels = []string{"ard:executor:failed"}
				found = true
			}
		}
		if !found {
			m.snap.Open = append(m.snap.Open, snapshot.OpenIssue{Number: n, Title: "x", Labels: []string{"ard:executor:failed"}})
		}
		out, _ := press(m, "t")
		if out.confirmHold == nil {
			t.Fatalf("t on failed #%d opened no prompt; toast %q", n, out.toast)
		}
		return
	}
	t.Fatal("no card with an issue on the board")
}

func TestHelpForViewOneGroups(t *testing.T) {
	var titles []string
	for _, sec := range helpFor(1) {
		titles = append(titles, sec.Title)
	}
	want := []string{"", "Move", "Look", "Change the issue (asks y/N)", "Run", "Other"}
	if strings.Join(titles, "|") != strings.Join(want, "|") {
		t.Errorf("groups %q, want %q", titles, want)
	}
	lines := helpLines(1)
	if strings.Contains(strings.Join(lines, "\n"), "[ / ]") {
		t.Error("view 1 help lists [ / ]")
	}
	for _, k := range []string{"w", "R"} {
		if helpListsKey(lines, k) {
			t.Errorf("view 1 help lists %q, which does nothing there", k)
		}
	}
}

// dashFullModel is view 1 with every optional control wired and a fixture
// that has an issue, a running job, events, a failed issue, a queued plan
// and scanner rows.
func dashFullModel() Model {
	s := dashBusy()
	s.Scanners = runNowSnap().Scanners
	s.Queue = []snapshot.QueueItem{{Issue: 659, Title: "flaky", Role: "engineer"}}
	s.Open = append(s.Open, snapshot.OpenIssue{Number: 777, Title: "failed one", Labels: []string{"ard:executor:failed"}})
	m := dashModel(160, 45, s).WithControls(&fakeCtl{}).WithScanners(baseScanners())
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m = m.WithRunNow(func(string, string) (string, error) { return "woke", nil })
	m.open = func(string) error { return nil }
	return m
}

// selectIssue moves the issue selection to issue n.
func selectIssue(m Model, n int) Model {
	for i := range m.rows() {
		m.selected = i
		if m.sel() == n {
			return m
		}
	}
	return m
}

func dashEffect(m Model) string {
	return fmt.Sprint(effectKey(m), m.focus, m.selected, m.boxSel, len(m.dashNav), m.confirmRunNow != nil, m.scPage, m.confirmUnpause)
}

func TestDashKeyConsistency(t *testing.T) {
	lines := helpLines(1)
	type try struct {
		key   string
		setup func(m Model) Model
	}
	focus := func(b dashBoxID) func(Model) Model {
		return func(m Model) Model { m.focus = b; return m }
	}
	drilled := func(m Model) Model { m, _ = press(m, "enter"); return m }
	tries := []try{
		{"left", nil}, {"right", nil},
		{"j", nil}, {"down", nil},
		{"k", func(m Model) Model { m.selected = 1; return m }},
		{"up", func(m Model) Model { m.selected = 1; return m }},
		{"enter", nil},
		{"esc", drilled},
		{"o", nil},
		{"h", nil}, {"H", nil},
		{"t", func(m Model) Model { return selectIssue(m, 777) }},
		{"a", func(m Model) Model { return selectIssue(m, 659) }},
		{"n", focus(boxTick)},
		{"1", func(m Model) Model { m.view = 3; return m }}, {"2", nil}, {"3", nil}, {"4", nil}, {"5", nil},
		{"tab", nil}, {"shift+tab", nil},
		{"c", nil}, {"p", nil}, {"+", nil}, {"-", nil}, {"r", nil}, {"q", nil}, {"?", nil},
	}
	for _, tr := range tries {
		m := dashFullModel()
		if tr.setup != nil {
			m = tr.setup(m)
		}
		before := dashEffect(m)
		n, cmd := press(m, tr.key)
		if dashEffect(n) == before && cmd == nil {
			t.Errorf("key %q is listed but has no effect on view 1", tr.key)
		}
	}
	for _, k := range []string{"left/right", "j/k", "enter", "esc", "o", "h", "H", "t", "a", "n", "1-6", "tab/shift+tab", "c", "p", "+/-", "r", "q", "ctrl+c", "?"} {
		if !strings.Contains(strings.Join(lines, "\n"), k) {
			t.Errorf("help does not list %q", k)
		}
	}
	// Every single-character key with an effect, in any box and on any
	// selection, is listed. =, _ are aliases of + and -, as in view 2.
	aliases := map[string]bool{"=": true, "_": true}
	for c := rune('!'); c <= '~'; c++ {
		k := string(c)
		if c >= '1' && c <= '6' || aliases[k] {
			continue
		}
		listed := helpListsKey(lines, k)
		for b := boxIssues; b < boxCount; b++ {
			for _, n := range []int{0, 56, 659, 777} {
				m := dashFullModel()
				m.focus = b
				if n > 0 {
					m = selectIssue(m, n)
				}
				before := dashEffect(m)
				out, cmd := press(m, k)
				if (dashEffect(out) != before || cmd != nil) && !listed {
					t.Errorf("key %q works on view 1 (box %d, issue %d) but is not in the help", k, b, n)
				}
			}
		}
	}
}

func TestDashFooterWidths(t *testing.T) {
	for _, w := range []int{80, 120, 160} {
		for _, wired := range []bool{true, false} {
			for b := boxIssues; b < boxCount; b++ {
				for sel := 0; sel < 5; sel++ {
					m := dashFullModel()
					if !wired {
						m.hold, m.approve, m.runNow, m.scanners = nil, nil, nil, nil
					}
					m.width, m.focus = w, b
					m.boxSel[boxTick] = sel
					f := m.footer()
					if ansi.StringWidth(f) > 80 {
						t.Errorf("w=%d box %d: footer %d cells: %q", w, b, ansi.StringWidth(f), f)
					}
					head, ok := strings.CutSuffix(f, "  ? all keys")
					if !ok {
						t.Fatalf("footer %q does not end in ? all keys", f)
					}
					if n := strings.Count(head, "  ") + 1; n > 5 {
						t.Errorf("footer %q has %d keys", f, n)
					}
				}
			}
		}
	}
}

func TestDashHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := dashModel(sz[0], sz[1], dashBusy())
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := helpAboveGlossary(ansi.Strip(out)) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("dashboard-help-%dx%d.golden", sz[0], sz[1]))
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
	}
}

func TestHelpForViewThree(t *testing.T) {
	var titles []string
	for _, sec := range helpFor(3) {
		titles = append(titles, sec.Title)
	}
	want := []string{"", "Move", "Look", "Change the issue (asks y/N)", "Other"}
	if strings.Join(titles, "|") != strings.Join(want, "|") {
		t.Errorf("groups %q, want %q", titles, want)
	}
	lines := helpLines(3)
	for _, k := range []string{"n", "R", "w", "left/right"} {
		for _, l := range lines {
			if strings.HasPrefix(l, "  "+k+" ") {
				t.Errorf("view 3 help has a row for %q: %q", k, l)
			}
		}
	}
}

// mdKeyMsg builds a key press for the names the view 3 tests use.
func mdKeyMsg(s string) tea.KeyPressMsg {
	named := map[string]rune{"tab": tea.KeyTab, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft,
		"right": tea.KeyRight, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "end": tea.KeyEnd}
	switch {
	case s == "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case strings.HasPrefix(s, "ctrl+"):
		return tea.KeyPressMsg{Code: rune(s[5]), Mod: tea.ModCtrl}
	case named[s] != 0:
		return tea.KeyPressMsg{Code: named[s]}
	}
	return keyMsg(s)
}

func mdPress(m Model, s string) (Model, tea.Cmd) {
	n, cmd := m.Update(mdKeyMsg(s))
	return n.(Model), cmd
}

// mdFullModel is view 3 on the Log tab with every optional control wired, a
// long log, a failed issue and a queued plan.
func mdFullModel() Model {
	m := logModel(160, 45, "running", &fakeAgentLog{})
	m.snap.Open = append(append([]snapshot.OpenIssue(nil), m.snap.Open...),
		snapshot.OpenIssue{Number: 777, Title: "failed one", Labels: []string{"ard:executor:failed"}})
	m.snap.Queue = append(append([]snapshot.QueueItem(nil), m.snap.Queue...),
		snapshot.QueueItem{Issue: 643, Title: "plan", Role: "engineer"})
	m = m.WithControls(&fakeCtl{})
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m.open = func(string) error { return nil }
	for i := 0; i < 80; i++ {
		m.logEntries = append(m.logEntries, logEntry{ent(AgentLine{Kind: "thinking", Text: fmt.Sprint("line ", i)}), m.snap.TakenAt, uint64(i + 1)})
	}
	m.logVP = logViewport{off: true, set: true, seq: 6}
	return m
}

func mdEffect(m Model) string {
	return fmt.Sprint(effectKey(m), m.tab, m.selected, m.logMode, m.logVP, m.confirmUnpause)
}

func TestMasterDetailKeyConsistency(t *testing.T) {
	lines := helpLines(3)
	type try struct {
		key   string
		setup func(Model) Model // nil: the full model
	}
	logTab := func(m Model) Model { m.tab = 3; return m }
	paused := func(m Model) Model { m.tab, m.logVP.off = 3, true; return m }
	scrolled := func(m Model) Model { m.tab, m.logVP = 3, logViewport{off: true, set: true, seq: 11}; return m }
	tries := []try{
		{"j", nil}, {"down", nil},
		{"k", func(m Model) Model { m.selected = 1; return m }},
		{"up", func(m Model) Model { m.selected = 1; return m }},
		{"1", func(m Model) Model { m.view = 3; return m }}, {"2", nil}, {"3", func(m Model) Model { m.view = 1; return m }}, {"4", nil}, {"5", nil},
		{"tab", nil}, {"shift+tab", nil},
		{"enter", nil}, {"[", nil}, {"]", nil}, {"o", nil}, // enter and o need a selected issue
		{"v", logTab}, {"down", logTab}, {"up", scrolled}, {"pgdown", logTab}, {"pgup", scrolled},
		{"ctrl+d", logTab}, {"ctrl+u", scrolled}, {"G", paused}, {"end", paused},
		{"h", nil}, {"H", nil}, // need a selected issue
		{"t", func(m Model) Model { return selectIssue(m, 777) }},
		{"a", func(m Model) Model { return selectIssue(m, 643) }},
		{"c", nil}, {"p", nil}, {"+", nil}, {"-", nil}, {"r", nil}, {"ctrl+l", nil}, {"q", nil}, {"?", nil},
	}
	for _, tr := range tries {
		m := mdFullModel()
		if tr.setup != nil {
			m = tr.setup(m)
		}
		before := mdEffect(m)
		n, cmd := mdPress(m, tr.key)
		if mdEffect(n) == before && cmd == nil {
			t.Errorf("key %q is listed but has no effect on view 3", tr.key)
		}
	}
	// No selection: the keys that need one are inert but stay listed.
	m := mdFullModel()
	m.selected, m.tab = 999, 0 // past the last row: nothing selected
	for _, k := range []string{"enter", "o", "h", "H", "t", "a"} {
		if n, cmd := mdPress(m, k); mdEffect(n) != mdEffect(m) || cmd != nil {
			t.Errorf("key %q did something with no issue selected", k)
		}
	}
	for _, k := range []string{"j/k", "down/up", "1-6", "tab/shift+tab", "enter", "[ / ]", "o", "h", "H", "t", "a", "v",
		"up/down", "pgup/pgdn", "ctrl+u/ctrl+d", "G", "end", "c", "p", "+ / -", "r", "ctrl+l", "q", "ctrl+c", "?"} {
		if !strings.Contains(strings.Join(lines, "\n"), k) {
			t.Errorf("help does not list %q", k)
		}
	}
	// Every key with an effect, on any tab and any selection, is listed.
	listed := func(k string) bool {
		switch k {
		case "[", "]":
			return strings.Contains(strings.Join(lines, "\n"), "[ / ]")
		case "+", "-":
			return strings.Contains(strings.Join(lines, "\n"), "+ / -")
		case "pgup", "pgdown":
			return helpListsKey(lines, "pgup") && helpListsKey(lines, "pgdn")
		case "ctrl+d", "ctrl+u":
			return strings.Contains(strings.Join(lines, "\n"), "ctrl+u/ctrl+d")
		}
		return helpListsKey(lines, k)
	}
	var keys []string
	for c := rune('!'); c <= '~'; c++ {
		if k := string(c); k != "=" && k != "_" && (c < '1' || c > '6') { // = and _ alias + and -
			keys = append(keys, k)
		}
	}
	keys = append(keys, "tab", "shift+tab", "enter", "left", "right", "up", "down", "pgup", "pgdown", "end", "esc", "ctrl+d", "ctrl+u", "ctrl+l")
	for _, k := range keys {
		for _, tab := range []int{0, 3} {
			for _, logPaused := range []bool{false, true} {
				for sel := range mdFullModel().rows() {
					m := mdFullModel()
					m.tab, m.selected, m.logVP.off = tab, sel, logPaused
					before := mdEffect(m)
					n, cmd := mdPress(m, k)
					if (mdEffect(n) != before || cmd != nil) && !listed(k) {
						t.Errorf("key %q works on view 3 (tab %d, row %d) but is not in the help", k, tab, sel)
					}
				}
			}
		}
	}
}

func TestMDFooterWidths(t *testing.T) {
	for _, w := range []int{80, 100} {
		for mask := 0; mask < 8; mask++ {
			for _, tab := range []int{0, 3} {
				m := mdFullModel()
				m.width, m.tab = w, tab
				if mask&1 != 0 {
					m.open = nil
				}
				if mask&2 != 0 {
					m.approve = nil
				}
				if mask&4 != 0 {
					m.hold, m.agentLog = nil, nil
				}
				f := m.footer()
				if ansi.StringWidth(f) > 80 || !strings.HasSuffix(f, "? all keys") {
					t.Errorf("w=%d mask=%d tab=%d footer %q", w, mask, tab, f)
				}
			}
		}
	}
}

func TestMDHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := model(sz[0], sz[1], mdSnap(true))
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := helpAboveGlossary(ansi.Strip(out)) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("md-help-%dx%d.golden", sz[0], sz[1]))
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
	}
}

func TestHelpForViewFourGroups(t *testing.T) {
	var titles []string
	for _, sec := range helpFor(4) {
		titles = append(titles, sec.Title)
	}
	want := []string{"", "Move", "Look", "Change the issue (asks y/N)", "Other"}
	if strings.Join(titles, "|") != strings.Join(want, "|") {
		t.Errorf("groups %q, want %q", titles, want)
	}
	lines := helpLines(4)
	if strings.Contains(strings.Join(lines, "\n"), "[ / ]") {
		t.Error("view 4 help lists [ / ]")
	}
	for _, k := range []string{"n", "R", "w"} {
		for _, l := range lines {
			if strings.HasPrefix(l, "  "+k+" ") {
				t.Errorf("view 4 help has a row for %q: %q", k, l)
			}
		}
	}
}

// tlFullModel is view 4 with every control wired, several Not-workable items,
// a failed issue and a queued plan.
func tlFullModel() Model {
	m := tlModel(160, 45, tlBusy())
	m.snap.Open = append(append([]snapshot.OpenIssue(nil), m.snap.Open...),
		snapshot.OpenIssue{Number: 777, Title: "failed one", Labels: []string{"ard:executor:failed"}})
	m.snap.Queue = append(append([]snapshot.QueueItem(nil), m.snap.Queue...),
		snapshot.QueueItem{Issue: 643, Title: "plan", Role: "engineer"})
	m.snap.Issues = []snapshot.IssueView{{Issue: 7}, {Issue: 777}, {Issue: 643}}
	m = m.WithControls(&fakeCtl{})
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m.open = func(string) error { return nil }
	m.view = 4
	return m
}

func tlEffect(m Model) string {
	return fmt.Sprint(effectKey(m), m.tlSel, m.tlWhy, m.confirmUnpause)
}

func TestTimelineKeyConsistency(t *testing.T) {
	lines := helpLines(4)
	text := strings.Join(lines, "\n")
	type try struct {
		key   string
		setup func(Model) Model
	}
	tries := []try{
		{"j", nil}, {"down", nil},
		{"k", func(m Model) Model { m.tlSel = 1; return m }},
		{"up", func(m Model) Model { m.tlSel = 1; return m }},
		{"enter", nil},
		{"esc", func(m Model) Model { m.tlWhy = true; return m }},
		{"o", nil}, {"h", nil}, {"H", nil},
		{"t", func(m Model) Model { return selectIssue(m, 777) }},
		{"a", func(m Model) Model { return selectIssue(m, 7) }},
		{"1", nil}, {"2", nil}, {"3", nil}, {"5", nil}, {"tab", nil}, {"shift+tab", nil},
		{"c", nil}, {"p", nil}, {"+", nil}, {"-", nil}, {"r", nil}, {"q", nil}, {"?", nil},
	}
	for _, tr := range tries {
		m := tlFullModel()
		if tr.setup != nil {
			m = tr.setup(m)
		}
		before := tlEffect(m)
		n, cmd := mdPress(m, tr.key)
		if tlEffect(n) == before && cmd == nil {
			t.Errorf("key %q is listed but has no effect on view 4", tr.key)
		}
	}
	for _, k := range []string{"j/k", "down/up", "enter", "esc", "o", "h", "H", "t", "a", "1-6", "tab/shift+tab",
		"c", "p", "+ / -", "r", "ctrl+l", "q", "ctrl+c", "?"} {
		if !strings.Contains(text, k) {
			t.Errorf("help does not list %q", k)
		}
	}
	listed := func(k string) bool {
		switch k {
		case "+", "-":
			return strings.Contains(text, "+ / -")
		case "1", "2", "3", "4", "5", "6":
			return strings.Contains(text, "1-6")
		}
		return helpListsKey(lines, k)
	}
	var keys []string
	for c := rune('!'); c <= '~'; c++ {
		if k := string(c); k != "=" && k != "_" { // = and _ alias + and -
			keys = append(keys, k)
		}
	}
	keys = append(keys, "tab", "shift+tab", "enter", "left", "right", "up", "down", "pgup", "pgdown", "end", "esc", "ctrl+d", "ctrl+u", "ctrl+l")
	for _, k := range keys {
		for sel := 0; sel < 4; sel++ {
			for _, why := range []bool{false, true} {
				for _, pick := range []int{0, 7, 643, 777} {
					m := tlFullModel()
					m.tlSel, m.tlWhy = sel, why
					if pick > 0 {
						m = selectIssue(m, pick)
					}
					before := tlEffect(m)
					n, cmd := mdPress(m, k)
					if (tlEffect(n) != before || cmd != nil) && !listed(k) && k != "ctrl+l" {
						t.Errorf("key %q works on view 4 (item %d) but is not in the help", k, sel)
					}
				}
			}
		}
	}
	// No items: enter does nothing but stays listed.
	m := tlFullModel()
	m.snap.Open, m.snap.Queue, m.snap.NeedsYou = nil, nil, nil
	if n, _ := mdPress(m, "enter"); n.tlWhy {
		t.Error("enter opened why with no items")
	}
}

func TestTimelineFooterWidths(t *testing.T) {
	for _, w := range []int{80, 120, 160} {
		for mask := 0; mask < 4; mask++ {
			m := tlFullModel()
			m.width = w
			if mask&1 != 0 {
				m.hold = nil
			}
			if mask&2 != 0 {
				m.approve = nil
			}
			f := m.footer()
			if ansi.StringWidth(f) > min(w, 80) || !strings.HasSuffix(f, "? all keys") {
				t.Errorf("w=%d mask=%d footer %q", w, mask, f)
			}
			if n := strings.Count(strings.TrimSuffix(f, "? all keys"), "  "); n > 5 {
				t.Errorf("w=%d mask=%d footer %q has more than 5 keys", w, mask, f)
			}
		}
	}
}

func TestTimelineHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := tlModel(sz[0], sz[1], tlBusy())
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := helpAboveGlossary(ansi.Strip(out)) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("timeline-help-%dx%d.golden", sz[0], sz[1]))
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
	}
}

// calmFullModel is view 5 with every control wired, several Do next items, a
// failed issue and a queued plan.
func calmFullModel() Model {
	m := calmModel(160, 45, calmIdle())
	m.snap.Open = []snapshot.OpenIssue{{Number: 240, Title: "limits notices", Labels: []string{"ard:executor:failed"}}}
	m.snap.Queue = []snapshot.QueueItem{{Issue: 659, Title: "flaky lock test", Role: "engineer"}}
	m = m.WithControls(&fakeCtl{})
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m.open = func(string) error { return nil }
	return m
}

func calmEffect(m Model) string {
	return fmt.Sprint(effectKey(m), m.calmSel, m.calmOpen, m.confirmUnpause)
}

func TestHelpForViewFiveGroups(t *testing.T) {
	var titles []string
	for _, sec := range helpFor(5) {
		titles = append(titles, sec.Title)
	}
	want := []string{"", "Move", "Look", "Change the issue (asks y/N)", "Run", "Other"}
	if strings.Join(titles, "|") != strings.Join(want, "|") {
		t.Errorf("groups %q, want %q", titles, want)
	}
	lines := helpLines(5)
	if strings.Contains(strings.Join(lines, "\n"), "[ / ]") {
		t.Error("view 5 help lists [ / ]")
	}
	for _, k := range []string{"n", "R", "w"} {
		for _, l := range lines {
			if strings.HasPrefix(l, "  "+k+" ") {
				t.Errorf("view 5 help has a row for %q: %q", k, l)
			}
		}
	}
}

func TestJobPageHelpGroups(t *testing.T) {
	var titles []string
	for _, s := range helpFor(viewJobPage) {
		if s.Title != "" {
			titles = append(titles, s.Title)
		}
	}
	if got := strings.Join(titles, ","); got != "Move,Look,Other" {
		t.Errorf("groups = %s", got)
	}
	lines := helpLines(viewJobPage)
	for _, k := range []string{"a", "h", "H", "t", "n", "o", "R", "c", "p", "[", "]", "1-6", "tab", "+/-"} {
		if helpListsKey(lines, k) {
			t.Errorf("job help lists %q, which does nothing here", k)
		}
	}
}

func TestCalmKeyConsistency(t *testing.T) {
	lines := helpLines(5)
	text := strings.Join(lines, "\n")
	type try struct {
		key   string
		setup func(Model) Model
	}
	sel := func(i int) func(Model) Model {
		return func(m Model) Model { m.calmSel = i; return m }
	}
	// Items sort by issue number: 56, 240 (failed), 659 (plan queued).
	tries := []try{
		{"j", nil}, {"down", nil}, {"k", sel(1)}, {"up", sel(1)},
		{"enter", nil},
		{"esc", func(m Model) Model { m.calmOpen = true; return m }},
		{"o", nil}, {"h", nil}, {"H", nil},
		{"t", sel(1)}, {"a", sel(2)},
		{"1", nil}, {"2", nil}, {"3", nil}, {"4", nil}, {"tab", nil}, {"shift+tab", nil},
		{"c", nil}, {"p", nil}, {"+", nil}, {"=", nil}, {"-", nil}, {"_", nil},
		{"r", nil}, {"ctrl+l", nil}, {"q", nil}, {"?", nil},
	}
	for _, tr := range tries {
		m := calmFullModel()
		if tr.setup != nil {
			m = tr.setup(m)
		}
		before := calmEffect(m)
		n, cmd := mdPress(m, tr.key)
		if calmEffect(n) == before && cmd == nil {
			t.Errorf("key %q is listed but has no effect on view 5", tr.key)
		}
	}
	for _, k := range []string{"j/k", "down/up", "enter", "esc", "o", "h", "H", "t", "a", "1-6", "tab/shift+tab",
		"c", "p", "+ / -", "r", "ctrl+l", "q", "ctrl+c", "?"} {
		if !strings.Contains(text, k) {
			t.Errorf("help does not list %q", k)
		}
	}
	listed := func(k string) bool {
		switch k {
		case "+", "-":
			return strings.Contains(text, "+ / -")
		case "1", "2", "3", "4", "5", "6":
			return strings.Contains(text, "1-6")
		}
		return helpListsKey(lines, k)
	}
	var keys []string
	for c := rune('!'); c <= '~'; c++ {
		if k := string(c); k != "=" && k != "_" { // = and _ alias + and -
			keys = append(keys, k)
		}
	}
	keys = append(keys, "tab", "shift+tab", "enter", "left", "right", "up", "down", "pgup", "pgdown", "end", "esc", "ctrl+d", "ctrl+u", "ctrl+l")
	for _, k := range keys {
		for sel := 0; sel < 3; sel++ {
			for _, open := range []bool{false, true} {
				m := calmFullModel()
				m.calmSel, m.calmOpen = sel, open
				before := calmEffect(m)
				n, cmd := mdPress(m, k)
				if (calmEffect(n) != before || cmd != nil) && !listed(k) {
					t.Errorf("key %q works on view 5 (item %d) but is not in the help", k, sel)
				}
			}
		}
	}
	// Keys that need a selection do nothing without one, and say so.
	for _, k := range []string{"h", "H", "t", "a", "o"} {
		m := calmFullModel()
		m.snap.NeedsYou = nil
		before := calmEffect(m)
		if n, cmd := mdPress(m, k); calmEffect(n) != before || cmd != nil {
			t.Errorf("key %q has an effect with no Do next item", k)
		}
		found := false
		for _, l := range lines {
			if strings.HasPrefix(l, "  "+k+" ") && strings.Contains(l, "needs a") {
				found = true
			}
		}
		if !found {
			t.Errorf("help row for %q does not say it needs a selection", k)
		}
	}
	// t on a non-failed item only toasts; a without a queued plan does nothing.
	if n, _ := mdPress(calmFullModel(), "t"); n.confirmHold != nil || n.toast == "" {
		t.Error("t on a non-failed item should only toast")
	}
	if n, _ := mdPress(calmFullModel(), "a"); n.confirmApprove != nil {
		t.Error("a without a queued plan opened a prompt")
	}
}

func TestCalmFooterWidths(t *testing.T) {
	for _, w := range []int{40, 80, 120, 160} {
		for mask := 0; mask < 4; mask++ {
			m := calmFullModel()
			m.width = w
			if mask&1 != 0 {
				m.hold = nil
			}
			if mask&2 != 0 {
				m.approve = nil
			}
			f := m.footer()
			if ansi.StringWidth(f) > 80 || !strings.HasSuffix(f, "? all keys") {
				t.Errorf("w=%d mask=%d footer %q", w, mask, f)
			}
			if mask&1 != 0 && (strings.Contains(f, "h human") || strings.Contains(f, "H hold")) {
				t.Errorf("w=%d footer %q lists h/H without a hold handler", w, f)
			}
			if mask&2 != 0 && strings.Contains(f, "a approve") {
				t.Errorf("w=%d footer %q lists a without an approve handler", w, f)
			}
			if n := strings.Count(strings.TrimSuffix(f, "? all keys"), "  "); n > 5 {
				t.Errorf("w=%d mask=%d footer %q has more than 5 keys", w, mask, f)
			}
		}
	}
}

func TestCalmFooterOverrides(t *testing.T) {
	m := calmFullModel()
	m.setToast("hello toast")
	if f := m.footer(); strings.Contains(f, "? all keys") {
		t.Errorf("toast did not replace footer: %q", f)
	}
	m = calmFullModel()
	m.confirmQuit = true
	if f := m.footer(); f != "quit? y/n" {
		t.Errorf("quit prompt footer %q", f)
	}
	m = calmFullModel()
	m.confirmHold = &holdPrompt{Issue: 56, Label: "ard:hold"}
	if f := m.footer(); !strings.Contains(f, "confirm") {
		t.Errorf("hold prompt footer %q", f)
	}
}

func TestCalmHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := calmModel(sz[0], sz[1], calmBusy())
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := helpAboveGlossary(ansi.Strip(out)) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("calm-help-%dx%d.golden", sz[0], sz[1]))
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
	}
}

func jobEffect(m Model) string {
	return fmt.Sprint(m.jobPage, m.jobView, m.jobFile, m.jobVP, m.confirmQuit, m.help, m.cfgScreen,
		m.detail, m.view, m.confirmApprove != nil, m.confirmHold != nil, m.toast, m.status, m.stage, m.card)
}

func TestJobPageKeyConsistency(t *testing.T) {
	lines := helpLines(viewJobPage)
	longFile := func(t *testing.T) Model {
		src := baseJobs()
		m := openedJob(t, 80, 24, src)
		m.jobFile = 0
		m, cmd := press(m, "enter")
		m = jrun(m, cmd)
		m.jobText = make([]string, 100)
		m.jobVP = logViewport{off: true, set: true, seq: 11}
		return m
	}
	listM := func(t *testing.T) Model {
		m := openedJob(t, 80, 24, baseJobs())
		m.jobFile = 1
		return m
	}
	// Each listed key has an effect in the state where it is meant to work.
	for _, tc := range []struct {
		key  string
		file bool
	}{
		{"down", false}, {"j", false}, {"up", false}, {"k", false}, {"enter", false},
		{"esc", false}, {"esc", true}, {"pgup", true}, {"pgdown", true}, {"ctrl+u", true}, {"ctrl+d", true},
		{"g", true}, {"G", true}, {"q", false}, {"?", false},
	} {
		m := listM(t)
		if tc.file {
			m = longFile(t)
		}
		if tc.key == "down" || tc.key == "j" {
			m.jobFile = 0
		}
		before := jobEffect(m)
		next, cmd := m.handleKey(jkeyMsg(tc.key))
		if jobEffect(next) == before && cmd == nil {
			t.Errorf("listed key %q (file view %v) has no effect", tc.key, tc.file)
		}
		k := tc.key
		if k == "pgdown" {
			k = "pgdn"
		}
		if !helpListsKey(lines, k) {
			t.Errorf("key %q is handled but not listed", tc.key)
		}
	}
	for _, k := range []string{"r", "ctrl+l"} {
		if !helpListsKey(lines, k) {
			t.Errorf("redraw key %q not listed", k)
		}
	}
	// Every other key has no effect on the page, in the list or the file view.
	listed := map[string]bool{"down": true, "j": true, "up": true, "k": true, "enter": true, "esc": true,
		"pgup": true, "pgdown": true, "ctrl+u": true, "ctrl+d": true, "q": true, "?": true, "r": true, "ctrl+l": true, "ctrl+c": true, "g": true, "G": true, "s": true, "m": true}
	var keys []string
	for _, r := range "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+-=_[]" {
		keys = append(keys, string(r))
	}
	keys = append(keys, "tab", "shift+tab", "left", "right")
	for _, k := range keys {
		if listed[k] {
			continue
		}
		for _, m := range []Model{listM(t), longFile(t)} {
			before := jobEffect(m)
			next, cmd := m.handleKey(jkeyMsg(k))
			if jobEffect(next) != before || cmd != nil {
				t.Errorf("unlisted key %q has an effect on the job page", k)
			}
		}
	}
	// enter with no files is inert.
	src := baseJobs()
	src.files = nil
	m := openedJob(t, 80, 24, src)
	if next, cmd := m.handleKey(jkeyMsg("enter")); cmd != nil || next.jobView {
		t.Error("enter with no files must be inert")
	}
	if next, _ := m.handleKey(jkeyMsg("?")); !next.help {
		t.Error("? must open help with no files")
	}
}

func jkeyMsg(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	case "ctrl+d":
		return tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}
	case "ctrl+u":
		return tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}
	}
	r := []rune(k)
	return tea.KeyPressMsg{Code: r[0], Text: k}
}

func TestJobPageFooterWidth(t *testing.T) {
	m := openedJob(t, 80, 24, baseJobs())
	for _, view := range []bool{false, true} {
		m.jobView = view
		f := m.footer()
		if ansi.StringWidth(f) > 80 || !strings.Contains(f, "? all keys") {
			t.Errorf("footer %q", f)
		}
	}
	m.confirmQuit = true
	if m.footer() != "quit? y/n" {
		t.Errorf("confirm footer %q", m.footer())
	}
}

func TestJobPageHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := openedJob(t, sz[0], sz[1], baseJobs())
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := ansi.Strip(out) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("job-help-%dx%d.golden", sz[0], sz[1]))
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
			t.Errorf("help differs from %s:\n%s", p, got)
		}
	}
}

func TestDetailHelpGroups(t *testing.T) {
	var titles []string
	for _, s := range helpFor(viewDetail) {
		if s.Title != "" {
			titles = append(titles, s.Title)
		}
	}
	if got := strings.Join(titles, ","); got != "Move,Look,Change the issue (asks y/N),Other" {
		t.Errorf("groups = %s", got)
	}
	lines := helpLines(viewDetail)
	for _, k := range []string{"n", "R", "w", "p", "1-6", "tab", "+/-", "[", "]"} {
		if helpListsKey(lines, k) {
			t.Errorf("detail help lists %q, which does nothing here", k)
		}
	}
}

// detailKeyModel is an issue page with jobs, blocked issues, a failed issue,
// controls on and an open recorder.
func detailKeyModel(opened *int) Model {
	m := detailModel(80, 24, 1)
	oi := &m.snap.Open[0]
	oi.Labels = append(oi.Labels, "ard:executor:failed")
	oi.Body = strings.Repeat("a long line of the description\n", 200)
	oi.Timeline = append(oi.Timeline, oi.Timeline[0], oi.Timeline[0])
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m.jobs = baseJobs()
	m.open = func(string) error { *opened++; return nil }
	return m
}

func detailEffect(m Model, opened int) string {
	return fmt.Sprint(m.detail, m.detailIssue, m.detailJob, m.detailScroll, m.jobPage, m.confirmHold != nil,
		m.confirmQuit, m.help, m.cfgScreen, m.toast, m.status, m.view, m.confirmApprove != nil, m.confirmRunNow != nil, opened, m.detailFocus)
}

func TestDetailKeyConsistency(t *testing.T) {
	lines := helpLines(viewDetail)
	// Help name of each key a user can press, by key string.
	helpName := map[string]string{"pgdown": "pgdn"}
	keys := []string{"tab", "shift+tab", "left", "right", "down", "up", "pgdown", "pgup", "ctrl+d", "ctrl+u",
		"enter", "esc", "ctrl+l", "ctrl+c"}
	for _, r := range "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+-=_[]/?" {
		keys = append(keys, string(r))
	}
	for _, k := range keys {
		name := k
		if n, ok := helpName[k]; ok {
			name = n
		}
		listed := helpListsKey(lines, name)
		var opened int
		m := detailKeyModel(&opened)
		m.detailJob, m.detailScroll = 1, 10 // so every direction can move
		if k == "left" {
			m.detailFocus = focusRelated // so the focus can move
		}
		before := detailEffect(m, opened)
		next, cmd := m.handleKey(jkeyMsg(k))
		effect := detailEffect(next, opened) != before || cmd != nil
		if listed && !effect {
			t.Errorf("listed key %q has no effect on the issue page", k)
		}
		if !listed && effect {
			t.Errorf("key %q is handled on the issue page but not listed", k)
		}
	}
	// Edge cases: enter with no jobs source and j/k with no blocked issue are inert.
	var opened int
	m := detailKeyModel(&opened)
	m.jobs = nil
	if _, cmd := m.handleKey(jkeyMsg("enter")); cmd != nil {
		t.Error("enter without a job source must be inert")
	}
	m = detailKeyModel(&opened)
	m.snap.Open = m.snap.Open[:1]
	m.snap.Open[0].Block = nil
	if next, _ := m.handleKey(jkeyMsg("j")); next.detailIssue != 1 {
		t.Error("j with no blocked issue must be inert")
	}
	// t on an issue that has not failed toasts and opens no prompt.
	m = detailKeyModel(&opened)
	m.detailIssue = 2
	next, _ := m.handleKey(jkeyMsg("t"))
	if next.confirmHold != nil || next.toast == "" {
		t.Error("t on a non-failed issue must only toast")
	}
	// Without controls h, H and t do nothing.
	m = detailKeyModel(&opened)
	m.hold = nil
	for _, k := range []string{"h", "H", "t"} {
		if next, _ := m.handleKey(jkeyMsg(k)); detailEffect(next, opened) != detailEffect(m, opened) {
			t.Errorf("%q without controls must be inert", k)
		}
	}
}

func TestDetailFooterWidths(t *testing.T) {
	for _, w := range []int{80, 120, 160} {
		for _, hold := range []bool{false, true} {
			m := detailModel(w, 24, 1)
			if hold {
				m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
			}
			f := m.footer()
			if ansi.StringWidth(f) > w || !strings.Contains(f, "? all keys") {
				t.Errorf("w=%d hold=%v footer %q", w, hold, f)
			}
			if hold != strings.Contains(f, "H hold") {
				t.Errorf("hold=%v footer %q", hold, f)
			}
		}
	}
	m := detailModel(80, 24, 1)
	m.confirmQuit = true
	if m.footer() != "quit? y/n" {
		t.Errorf("quit footer %q", m.footer())
	}
	m.confirmQuit = false
	m.confirmHold = &holdPrompt{Issue: 1}
	if m.footer() != "y confirm  any other key cancels" {
		t.Errorf("hold footer %q", m.footer())
	}
}

func TestDetailHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := detailModel(sz[0], sz[1], 1)
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := ansi.Strip(out) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("detail-help-%dx%d.golden", sz[0], sz[1]))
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
			t.Errorf("help differs from %s:\n%s", p, got)
		}
	}
}
