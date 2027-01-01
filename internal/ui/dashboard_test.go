package ui

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func blk(code, text, clear string) *snapshot.BlockReason {
	return &snapshot.BlockReason{Code: code, Text: text, Clear: clear}
}

func dashIdle() snapshot.Snapshot {
	t0 := time.Date(2026, 12, 9, 2, 28, 4, 0, time.UTC)
	c := func(v float64) *float64 { return &v }
	s := snapshot.Snapshot{
		TakenAt: t0,
		Pool:    snapshot.PoolView{Max: 3},
		Idle:    snapshot.Idle{Code: snapshot.IdleNothing, Text: "no issue is approved"},
		Ticks: []snapshot.TickView{
			{Loop: "triage", End: t0.Add(-68 * time.Second), NextAt: t0.Add(52 * time.Second)},
			{Loop: "merger", End: t0.Add(-57 * time.Second), NextAt: t0.Add(63 * time.Second)},
			{Loop: "workers", End: t0.Add(-95 * time.Second), NextAt: t0.Add(85 * time.Second)},
			{Loop: "scanners", End: t0.Add(-100 * time.Second), NextAt: t0.Add(-2 * time.Second)},
		},
		Limits: snapshot.LimitsView{Windows: []snapshot.WindowView{
			{Window: "five_hour", Utilization: 0.09, Status: "allowed", ResetsAt: t0.Add(-time.Hour)},
			{Window: "seven_day", Utilization: 0.11, Status: "allowed", ResetsAt: t0.Add(8 * time.Hour)},
		}},
		Spend:  snapshot.SpendView{RepoUSD: 1.03, RepoCap: 50, Today: snapshot.SpendPeriod{USD: 1.03, Any: true}, Session: snapshot.SpendPeriod{USD: 1.03, Any: true}, Last24h: snapshot.SpendPeriod{USD: 4.10, Any: true}, Last7d: snapshot.SpendPeriod{USD: 18.20, Any: true}, Last30d: snapshot.SpendPeriod{USD: 61.75, Any: true}},
		Events: []snapshot.Event{{Time: t0.Add(-71 * time.Second), Level: slog.LevelWarn, Msg: "executor.host_untrusted", Attrs: "eng-review can read a key file"}, {Time: t0.Add(-54 * time.Second), Level: slog.LevelInfo, Msg: "approvals", Attrs: "3 issues await ard:approved"}},
		Open: []snapshot.OpenIssue{
			{Number: 56, Title: "kimi agent adapter", Labels: []string{"ard:needs-human"}, Block: blk(snapshot.BlockNeedsHuman, "diff guard hold: the worker diff writes deploy/chart/values.yaml", "land the deploy/ change in your own PR")},
			{Number: 659, Title: "flaky lock test under -race", Labels: []string{"ard:worker:engineer"}, Block: blk(snapshot.BlockNotApproved, "no ard:approved label", "add ard:approved")},
			{Number: 643, Title: "lint: errcheck in internal/limits", Labels: []string{"ard:review:eng-review"}, Block: blk(snapshot.BlockChecksPending, "checks pending", "wait for CI")},
			{Number: 538, Title: "docs: findings in github/query", Labels: []string{"ard:approved"}},
			{Number: 601, Title: "unlabelled issue"},
		},
		Issues: []snapshot.IssueView{{Issue: 56, CostUSD: c(4)}, {Issue: 659, CostUSD: c(0.22)}, {Issue: 538, CostUSD: c(0.43)}},
	}
	return s
}

