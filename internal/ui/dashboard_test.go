package ui

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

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
			{Window: "five_hour", Utilization: 0.09, Status: "ok", ResetsAt: t0.Add(-time.Hour)},
			{Window: "seven_day", Utilization: 0.11, Status: "ok", ResetsAt: t0.Add(8 * time.Hour)},
		}},
		Spend:  snapshot.SpendView{RepoUSD: 1.03, RepoCap: 50, Today: snapshot.SpendPeriod{USD: 1.03, Any: true}, Session: snapshot.SpendPeriod{USD: 1.03, Any: true}},
		Events: []snapshot.Event{{Time: t0.Add(-71 * time.Second), Level: slog.LevelWarn, Msg: "executor.host_untrusted", Attrs: "eng-review can read a key file"}, {Time: t0.Add(-54 * time.Second), Level: slog.LevelInfo, Msg: "approvals", Attrs: "3 issues await ard:approved"}},
		Open: []snapshot.OpenIssue{
			{Number: 56, Title: "kimi agent adapter", Block: blk(snapshot.BlockNeedsHuman, "diff guard hold: the worker diff writes deploy/chart/values.yaml", "land the deploy/ change in your own PR")},
			{Number: 659, Title: "flaky lock test under -race", Block: blk(snapshot.BlockNotApproved, "no ard:approved label", "add ard:approved")},
			{Number: 643, Title: "lint: errcheck in internal/limits", Block: blk(snapshot.BlockChecksPending, "checks pending", "wait for CI")},
			{Number: 538, Title: "docs: findings in github/query"},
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
	s.Paused = []snapshot.PausedETA{{Kind: snapshot.PausedLimit, Family: "opus", At: s.TakenAt.Add(time.Hour)}}
	s.Open = append(s.Open, snapshot.OpenIssue{Number: 240, Title: "limits: pause/resume notices", Block: blk(snapshot.BlockTestsFailed, "tests failed", "fix and push")})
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
		for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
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
		busy: {"● #659", "running", "! #56", "needs-human", "! #240", "tests-failed", "+ #538", "done"},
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
	if !m.detail {
		t.Error("enter did not open detail")
	}
	m, _ = press(m, "esc")
	if m.detail {
		t.Error("esc did not close detail")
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
	// expanded detail still renders exact frames
	m, _ = press(m, "enter")
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
		m.width, m.height = sz[0], sz[1]
		checkFrame(t, Render(m), sz[0], sz[1])
	}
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

func TestTickBar(t *testing.T) {
	g := glyphSet(true)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tv := snapshot.TickView{End: t0, NextAt: t0.Add(time.Minute)}
	if got := tickBar(g, tv, t0.Add(30*time.Second), 10); got != "#####-----" {
		t.Errorf("half: %q", got)
	}
	if got := tickBar(g, tv, t0.Add(2*time.Minute), 10); got != "##########" {
		t.Errorf("due: %q", got)
	}
	if !strings.Contains(tickText(tv, false, t0.Add(2*time.Minute)), "due") {
		t.Error("past due loop must say due")
	}
	if got := tickBar(g, tv, t0, 0); got != "" {
		t.Errorf("zero width: %q", got)
	}
}
