package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func fp(v float64) *float64 { return &v }

func listFixture() snapshot.Snapshot {
	t0 := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	return snapshot.Snapshot{TakenAt: t0, OpenAsOf: t0, IssuesLoaded: true, MirrorInterval: 30 * time.Second, IssueList: []snapshot.ListedIssue{
		{Number: 10, Title: "Add the Widget", Body: "uses a.*b and (parens)", Labels: []string{"bug", "ard:pending"}, Assignees: []string{"alice"}, Status: "pending", UpdatedAt: t0.Add(-1 * time.Hour)},
		{Number: 20, Title: "Fix crash", Body: "stack trace in the WIDGET code", Labels: []string{"ard:needs-human", "bug"}, Status: "needs-you", CostUSD: fp(1.5), UpdatedAt: t0.Add(-3 * time.Hour)},
		{Number: 30, Title: "Docs", Labels: []string{"docs"}, Assignees: []string{"bob", "carol"}, Status: "running", CostUSD: fp(12.25), UpdatedAt: t0.Add(-2 * time.Hour)},
		{Number: 40, Title: "Zeta cleanup", Status: "-", UpdatedAt: t0.Add(-5 * time.Hour)},
		{Number: 50, Title: "Old feature", Status: "done", CostUSD: fp(0.5), Closed: true, UpdatedAt: t0.Add(-4 * time.Hour)},
		{Number: 60, Title: "Rejected idea", Status: "closed", Closed: true, UpdatedAt: t0.Add(-6 * time.Hour)},
		{Number: 70, Title: "Broken job", Labels: []string{"ard:executor:failed"}, Status: "failed", CostUSD: fp(3), UpdatedAt: t0.Add(-7 * time.Hour)},
	}}
}

func listModel(w, h int) Model {
	m := model(w, h, listFixture())
	m.view = 6
	return m
}

func nums(rows []snapshot.ListedIssue) string {
	var s []string
	for _, r := range rows {
		s = append(s, fmt.Sprint(r.Number))
	}
	return strings.Join(s, " ")
}

