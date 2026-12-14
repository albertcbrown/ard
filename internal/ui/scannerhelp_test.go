package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestScannerHelpGroups(t *testing.T) {
	var titles []string
	for _, s := range scannerHelp() {
		if s.Title != "" {
			titles = append(titles, s.Title)
		}
	}
	if got := strings.Join(titles, ","); got != "Move,Look,Run,Other" {
		t.Errorf("groups %q", got)
	}
	for _, s := range scannerHelp() {
		if s.Title == "Other" || s.Title == "Run" {
			continue // the note under Other says which keys do nothing
		}
		for _, r := range s.Rows {
			for _, k := range []string{"  n ", "  a ", "  h ", "  H ", "  t ", "1-6", "[ / ]", "  w ", "  R "} {
				if strings.Contains(r, k) {
					t.Errorf("row %q lists %q", r, k)
				}
			}
		}
	}
}

func scEffect(m Model) string {
	return fmt.Sprint(m.scSel, m.scLog, m.scVP, m.scPage, m.confirmQuit, m.help, m.view, m.cfgScreen, m.status, m.toast)
}

// scListModel is the page on its run list; scLogModel has a log longer than the screen open.
func scListModel(t *testing.T) Model { return openedScanner(t, baseScanners()) }

func scLogModel(t *testing.T) Model {
	m := scListModel(t)
	m.scLog = true
	for i := 0; i < 200; i++ {
		m.scLogText = append(m.scLogText, fmt.Sprint("log line ", i))
	}
	m.scVP = logViewport{off: true, set: true, seq: 51}
	return m
}

func TestScannerKeyConsistency(t *testing.T) {
	lines := helpLinesFor(scListModel(t))
	text := strings.Join(lines, "\n")
	type try struct {
		key   string
		setup func(*testing.T) Model
	}
	list := scListModel
	mid := func(t *testing.T) Model { m := scListModel(t); m.scSel, m.scSelKey = 1, "J1"; return m }
	tries := []try{
		{"j", list}, {"down", list}, {"k", mid}, {"up", mid}, {"enter", list}, {"esc", list}, {"esc", scLogModel},
		{"pgdown", scLogModel}, {"pgup", scLogModel}, {"ctrl+d", scLogModel}, {"ctrl+u", scLogModel},
		{"?", list}, {"q", list}, {"r", list}, {"ctrl+l", list}, {"ctrl+c", list},
	}
	for _, tr := range tries {
		m := tr.setup(t)
		before := scEffect(m)
		n, cmd := mdPress(m, tr.key)
		if scEffect(n) == before && cmd == nil {
			t.Errorf("key %q is listed but has no effect on the scanner page", tr.key)
		}
	}
	for _, k := range []string{"j/k", "down/up", "pgup/pgdn", "ctrl+u/ctrl+d", "enter", "esc", "r", "ctrl+l", "q", "ctrl+c", "?"} {
		if !strings.Contains(text, k) {
			t.Errorf("help does not list %q", k)
		}
	}
	listed := func(k string) bool {
		switch k {
		case "pgdown":
			return strings.Contains(text, "pgdn")
		case "ctrl+d", "ctrl+u":
			return strings.Contains(text, "ctrl+u/ctrl+d")
		case "down", "up":
			return strings.Contains(text, "down/up")
		}
		return helpListsKey(lines, k)
	}
	var keys []string
	for c := rune('!'); c <= '~'; c++ {
		keys = append(keys, string(c))
	}
	keys = append(keys, "tab", "shift+tab", "enter", "esc", "left", "right", "up", "down", "pgup", "pgdown", "end", "ctrl+d", "ctrl+u", "ctrl+l")
	for _, k := range keys {
		for _, setup := range []func(*testing.T) Model{scListModel, scLogModel} {
			m := setup(t)
			before := scEffect(m)
			n, cmd := mdPress(m, k)
			if (scEffect(n) != before || cmd != nil) && !listed(k) {
				t.Errorf("key %q works on the scanner page but is not in the help", k)
			}
		}
	}
	// enter needs a run.
	m := scListModel(t)
	m.scRuns = nil
	if n, cmd := mdPress(m, "enter"); n.scLog || cmd != nil {
		t.Error("enter opened a log with no runs")
	}
}

func TestScannerFooterWidths(t *testing.T) {
	for _, w := range []int{80, 120} {
		for _, log := range []bool{false, true} {
			m := scListModel(t)
			m.width, m.scLog = w, log
			f := m.footer()
			if ansi.StringWidth(f) > 80 || !strings.Contains(f, "? all keys") {
				t.Errorf("footer %q", f)
			}
			m.confirmQuit = true
			if m.footer() != "quit? y/n" {
				t.Errorf("confirm footer %q", m.footer())
			}
		}
	}
}

func TestScannerHelpGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}} {
		m := scListModel(t)
		m.width, m.height = sz[0], sz[1]
		m.help = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		got := helpAboveGlossary(ansi.Strip(out)) + "\n"
		p := filepath.Join("testdata", fmt.Sprintf("scanner-help-%dx%d.golden", sz[0], sz[1]))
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

func TestScannerHelpReturnsToPage(t *testing.T) {
	m, _ := mdPress(scListModel(t), "?")
	if !m.help {
		t.Fatal("? did not open help")
	}
	m, _ = mdPress(m, "esc")
	if m.help || !m.scPage {
		t.Error("esc did not return to the scanner page")
	}
}