func dashBusy() snapshot.Snapshot {
	s := dashIdle()
	f := 0.41
	s.Idle = snapshot.Idle{}
	s.Pool.Used = 2
	s.Running = []snapshot.RunningJob{
		{JobID: "a", Issue: 659, Stage: "worker", Role: "engineer", Elapsed: 4 * time.Minute, LiveCostUSD: &f, ETA: snapshot.ETA{At: s.TakenAt.Add(5 * time.Minute), Known: true}},
		{JobID: "b", Issue: 643, Stage: "review", Role: "eng-review", Elapsed: 90 * time.Second},
	}
	s.Queued = []snapshot.QueuedETAView{{Class: "worker", Role: "engineer", Count: 2}}
	sp := func(usd float64) snapshot.SpendPeriod { return snapshot.SpendPeriod{USD: usd, Any: true} }
	s.SessionFrom = s.TakenAt.Add(-time.Hour)
	s.Spend.Roles = []snapshot.RoleSpend{
		{Stage: "worker", Role: "engineer", Session: sp(0.82), Last24h: sp(2.9), Last7d: sp(12.1), Last30d: sp(40.2)},
		{Stage: "review", Role: "eng-review", Session: sp(0.21), Last24h: sp(1.2), Last7d: sp(6.1), Last30d: sp(21.55)},
		{Stage: "triage", Role: "engineer", Last24h: sp(0), Last7d: sp(0), Last30d: sp(0)},
		{Stage: "scanner", Role: "deps", Last7d: sp(0.4), Last30d: snapshot.SpendPeriod{USD: 1.8, Unpriced: 1, Any: true}},
	}
	s.SessionJobs = []snapshot.RoleJobs{
		{Stage: "review", Role: "eng-review", Done: 3, Failed: 1},
		{Stage: "triage", Role: "engineer", Done: 1},
		{Stage: "worker", Role: "engineer", Done: 3},
	}
	s.Paused = []snapshot.PausedETA{{Kind: snapshot.PausedLimit, Family: "opus", At: s.TakenAt.Add(time.Hour)}}
	s.Open = append(s.Open, snapshot.OpenIssue{Number: 240, Title: "limits: pause/resume notices", Labels: []string{"ard:tests:failed"}, Block: blk(snapshot.BlockTestsFailed, "tests failed", "fix and push")})
	return s
}

func dashModel(w, h int, s snapshot.Snapshot) Model {
	m := model(w, h, s)
	m.view, m.ascii = 1, false
	return m
}

func TestDashboardGolden(t *testing.T) {
	fx := map[string]snapshot.Snapshot{"idle": dashIdle(), "busy": dashBusy()}
	for name, s := range fx {
		for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}, {200, 60}} {
			n := fmt.Sprintf("dashboard-%s-%dx%d", name, sz[0], sz[1])
			t.Run(n, func(t *testing.T) {
				out := Render(dashModel(sz[0], sz[1], s))
				checkFrame(t, out, sz[0], sz[1])
				got := ansi.Strip(out) + "\n"
				p := filepath.Join("testdata", n+".golden")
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
}

func TestDashboardBreakpoints(t *testing.T) {
	for _, c := range []struct {
		w    int
		want string // a title unique to the layout
		not  string
	}{{99, "Next tick", "Jobs · this session"}, {100, "Jobs · this session", ""}, {139, "Jobs · this session", "full log  "}, {140, "full log  ", ""}} {
		out := ansi.Strip(Render(dashModel(c.w, 40, dashBusy())))
		checkFrame(t, out, c.w, 40)
		if !strings.Contains(out, c.want) || (c.not != "" && strings.Contains(out, c.not)) {
			t.Errorf("width %d: layout wrong:\n%s", c.w, out)
		}
	}
	if out := ansi.Strip(Render(dashModel(99, 40, dashBusy()))); strings.Contains(out, "Jobs · this session") {
		t.Error("99 columns must be narrow")
	}
	if out := ansi.Strip(Render(dashModel(139, 40, dashBusy()))); strings.Contains(out, "albertcbrown") {
		t.Error("unexpected")
	}
}

func TestDashboardMarks(t *testing.T) {
	busy := ansi.Strip(Render(dashModel(120, 40, dashBusy())))
	idle := ansi.Strip(Render(dashModel(120, 40, dashIdle())))
	for out, wants := range map[string][]string{
		busy: {"● #659", "running", "! #56", "needs-human", "! #240", "tests-failed", "- #538", "idle"},
		idle: {"? #659", "not-approved", "~ #643", "checks-pending"},
	} {
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in\n%s", want, out)
			}
		}
	}
}

func TestDashboardASCIIFallback(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
		m := dashModel(sz[0], sz[1], dashBusy())
		m.ascii = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		for _, r := range ansi.Strip(out) {
			if r > 0x7e && r != '\n' && r != '·' && r != '…' {
				t.Fatalf("%dx%d: non-ASCII %q", sz[0], sz[1], r)
			}
		}
	}
}

func TestAsciiOnlyLocale(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("LANG", "C")
	if !asciiFromEnv() {
		t.Error("LANG=C must be ASCII")
	}
	t.Setenv("LANG", "en_US.UTF-8")
	if asciiFromEnv() {
		t.Error("UTF-8 must not be ASCII")
	}
}