func TestIssueListFilter(t *testing.T) {
	s := listFixture()
	for _, tc := range []struct {
		name string
		st   ilState
		want string
	}{
		{"open default", ilState{}, "70 40 30 20 10"},
		{"closed", ilState{state: ilClosed}, "60 50"},
		{"all", ilState{state: ilAll}, "70 60 50 40 30 20 10"},
		{"status", ilState{statuses: map[string]bool{"running": true, "failed": true}}, "70 30"},
		{"status closed state", ilState{state: ilAll, statuses: map[string]bool{"done": true}}, "50"},
		{"label", ilState{label: "bug"}, "20 10"},
		{"label ard", ilState{label: "ard:needs-human"}, "20"},
		{"label and status", ilState{label: "bug", statuses: map[string]bool{"pending": true}}, "10"},
		{"label and status disjoint", ilState{label: "docs", statuses: map[string]bool{"pending": true}}, ""},
		{"all combined", ilState{state: ilAll, label: "bug", search: "widget", statuses: map[string]bool{"needs-you": true}}, "20"},
	} {
		if got := nums(issueRows(s, tc.st)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestIssueListSearch(t *testing.T) {
	s := listFixture()
	for _, tc := range []struct{ q, want string }{
		{"widget", "20 10"}, // title (10) or body (20), any case
		{"WIDGET", "20 10"},
		{"stack trace", "20"}, // body only
		{"crash", "20"},       // title only
		{"a.*b", "10"},        // plain text, not a regex
		{"(", "10"},
		{"[", ""},
		{"nomatch", ""},
	} {
		if got := nums(issueRows(s, ilState{search: tc.q})); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.q, got, tc.want)
		}
	}
	// the body is matched but never drawn
	m := listModel(160, 40)
	if strings.Contains(ansi.Strip(Render(m)), "stack trace") {
		t.Error("body text is drawn")
	}
}

func TestIssueListSort(t *testing.T) {
	s := listFixture()
	for _, tc := range []struct {
		sort int
		asc  bool
		want string
	}{
		{ilByNumber, false, "70 60 50 40 30 20 10"},
		{ilByNumber, true, "10 20 30 40 50 60 70"},
		{ilByTitle, true, "10 70 30 20 50 60 40"},
		{ilByTitle, false, "40 60 50 20 30 70 10"},
		{ilByStatus, true, "30 20 70 10 50 60 40"},
		{ilByStatus, false, "40 60 50 10 70 20 30"},
		{ilByCost, false, "30 70 20 50 60 40 10"}, // no cost last
		{ilByCost, true, "50 20 70 30 60 40 10"},
		{ilByUpdated, false, "10 30 20 50 40 60 70"},
		{ilByUpdated, true, "70 60 40 50 20 30 10"},
	} {
		got := nums(issueRows(s, ilState{state: ilAll, sort: tc.sort, asc: tc.asc}))
		if got != tc.want {
			t.Errorf("sort %d asc=%v: got %q, want %q", tc.sort, tc.asc, got, tc.want)
		}
	}
}

func TestIssueListColumns(t *testing.T) {
	for _, tc := range []struct {
		w            int
		labels, asgn bool
	}{{80, false, false}, {89, false, false}, {90, true, false}, {99, true, false}, {100, true, true}, {120, true, true}, {160, true, true}, {200, true, true}} {
		m := listModel(tc.w, 24)
		out := Render(m)
		checkFrame(t, out, tc.w, 24)
		plain := ansi.Strip(out)
		hdr := strings.Split(plain, "\n")[3] // two header rows, view title, column header
		for _, c := range []struct {
			name string
			want bool
		}{{"Title", true}, {"Status", true}, {"Cost", true}, {"Labels", tc.labels}, {"Assignee", tc.asgn}} {
			if strings.Contains(hdr, c.name) != c.want {
				t.Errorf("w=%d: column %s present=%v, want %v\n%s", tc.w, c.name, !c.want, c.want, hdr)
			}
		}
		if !strings.Contains(hdr, "# ↓") {
			t.Errorf("w=%d: sort arrow missing: %q", tc.w, hdr)
		}
	}
	m := listModel(160, 24)
	m.il.sort = ilByCost
	if hdr := strings.Split(ansi.Strip(Render(m)), "\n")[3]; !strings.Contains(hdr, "Cost ↓") {
		t.Errorf("cost arrow: %q", hdr)
	}
	m.il.asc, m.ascii = true, true
	if hdr := strings.Split(ansi.Strip(Render(m)), "\n")[3]; !strings.Contains(hdr, "Cost ^") {
		t.Errorf("ascii arrow: %q", hdr)
	}
}

func TestIssueListCells(t *testing.T) {
	out := ansi.Strip(Render(listModel(120, 24)))
	for _, want := range []string{"#30", "bob, carol", "needs-human,bug", "$12.25", "running"} {
		if !strings.Contains(out, want) && want != "needs-human,bug" {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "bug,needs-human") { // plain first, ard: stripped
		t.Errorf("labels not joined plain-first with the ard: prefix stripped:\n%s", out)
	}
	if strings.Contains(out, "ard:needs-human") {
		t.Error("ard: prefix not stripped")
	}
}

func TestIssueListEnterEsc(t *testing.T) {
	m := listModel(120, 30)
	m, _ = press(m, "j")
	m, _ = press(m, "j")
	if m.ilSelected() != 30 {
		t.Fatalf("selected %d", m.ilSelected())
	}
	m, _ = press(m, "enter")
	if !m.detail || m.detailIssue != 30 {
		t.Fatalf("detail %v #%d", m.detail, m.detailIssue)
	}
	// the list reorders while the detail is open
	m.il.asc = true
	m, _ = press(m, "esc")
	if m.detail || m.view != 6 || m.ilSelected() != 30 {
		t.Errorf("back: detail=%v view=%d selected=%d", m.detail, m.view, m.ilSelected())
	}
}

func TestIssueListKeys(t *testing.T) {
	m := model(120, 30, listFixture())
	m, _ = press(m, "6")
	if m.view != 6 {
		t.Fatal("6 did not open the list")
	}
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.view != 1 {
		t.Errorf("tab from 6: view %d", m.view)
	}
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if m.view != 6 {
		t.Errorf("shift+tab from 1: view %d", m.view)
	}
	// / on view 2 jumps to view 6 with the search line open
	m.view = 2
	m, _ = press(m, "/")
	if m.view != 6 || !m.il.searching {
		t.Fatalf("/ on view 2: view %d searching %v", m.view, m.il.searching)
	}
	// search mode swallows q and digits and r
	for _, k := range []string{"q", "5", "r", "W"} {
		m, _ = press(m, k)
	}
	if m.il.search != "q5rW" || m.confirmQuit || m.view != 6 {
		t.Errorf("search %q quit=%v view=%d", m.il.search, m.confirmQuit, m.view)
	}
	m, _ = press2(m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.il.search != "q5r" {
		t.Errorf("backspace: %q", m.il.search)
	}
	m, _ = press(m, "enter")
	if m.il.searching || m.il.search != "q5r" {
		t.Errorf("enter keeps: searching=%v %q", m.il.searching, m.il.search)
	}
	m, _ = press(m, "esc")
	if m.il.search != "" {
		t.Errorf("esc clears: %q", m.il.search)
	}
	m, _ = press(m, "/")
	m, _ = press(m, "x")
	m, _ = press(m, "esc")
	if m.il.searching || m.il.search != "" {
		t.Errorf("esc in search: %v %q", m.il.searching, m.il.search)
	}
	// f / F cycle open -> closed -> all
	for _, want := range []int{ilClosed, ilAll, ilOpen} {
		m, _ = press(m, "f")
		if m.il.state != want {
			t.Errorf("f: state %d, want %d", m.il.state, want)
		}
	}
	m, _ = press(m, "F")
	if m.il.state != ilAll {
		t.Errorf("F: state %d", m.il.state)
	}
	// s cycles the sort column, S reverses
	m, _ = press(m, "s")
	m, _ = press(m, "S")
	if m.il.sort != ilByTitle || !m.il.asc {
		t.Errorf("s/S: sort %d asc %v", m.il.sort, m.il.asc)
	}
	// the filter bar sets a status and a label
	m, _ = press(m, "l")
	m, _ = press(m, "enter") // running
	for i := 0; i < 9; i++ {
		m, _ = press(m, "j")
	}
	m, _ = press(m, "enter") // first label
	if !m.il.statuses["running"] || m.il.label != "ard:executor:failed" {
		t.Errorf("filter bar: %v %q", m.il.statuses, m.il.label)
	}
	m, _ = press(m, "q") // closes the bar, does not quit
	if m.il.bar || m.confirmQuit {
		t.Error("q in the filter bar")
	}
}

func TestIssueListReload(t *testing.T) {
	for view, want := range map[int]bool{2: true, 6: true, 3: false} {
		var calls []string
		m := model(120, 30, listFixture()).WithRunNow(func(kind, name string) (string, error) {
			calls = append(calls, kind+":"+name)
			return "ok", nil
		})
		m.view = view
		_, cmd := press(m, "R")
		if cmd != nil {
			cmd()
		}
		if got := len(calls) == 1 && calls[0] == "loop:mirror"; got != want {
			t.Errorf("view %d: calls %v, want reload %v", view, calls, want)
		}
	}
}

func TestIssueListHoldActsOnRow(t *testing.T) {
	m := model(120, 30, listFixture()).WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m.view = 6
	m, _ = press(m, "H")
	if m.confirmHold == nil || m.confirmHold.Issue != 70 {
		t.Fatalf("hold prompt: %+v", m.confirmHold)
	}
	m, _ = press(m, "n")
	m.il.state = ilClosed
	m, _ = press(m, "H")
	if m.confirmHold != nil {
		t.Error("hold prompt on a closed issue")
	}
}

func TestIssueListClean(t *testing.T) {
	s := listFixture()
	s.IssueList[0].Title = "Evil\x1b[31m title\x07\x00"
	s.IssueList[0].Labels = []string{"la\x1b]0;x\x07bel"}
	s.IssueList[0].Assignees = []string{"a\x1b[2Jb"}
	s.IssueList[0].Body = "hid\x1b[31mden\x00 word"
	m := listModel(160, 30)
	out := Render(m)
	if strings.ContainsAny(strings.ReplaceAll(strings.ReplaceAll(out, "\x1b[", ""), "\x1b]", ""), "\x07\x00") || strings.Contains(out, "\x1b[2J") || strings.Contains(out, "\x1b]0") {
		t.Errorf("control sequences drawn: %q", out)
	}
	if got := nums(issueRows(s, ilState{search: "hidden word"})); got != "10" {
		t.Errorf("body not cleaned before matching: %q", got)
	}
}

func TestIssueListEdges(t *testing.T) {
	m := model(80, 24, snapshot.Snapshot{})
	m.view = 6
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "no issues yet") {
		t.Errorf("empty:\n%s", out)
	}
	m = listModel(80, 24)
	m.il.search = "nomatch"
	if out := ansi.Strip(Render(m)); !strings.Contains(out, "no issues match") {
		t.Errorf("no match:\n%s", out)
	}
	// selection is clamped after the list shrinks
	m = listModel(80, 24)
	m.il.sel = 99
	m.snap.IssueList = m.snap.IssueList[:2]
	checkFrame(t, Render(m), 80, 24)
	m.ilClamp()
	if m.il.sel != 1 {
		t.Errorf("clamp: %d", m.il.sel)
	}
	// many issues, a long title and the tiniest width
	big := listFixture()
	for i := 0; i < 400; i++ {
		big.IssueList = append(big.IssueList, snapshot.ListedIssue{Number: 100 + i, Title: strings.Repeat("日本語", 80), Status: "pending", Closed: i%2 == 0,
			Labels: []string{strings.Repeat("l", 60)}, Assignees: []string{strings.Repeat("u", 60)}})
	}
	for _, w := range []int{80, 100, 200} {
		m = model(w, 24, big)
		m.view, m.il.state, m.il.sel = 6, ilAll, 250
		checkFrame(t, Render(m), w, 24)
	}
}

func TestIssueListGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}, {200, 60}} {
		name := fmt.Sprintf("issuelist-%dx%d", sz[0], sz[1])
		t.Run(name, func(t *testing.T) {
			m := listModel(sz[0], sz[1])
			m.il.state = ilAll
			out := Render(m)
			checkFrame(t, out, sz[0], sz[1])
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
}
