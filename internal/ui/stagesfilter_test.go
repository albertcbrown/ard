package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func card(n int, title string, ls ...string) stageCard {
	return stageCard{Issue: n, Title: title, Labels: ls, Known: true, Progress: -1}
}

func colsOf(cs ...stageCard) [stageCount]stageCol {
	var cols [stageCount]stageCol
	cols[stWork].Cards = cs
	return cols
}

func issues(cols [stageCount]stageCol) []int {
	var out []int
	for _, c := range cols {
		for _, cd := range c.Cards {
			out = append(out, cd.Issue)
		}
	}
	return out
}

func TestFilterCards(t *testing.T) {
	slot := stageCard{Mark: '~', Title: "slot", Progress: -1}
	run := card(5, "running", "ard:worker:engineer", "ard:worker:engineer:running")
	run.Running = true
	cs := []stageCard{
		slot,
		card(1, "plain", "bug"),
		card(2, "pending", "ard:pending"),
		card(3, "request", "ard:worker:engineer"),
		card(4, "held", "ard:worker:engineer", "ard:hold"),
		run,
		{Issue: 6, Title: "done today", Mark: '+', Progress: -1}, // not in the cache
	}
	for _, c := range []struct {
		f       stageFilter
		approve bool
		want    []int
	}{
		{fltArd, false, []int{0, 2, 3, 4, 5, 6}},
		{fltWorkable, false, []int{0, 2, 3, 5}},
		{fltWorkable, true, []int{0, 2, 5}},
		{fltOpen, false, []int{0, 1, 2, 3, 4, 5, 6}},
		{fltAll, false, []int{0, 1, 2, 3, 4, 5, 6}},
	} {
		got := issues(filterCards(colsOf(cs...), c.f, "", c.approve))
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%v approve=%v: got %v want %v", c.f, c.approve, got, c.want)
		}
	}
}

func TestFilterCycle(t *testing.T) {
	f := fltArd
	var seen []string
	for i := 0; i < 4; i++ {
		seen = append(seen, f.String())
		f = f.next()
	}
	if strings.Join(seen, ",") != "ard,workable,open,all" || f != fltArd {
		t.Fatalf("cycle: %v %v", seen, f)
	}
	if fltArd.prev() != fltAll {
		t.Fatal("prev does not wrap")
	}
}

func TestMatchCard(t *testing.T) {
	for _, c := range []struct {
		n     int
		title string
		q     string
		want  bool
	}{
		{660, "x", "#66", true},
		{66, "x", "#66", true},
		{660, "x", "66", true},
		{166, "x", "66", false},
		{1, "flaky lock test", "FLAKY", true},
		{1, "flaky lock test", "lock t", true},
		{1, "flaky", "nope", false},
		{1, "\x1b[31mred\x1b[0m title", "red title", true},
		{1, "\x1b[31mred", "31m", false},
		{1, "anything", "", true},
		{1, "anything", "#", true},
		{0, "held by merger", "merger", true},
	} {
		if got := matchCard(stageCard{Issue: c.n, Title: c.title}, c.q); got != c.want {
			t.Errorf("%d %q %q: got %v", c.n, c.title, c.q, got)
		}
	}
}

func typeKeys(m Model, keys ...string) Model {
	for _, k := range keys {
		var msg tea.KeyPressMsg
		switch k {
		case "enter":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "esc":
			msg = tea.KeyPressMsg{Code: tea.KeyEscape}
		case "backspace":
			msg = tea.KeyPressMsg{Code: tea.KeyBackspace}
		default:
			r := []rune(k)[0]
			msg = tea.KeyPressMsg{Code: r, Text: k}
		}
		m, _ = m.handleKey(msg)
	}
	return m
}

func TestSearchKeys(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	called := false
	m.hold = func(int, string, bool) (string, error) { called = true; return "", nil }
	m = typeKeys(m, "/", "h", "H", "a", "q", "2", "o", "r")
	if !m.searching || m.search != "hHaq2or" || called || m.confirmHold != nil || m.confirmQuit || m.confirmApprove != nil || m.view != 2 {
		t.Fatalf("typing acted: %+v", m.search)
	}
	m = typeKeys(m, "backspace")
	if m.search != "hHaq2o" {
		t.Fatalf("backspace: %q", m.search)
	}
	m = typeKeys(m, "enter")
	if m.searching || m.search != "hHaq2o" || m.cardWhy {
		t.Fatalf("enter: searching=%v %q", m.searching, m.search)
	}
	m = typeKeys(m, "esc")
	if m.search != "" {
		t.Fatalf("esc did not clear: %q", m.search)
	}
	m = typeKeys(m, "/", "f", "l", "a", "k", "y", "esc")
	if m.searching || m.search != "" {
		t.Fatal("esc in the line must clear and close")
	}
}

func TestFilterKeysAndSelection(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	m = typeKeys(m, "f")
	if m.filter != fltWorkable {
		t.Fatalf("f: %v", m.filter)
	}
	m = typeKeys(m, "F", "F")
	if m.filter != fltAll {
		t.Fatalf("F wraps: %v", m.filter)
	}
	// a query that leaves only the Done column moves the selection there
	m = typeKeys(m, "f", "/", "d", "o", "c", "s", ":", "enter")
	if cols := m.stageCols(); len(cols[m.stage].Cards) == 0 || m.stage != stDone {
		t.Fatalf("selection invalid: stage %d %v", m.stage, issues(cols))
	}
	m = typeKeys(m, "/", "z", "z", "z", "enter")
	_ = Render(m) // an empty board still draws
}

func TestStagesHeader(t *testing.T) {
	m := stagesModel(120, 40, busyStages())
	m.filter, m.search = fltWorkable, "flaky"
	if got := ansi.Strip(frameTop(m, 120)[0]); !strings.Contains(got, "[2 Issues · workable · /flaky ") {
		t.Fatalf("header: %q", got)
	}
	m.filter, m.search = fltArd, "flaky"
	if got := ansi.Strip(frameTop(m, 120)[0]); !strings.Contains(got, "[2 Issues · ard · /flaky 1]") {
		t.Fatalf("count: %q", got)
	}
	got := ansi.Strip(frameTop(m, 40)[0])
	if !strings.Contains(got, "[2 Issues · ard]") || strings.Contains(got, "/flaky") {
		t.Fatalf("narrow header: %q", got)
	}
}

func TestStagesFilterGoldens(t *testing.T) {
	for _, c := range []struct {
		name string
		w, h int
		set  func(*Model)
	}{
		{"stages-120x40-busy-workable", 120, 40, func(m *Model) { m.filter = fltWorkable }},
		{"stages-80x24-busy-search", 80, 24, func(m *Model) { m.search, m.searching = "flaky", true }},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := busyStages()
			s.Open = append(s.Open,
				snapshot.OpenIssue{Number: 659, Title: "flaky lock test -race", Labels: []string{"ard:worker:engineer"}},
				snapshot.OpenIssue{Number: 660, Title: "committer: push retry", Labels: []string{"ard:worker:engineer", "ard:hold"}})
			m := stagesModel(c.w, c.h, s)
			c.set(&m)
			m.reselect()
			out := Render(m)
			checkFrame(t, out, c.w, c.h)
			got := ansi.Strip(out) + "\n"
			p := filepath.Join("testdata", c.name+".golden")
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
}