func TestDashboardKeys(t *testing.T) {
	m := dashModel(120, 40, dashBusy())
	n := len(dashRows(m.snap))
	m, _ = send(m, "k")
	if m.selected != 0 {
		t.Errorf("k at top: %d", m.selected)
	}
	for i := 0; i < n+3; i++ {
		m, _ = send(m, "j")
	}
	if m.selected != n-1 {
		t.Errorf("j clamp: %d, want %d", m.selected, n-1)
	}
	m, _ = send(m, "k")
	if m.selected != n-2 {
		t.Errorf("k: %d", m.selected)
	}
	if m.detail {
		t.Fatal("detail open at start")
	}
	m, _ = press(m, "enter")
	if !m.detail || m.detailIssue != dashRows(m.snap)[n-2].Issue {
		t.Error("enter did not open the selected issue")
	}
	m, _ = press(m, "esc")
	if m.detail || m.selected != n-2 {
		t.Error("esc did not return with the selection")
	}
	m.snap = dashIdle()
	m.move(0)
	if m.selected > len(dashRows(m.snap))-1 {
		t.Error("selection not clamped after refresh")
	}
	e := dashModel(80, 24, snapshot.Snapshot{})
	e, _ = press(e, "enter")
	if e.detail {
		t.Error("enter with no issues must be a no-op")
	}
	checkFrame(t, Render(e), 80, 24)
}

func TestDashboardOpenUsesRows(t *testing.T) {
	var got string
	m := dashModel(120, 40, dashBusy())
	m.open = func(u string) error { got = u; return nil }
	m, _ = send(m, "j")
	m, _ = send(m, "o")
	if want := IssueURL("o/r", dashRows(m.snap)[1].Issue); got != want {
		t.Errorf("opened %q, want %q", got, want)
	}
}

func TestDashboardHostileAndTiny(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}, {18, 8}, {100, 9}, {140, 9}} {
		s := stress(dashBusy())
		long := strings.Repeat("日本語🎉x\x1b[31m", 100)
		for i := range s.Open {
			s.Open[i].Title = long
		}
		checkFrame(t, Render(dashModel(sz[0], sz[1], s)), sz[0], sz[1])
		checkFrame(t, Render(dashModel(sz[0], sz[1], snapshot.Snapshot{})), sz[0], sz[1])
	}
	s := dashBusy()
	s.Pool = snapshot.PoolView{Used: 5, Max: 3}
	checkFrame(t, Render(dashModel(120, 40, s)), 120, 40)
}

func TestTickText(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tv := snapshot.TickView{End: t0, NextAt: t0.Add(time.Minute)}
	if !strings.Contains(tickText(tv, false, t0.Add(2*time.Minute)), "due") {
		t.Error("past due loop must say due")
	}
	if got := tickText(snapshot.TickView{End: t0}, false, t0); got != "now" {
		t.Errorf("zero NextAt: %q", got)
	}
	if got := tickText(tv, false, t0.Add(56*time.Second)); got != "4s" {
		t.Errorf("countdown: %q", got)
	}
	if got := tickText(snapshot.TickView{NextAt: t0.Add(27 * time.Hour)}, false, t0); got != "1d 3h" {
		t.Errorf("countdown uses the shared formatter: %q", got)
	}
	if got := tickText(tv, true, t0); got != "paused" {
		t.Errorf("paused: %q", got)
	}
	tv.Active = true
	if got := tickText(snapshot.TickView{Active: true, Overrun: time.Minute}, false, t0); !strings.Contains(got, "overrun") {
		t.Errorf("overrun: %q", got)
	}
	if got := tickText(tv, false, t0); got != "running" {
		t.Errorf("running: %q", got)
	}
	if got := everyShort(snapshot.TickView{End: t0, NextAt: t0.Add(5 * time.Minute)}); got != "5m" {
		t.Errorf("every: %q", got)
	}
}

