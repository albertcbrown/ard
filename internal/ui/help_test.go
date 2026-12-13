package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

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

func TestHelpOtherViewsUnchanged(t *testing.T) {
	for _, v := range []int{3, 4, 5} {
		if got, want := strings.Join(helpLines(v), "\n"), strings.Join(helpText, "\n"); got != want {
			t.Errorf("view %d help changed", v)
		}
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
	if m.toast != "could not open the browser: no opener" {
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
	for _, k := range []string{"left/right", "j/k", "enter", "esc", "o", "h", "H", "t", "a", "n", "1-5", "tab/shift+tab", "c", "p", "+/-", "r", "q", "ctrl+c", "?"} {
		if !strings.Contains(strings.Join(lines, "\n"), k) {
			t.Errorf("help does not list %q", k)
		}
	}
	// Every single-character key with an effect, in any box and on any
	// selection, is listed. =, _ are aliases of + and -, as in view 2.
	aliases := map[string]bool{"=": true, "_": true}
	for c := rune('!'); c <= '~'; c++ {
		k := string(c)
		if c >= '1' && c <= '5' || aliases[k] {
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