func TestTickRowsLayout(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := dashBusy()
	s.TakenAt = t0
	s.Ticks = nil
	for i := 0; i < 15; i++ {
		s.Ticks = append(s.Ticks, snapshot.TickView{Loop: fmt.Sprintf("loop-%02d-with-a-very-long-name", i), End: t0.Add(-time.Minute), NextAt: t0.Add(6*time.Second + time.Duration(i)*time.Hour)})
	}
	s.Ticks = append(s.Ticks, snapshot.TickView{Loop: "x"})
	for _, w := range []int{80, 26, 20, 12, 40, 60} {
		m := dashModel(200, 60, s)
		for _, r := range tickRows(m, glyphSet(false), w, 100) {
			if ansi.StringWidth(r) > w {
				t.Errorf("w=%d row %q is %d wide", w, r, ansi.StringWidth(r))
			}
		}
	}
	// no blank line between loops
	for _, r := range tickRows(dashModel(200, 60, s), glyphSet(false), 60, 100) {
		if strings.TrimSpace(r) == "" {
			t.Errorf("blank line in loop-only box")
		}
	}
}

// fieldEnds is the display column where each space-separated field of a
// stripped row ends. A leading "> " marker is read as the gutter it replaces.
func fieldEnds(row string) (fields []string, ends []int, marked bool) {
	if strings.HasPrefix(row, "> ") {
		row, marked = "  "+row[2:], true
	}
	col, in := 0, false
	var cur []rune
	for _, r := range row {
		if r == ' ' {
			if in {
				fields, ends = append(fields, string(cur)), append(ends, col)
				cur, in = nil, false
			}
		} else {
			cur, in = append(cur, r), true
		}
		col += ansi.StringWidth(string(r))
	}
	if in {
		fields, ends = append(fields, string(cur)), append(ends, col)
	}
	return fields, ends, marked
}

// TestTickLayoutBands checks the Next tick table at each width band: loop and
// scanner rows (and their headers) end the next column in the same place,
// every is dropped first, then names are shortened with an ellipsis, and a
// selected row keeps its columns with the "> " marker.
func TestTickLayoutBands(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := dashBusy()
	s.TakenAt = t0
	s.Pause = nil
	s.Ticks = []snapshot.TickView{
		{Loop: "workers", End: t0.Add(-5 * time.Minute), NextAt: t0.Add(6 * time.Second)},
		{Loop: scannersLoop, End: t0.Add(-time.Hour), NextAt: t0.Add(9 * time.Second)},
		{Loop: "x", End: t0.Add(-time.Hour)},
	}
	s.Scanners = []snapshot.ScannerView{
		{Name: "lint-findings", LastRun: t0.Add(-2 * time.Minute), NextDue: t0.Add(3 * time.Minute), Every: 10 * time.Minute},
		{Name: "deps"},
	}
	// The longest name is 13 wide ("lint-findings"); a full row is 2+13+4*7 = 43.
	for _, tt := range []struct {
		name      string
		w         int
		open      bool
		every     bool
		shortened bool
	}{
		{"wide", 60, true, true, false},
		{"exact fit", 43, true, true, false},
		{"every dropped", 42, true, false, false},
		{"every dropped, open kept", 36, true, false, false},
		{"open dropped, full names", 35, false, false, false},
		{"open dropped, full names, narrower", 29, false, false, false},
		{"names shortened", 24, false, false, true},
		{"minimum", 20, false, false, true},
	} {
		for _, sel := range []int{-1, 0, 3} {
			m := dashModel(200, 60, s)
			m.now = func() time.Time { return t0 }
			if sel >= 0 {
				m.focus = boxTick
				m.boxSel[boxTick] = sel
			}
			rows := tickRows(m, glyphSet(false), tt.w, 100)
			// Each non-blank row in order: which field holds next, and the
			// expected next and every values. Scanner rows carry last first; the
			// scanner header has no name.
			want := []struct {
				nextAt      int
				next, every string
				scanner     bool
			}{
				{1, "next", "every", false}, // loop header
				{1, "6s", "5m", false},      // workers
				{1, "9s", "1h", false},      // scanners loop
				{1, "next", "every", true},  // scanner header
				{2, "3m", "10m", true},      // lint-findings
				{2, "now", "0s", true},      // deps, never run
				{1, "now", "", false},       // x, zero NextAt and no every
			}
			var got []string
			for _, r := range rows {
				if strings.TrimSpace(ansi.Strip(r)) != "" {
					got = append(got, r)
				}
			}
			if len(got) != len(want) {
				t.Fatalf("%s sel=%d: %d rows, want %d:\n%s", tt.name, sel, len(got), len(want), ansi.Strip(strings.Join(rows, "\n")))
			}
			nextEnd, marked := -1, 0
			for i, r := range got {
				plain := ansi.Strip(r)
				if w := ansi.StringWidth(r); w > tt.w {
					t.Errorf("%s sel=%d: row %q is %d wide, box %d", tt.name, sel, plain, w, tt.w)
				}
				f, ends, mk := fieldEnds(plain)
				if mk {
					marked++
				}
				wr := want[i]
				if wr.scanner && tt.open {
					wr.nextAt++
				}
				cols := wr.nextAt + 1
				if tt.every && wr.every != "" {
					cols++
				}
				if len(f) != cols || f[wr.nextAt] != wr.next || (cols > wr.nextAt+1 && f[cols-1] != wr.every) {
					t.Errorf("%s sel=%d: row %q: fields %q, want next %q every %q (every shown %v)", tt.name, sel, plain, f, wr.next, wr.every, tt.every)
					continue
				}
				if nextEnd < 0 {
					nextEnd = ends[wr.nextAt]
				} else if ends[wr.nextAt] != nextEnd {
					t.Errorf("%s sel=%d: next column of %q ends at %d, want %d", tt.name, sel, plain, ends[wr.nextAt], nextEnd)
				}
				if strings.HasPrefix(f[0], "lint") && strings.HasSuffix(f[0], "…") != tt.shortened {
					t.Errorf("%s: name %q, want shortened %v", tt.name, f[0], tt.shortened)
				}
			}
			if wantMarked := map[bool]int{true: 1, false: 0}[sel >= 0]; marked != wantMarked {
				t.Errorf("%s sel=%d: %d marked rows, want %d", tt.name, sel, marked, wantMarked)
			}
		}
	}
}

func TestTickCountdownAdvances(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := dashBusy()
	s.TakenAt = t0
	s.Pause = nil
	s.Ticks = []snapshot.TickView{{Loop: "workers", End: t0.Add(-time.Minute), NextAt: t0.Add(6 * time.Second)}}
	m := dashModel(120, 40, s)
	m.now = func() time.Time { return t0 }
	first := ansi.Strip(strings.Join(tickRows(m, glyphSet(false), 40, 20), "\n"))
	m.now = func() time.Time { return t0.Add(time.Second) }
	second := ansi.Strip(strings.Join(tickRows(m, glyphSet(false), 40, 20), "\n"))
	if !strings.Contains(first, "  6s") || !strings.Contains(second, "  5s") {
		t.Errorf("countdown did not advance:\n%s\n---\n%s", first, second)
	}
}

func arrow(m Model, code rune) Model {
	n, _ := m.Update(tea.KeyPressMsg{Code: code})
	return n.(Model)
}

func evSnap() snapshot.Snapshot {
	s := dashBusy()
	s.Events = []snapshot.Event{
		{Time: s.TakenAt, Msg: "old", Attrs: "issue=5"},
		{Time: s.TakenAt, Msg: "new", Attrs: "loop=x"},
	}
	return s
}

func TestDashFocusOrder(t *testing.T) {
	all := []dashBoxID{boxIssues, boxSelected, boxRunning, boxJobs, boxLimits, boxTick, boxEvents}
	for _, w := range []int{160, 120} {
		got := dashOrder(dashModel(w, 40, dashBusy()))
		if len(got) != len(all) {
			t.Errorf("width %d: %v", w, got)
			continue
		}
		for i := range all {
			if got[i] != all[i] {
				t.Errorf("width %d: %v", w, got)
			}
		}
	}
	want := []dashBoxID{boxIssues, boxRunning, boxLimits, boxTick}
	got := dashOrder(dashModel(80, 24, dashBusy()))
	if len(got) != len(want) {
		t.Fatalf("80x24: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("80x24: %v", got)
		}
	}
}

// The order must match what is drawn: every listed box has its title in the
// frame, and the boxes that are dropped have none.
func TestDashOrderMatchesFrame(t *testing.T) {
	titles := map[dashBoxID]string{boxIssues: "Issues ·", boxSelected: "enter: open", boxRunning: "Running", boxJobs: "Jobs · this session", boxLimits: "Budget & limits", boxTick: "Next tick", boxEvents: "Recent events"}
	for _, sz := range [][2]int{{160, 45}, {120, 40}, {120, 14}, {160, 14}, {80, 24}} {
		m := dashModel(sz[0], sz[1], dashBusy())
		frame := ansi.Strip(Render(m))
		in := map[dashBoxID]bool{}
		for _, b := range dashOrder(m) {
			in[b] = true
		}
		for b, title := range titles {
			if strings.Contains(frame, title) != in[b] {
				t.Errorf("%dx%d box %d (%q): drawn=%v listed=%v", sz[0], sz[1], b, title, strings.Contains(frame, title), in[b])
			}
		}
	}
}

func TestDashFocusWrap(t *testing.T) {
	m := dashModel(120, 40, dashBusy())
	m = arrow(m, tea.KeyLeft)
	if m.focus != boxEvents {
		t.Errorf("left from first: %d", m.focus)
	}
	m = arrow(m, tea.KeyRight)
	if m.focus != boxIssues {
		t.Errorf("right from last: %d", m.focus)
	}
	m = arrow(m, tea.KeyRight)
	if m.focus != boxSelected {
		t.Errorf("right: %d", m.focus)
	}
}

func TestDashFocusSkipsDropped(t *testing.T) {
	m := dashModel(80, 24, dashBusy())
	seen := map[dashBoxID]bool{}
	for i := 0; i < 8; i++ {
		m = arrow(m, tea.KeyRight)
		seen[m.focus] = true
	}
	if seen[boxSelected] || seen[boxJobs] || seen[boxEvents] || !seen[boxTick] {
		t.Errorf("80x24 visited %v", seen)
	}
	m = dashModel(120, 40, dashBusy())
	m.focus = boxJobs
	m.width = 80 // resize: Jobs is no longer drawn
	m = arrow(m, tea.KeyRight)
	if m.focus != boxIssues {
		t.Errorf("snap after resize: %d", m.focus)
	}
}

func TestDashEnterTargets(t *testing.T) {
	s := evSnap()
	s.Running = []snapshot.RunningJob{{Issue: 7, Stage: "s", Role: "r"}, {Issue: 0, Stage: "scan", Role: "r"}}
	rows := dashRows(s)
	for _, c := range []struct {
		box   dashBoxID
		sel   int
		want  int
		toast string
	}{
		{boxIssues, 1, rows[1].Issue, ""},
		{boxSelected, 1, rows[1].Issue, ""},
		{boxRunning, 0, 7, ""},
		{boxJobs, 0, 0, ""},
		{boxRunning, 1, 0, "no issue for this job"},
		{boxEvents, 0, 0, "no issue in this event"}, // newest first
		{boxEvents, 1, 5, ""},
		{boxLimits, 0, 0, "nothing to open here"},
		{boxTick, 0, 0, "nothing to open here"},
	} {
		m := dashModel(120, 40, s)
		m.focus = c.box
		if c.box == boxIssues || c.box == boxSelected {
			m.selected = c.sel
		} else {
			m.boxSel[c.box] = c.sel
		}
		m, _ = press(m, "enter")
		if c.want == 0 && m.detail || c.want > 0 && (!m.detail || m.detailIssue != c.want) {
			t.Errorf("box %d sel %d: detail=%v issue=%d, want %d", c.box, c.sel, m.detail, m.detailIssue, c.want)
		}
		if c.box == boxJobs && m.toast != "" {
			t.Errorf("jobs box toast %q", m.toast)
		}
		if c.toast != "" && m.toast != c.toast {
			t.Errorf("box %d sel %d: toast %q, want %q", c.box, c.sel, m.toast, c.toast)
		}
		if c.toast != "" && !strings.Contains(m.footer(), c.toast) {
			t.Errorf("footer lacks %q", c.toast)
		}
	}
}

func TestDashBoxSelection(t *testing.T) {
	m := dashModel(120, 40, evSnap())
	m.focus = boxEvents
	m, _ = send(m, "j", "j", "j")
	if m.boxSel[boxEvents] != 1 {
		t.Errorf("events sel %d", m.boxSel[boxEvents])
	}
	m, _ = send(m, "k", "k")
	if m.boxSel[boxEvents] != 0 || m.selected != 0 {
		t.Errorf("events sel %d, issue sel %d", m.boxSel[boxEvents], m.selected)
	}
	m.focus = boxSelected
	m, _ = send(m, "j")
	if m.selected != 1 {
		t.Errorf("selected box j moves the issue: %d", m.selected)
	}
}

func TestDashEscRestores(t *testing.T) {
	s := evSnap()
	s.Running = []snapshot.RunningJob{{Issue: 7}, {Issue: 8}}
	m := dashModel(120, 40, s)
	m, _ = press(m, "esc") // empty stack: no-op
	m.focus = boxRunning
	m, _ = send(m, "j")
	m, _ = press(m, "enter")
	if !m.detail || m.detailIssue != 8 {
		t.Fatalf("detail=%v issue=%d", m.detail, m.detailIssue)
	}
	m, _ = press(m, "esc")
	if m.detail || m.focus != boxRunning || m.boxSel[boxRunning] != 1 || len(m.dashNav) != 0 {
		t.Errorf("not restored: focus %d sel %d", m.focus, m.boxSel[boxRunning])
	}
	// the snapshot shrinks while the detail is open
	m, _ = press(m, "enter")
	m.snap.Running = m.snap.Running[:1]
	m, _ = press(m, "esc")
	if m.boxSel[boxRunning] != 0 {
		t.Errorf("not clamped: %d", m.boxSel[boxRunning])
	}
}

func TestDashFocusGolden(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {80, 24}} {
		for b := dashBoxID(0); b < boxCount; b++ {
			m := dashModel(sz[0], sz[1], evSnap())
			listed := false
			for _, x := range dashOrder(m) {
				listed = listed || x == b
			}
			if !listed {
				continue
			}
			m.focus = b
			checkFrame(t, Render(m), sz[0], sz[1])
			goldenFile(t, fmt.Sprintf("dashboard-focus-%s-%dx%d", boxNames[b], sz[0], sz[1]), Render(m))
		}
	}
}

func TestEventIssue(t *testing.T) {
	for in, want := range map[string]int{"issue=12": 12, "a=1 issue=3 b=2": 3, "issue=": 0, "issue=1x": 0, "x=issue=4": 0, "issue=99999999999": 0, "": 0} {
		if got := eventIssue(snapshot.Event{Attrs: in}); got != want {
			t.Errorf("%q: %d, want %d", in, got, want)
		}
	}
}

var boxNames = [boxCount]string{"issues", "selected", "running", "jobs", "limits", "tick", "events"}

func goldenFile(t *testing.T, name, out string) {
	t.Helper()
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
}

func TestDashRows(t *testing.T) {
	blocked := &snapshot.BlockReason{Code: snapshot.BlockNeedsHuman}
	cases := []struct {
		name   string
		o      snapshot.OpenIssue
		kind   markKind
		reason string
		shown  bool
	}{
		{"running", snapshot.OpenIssue{Number: 1, Labels: []string{"ard:worker:engineer:running"}}, kRunning, "running", true},
		{"blocked", snapshot.OpenIssue{Number: 2, Labels: []string{"ard:needs-human"}, Block: blocked}, kBlocked, "needs-human", true},
		{"idle", snapshot.OpenIssue{Number: 3, Labels: []string{"ard:approved"}}, kIdle, "idle", true},
		{"done", snapshot.OpenIssue{Number: 4, Labels: []string{"ard:worker:engineer:done"}}, kDone, "worker:engineer:done", true},
		{"furthest", snapshot.OpenIssue{Number: 5, Labels: []string{"ard:worker:engineer:done", "ard:review:eng-review"}}, kIdle, "review:eng-review", true},
		{"between worker stages", snapshot.OpenIssue{Number: 9, Labels: []string{"ard:worker:test-engineer:done", "ard:worker:engineer"}}, kIdle, "worker:engineer", true},
		{"between stages, review outranks", snapshot.OpenIssue{Number: 10, Labels: []string{"ard:worker:test-engineer:done", "ard:worker:engineer", "ard:review:eng-review"}}, kIdle, "review:eng-review", true},
		{"unlabelled", snapshot.OpenIssue{Number: 6, Labels: []string{"bug"}}, 0, "", false},
		{"upper", snapshot.OpenIssue{Number: 7, Labels: []string{"ARD:hold"}}, kIdle, "idle", true},
		{"empty", snapshot.OpenIssue{Number: 8}, 0, "", false},
	}
	var open []snapshot.OpenIssue
	for _, c := range cases {
		open = append(open, c.o)
	}
	s := snapshot.Snapshot{Open: open, Running: []snapshot.RunningJob{{Issue: 1}}}
	got := map[int]dashRow{}
	for _, r := range dashRows(s) {
		got[r.Issue] = r
	}
	for _, c := range cases {
		r, ok := got[c.o.Number]
		if ok != c.shown {
			t.Errorf("%s: shown = %v, want %v", c.name, ok, c.shown)
			continue
		}
		if ok && (r.Kind != c.kind || r.Reason != c.reason) {
			t.Errorf("%s: kind %v reason %q, want %v %q", c.name, r.Kind, r.Reason, c.kind, c.reason)
		}
	}
	m := model(120, 40, s)
	m.view = 1
	for _, n := range m.issueNumbers() {
		if n == 6 || n == 8 {
			t.Errorf("issueNumbers has unlabelled #%d", n)
		}
	}
}

func TestDashboardWaitingRow(t *testing.T) {
	s := dashIdle()
	s.Open = append(s.Open, snapshot.OpenIssue{
		Number: 760, Title: "gated", Labels: []string{"ard:waiting"},
		Block:    blk(snapshot.BlockWaiting, "waiting #741,#745", "close them"),
		Blockers: []snapshot.Blocker{{Name: "#741", State: "open"}, {Name: "#745", State: "closed", Reason: "completed"}},
	})
	out := ansi.Strip(Render(dashModel(120, 40, s)))
	if !strings.Contains(out, "~ #760") || !strings.Contains(out, "waiting #741") {
		t.Errorf("waiting row missing in\n%s", out)
	}
	lines := ardSaid(&s.Open[len(s.Open)-1], 80)
	joined := ansi.Strip(strings.Join(lines, "\n"))
	for _, want := range []string{"#741  open", "#745  closed (completed)"} {
		if !strings.Contains(joined, want) {
			t.Errorf("detail missing %q in\n%s", want, joined)
		}
	}
}

func TestRunningJobCPUColumn(t *testing.T) {
	s := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)
	s.Running[0].CPU, s.Running[0].CPUKnown = 12.4, true
	g := dashGlyphs{}
	if l := ansi.Strip(jobLine(model(120, 40, s), g, boxRunning, 0, s.Running[0])); !strings.HasSuffix(l, " 12%") {
		t.Errorf("cpu column: %q", l)
	}
	s.Running[0].CPUKnown = false
	if l := ansi.Strip(jobLine(model(120, 40, s), g, boxRunning, 0, s.Running[0])); !strings.HasSuffix(l, " -") {
		t.Errorf("unknown: %q", l)
	}
	s.Host.Hidden = true
	if l := ansi.Strip(jobLine(model(120, 40, s), g, boxRunning, 0, s.Running[0])); strings.HasSuffix(l, " -") || strings.Contains(l, "%") {
		t.Errorf("k8s shows column: %q", l)
	}
	for _, w := range []int{18, 80, 120, 200} {
		for _, row := range strings.Split(ansi.Strip(Render(model(w, 40, s))), "\n") {
			if ansi.StringWidth(row) > w {
				t.Errorf("w=%d overflow %q", w, row)
			}
		}
	}
}

func TestDashScannerFailing(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {80, 24}} {
		for _, c := range []struct {
			name    string
			failing int
			warn    bool
			// marker: whether the row marker is visible, per size (the warning
			// line pushes the row out at 120x40).
			marker map[[2]int]bool
		}{
			{"healthy", 0, false, map[[2]int]bool{{120, 40}: false, {80, 24}: false}},
			{"one failure", 1, false, map[[2]int]bool{{120, 40}: true, {80, 24}: true}},
			{"two failures", 2, true, map[[2]int]bool{{120, 40}: false, {80, 24}: true}},
			{"five failures", 5, true, map[[2]int]bool{{120, 40}: false, {80, 24}: true}},
		} {
			t.Run(fmt.Sprintf("%s %dx%d", c.name, sz[0], sz[1]), func(t *testing.T) {
				s := evSnap()
				s.Scanners = []snapshot.ScannerView{{Name: "lts\x07", Every: 24 * time.Hour, Failing: c.failing}}
				m := dashModel(sz[0], sz[1], s)
				out := ansi.Strip(Render(m))
				checkFrame(t, Render(m), sz[0], sz[1])
				if got := strings.Contains(out, "scanner lts"); got != c.warn {
					t.Errorf("warning shown = %v, want %v:\n%s", got, c.warn, out)
				}
				if got := strings.Contains(out, fmt.Sprintf("fail×%d", c.failing)); got != c.marker[sz] {
					t.Errorf("row marker shown = %v:\n%s", got, out)
				}
				if strings.Contains(out, "\x1b") {
					t.Errorf("escape reached the frame:\n%s", out)
				}
			})
		}
	}
}
