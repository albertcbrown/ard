package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func mdSnap(busy bool) snapshot.Snapshot {
	t0 := time.Date(2026, 12, 9, 2, 28, 4, 0, time.UTC)
	c := 0.15
	s := snapshot.Snapshot{
		TakenAt: t0,
		Pool:    snapshot.PoolView{Max: 3},
		Ticks: []snapshot.TickView{
			{Loop: "triage", Count: 3, End: t0.Add(-time.Minute), NextAt: t0.Add(52 * time.Second)},
			{Loop: "merger", Count: 3, End: t0.Add(-time.Minute), NextAt: t0.Add(63 * time.Second)},
			{Loop: "scanners"}, // zero times
		},
		Open: []snapshot.OpenIssue{
			{Number: 56, Title: "kimi agent adapter", Labels: []string{"ard:needs-human"}, Block: &snapshot.BlockReason{Code: "needs-human", Text: "The worker asked for a human.", Clear: "answer on the issue"}},
			{Number: 240, Title: "limits: post pause/resume notices on the status issue", Labels: []string{"ard:approved", "ard:review:eng-review:failed"},
				Block:    &snapshot.BlockReason{Code: "review failed", Text: "The eng-review job failed before giving a verdict: the agent hit its turn cap.", Clear: "remove the failed label to re-run the review"},
				Timeline: []snapshot.TimelineEntry{{Stage: "worker", Role: "engineer", Status: "done", Attempt: 1, CostUSD: &c}, {Stage: "review", Role: "eng-review", Status: "failed", Attempt: 1, CostUSD: &c}}},
			{Number: 643, Title: "lint: errcheck in internal/limits"},
		},
		Queue: []snapshot.QueueItem{
			{Issue: 659, Title: "flaky lock test under -race", Role: "engineer", PlanURL: "https://example.test/plan.md"},
			{Issue: 660, Title: "committer: retry push on transient errors", Role: "engineer"},
		},
		Issues: []snapshot.IssueView{
			{Issue: 240, State: "review:eng-review failed", Jobs: 4, CostUSD: &c, Period: snapshot.PeriodTotal},
			{Issue: 538, State: "work:engineer done", Jobs: 2, CostUSD: &c, Period: snapshot.PeriodToday},
		},
	}
	if busy {
		s.Pool.Used = 1
		s.Running = []snapshot.RunningJob{{Issue: 643, Stage: "work", Role: "engineer", Elapsed: 95 * time.Second, LiveCostUSD: &c, ETA: snapshot.ETA{Known: true, At: t0.Add(4 * time.Minute)}}}
		s.Events = []snapshot.Event{{Time: t0, Msg: "work.start", Attrs: "issue=643 role=engineer"}, {Time: t0, Msg: "other", Attrs: "issue=6430"}}
	}
	return s
}

func TestMasterDetailGolden(t *testing.T) {
	for _, mode := range []string{"idle", "busy"} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
			name := fmt.Sprintf("view3-%s-%dx%d", mode, sz[0], sz[1])
			t.Run(name, func(t *testing.T) {
				m := model(sz[0], sz[1], mdSnap(mode == "busy"))
				m.selected = 1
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
}

func TestMasterDetailGrouping(t *testing.T) {
	rows := groupRows(mdSnap(true), mdGlyphs(false))
	var got []string
	for _, r := range rows {
		got = append(got, fmt.Sprintf("%s%d", r.Mark, r.Number))
	}
	want := "!56 !240 ?659 ?660 ●643 +538"
	if strings.Join(got, " ") != want {
		t.Errorf("rows = %v, want %s", got, want)
	}
	idle := groupRows(mdSnap(false), mdGlyphs(false))
	if idle[4].Mark != "~" {
		t.Errorf("idle #643 mark = %q", idle[4].Mark)
	}
	if len(groupRows(snapshot.Snapshot{}, mdGlyphs(false))) != 0 {
		t.Error("empty snapshot has rows")
	}
}

func TestMasterDetailKeys(t *testing.T) {
	var opened []string
	m := model(160, 45, mdSnap(false))
	m.open = func(u string) error { opened = append(opened, u); return nil }
	m, _ = send(m, "k")
	if m.selected != 0 {
		t.Errorf("selected = %d", m.selected)
	}
	for i := 0; i < 20; i++ {
		m, _ = send(m, "j")
	}
	if m.selected != 5 {
		t.Errorf("not clamped: %d", m.selected)
	}
	m, _ = send(m, "k", "k", "k", "k", "k", "k")
	m, _ = send(m, "j", "o")
	if len(opened) != 1 || !strings.HasSuffix(opened[0], "/issues/240") {
		t.Errorf("opened %v", opened)
	}
	m, _ = send(m, "enter")
	if !m.detail || m.detailIssue != 240 {
		t.Error("enter must open the full-screen detail")
	}
	m, _ = press(m, "esc")
	if m.detail {
		t.Error("esc must return to the list")
	}
	m, _ = send(m, "]", "]")
	if m.tab != 2 || !strings.Contains(ansi.Strip(Render(m)), "review:eng-review") {
		t.Errorf("tab = %d", m.tab)
	}
	m, _ = send(m, "[", "[", "[")
	if m.tab != 4 {
		t.Errorf("tab wraps to %d", m.tab)
	}
	// narrow: enter shows the full detail.
	n := model(80, 24, mdSnap(false))
	n.selected = 1
	n, _ = send(n, "enter")
	if out := ansi.Strip(Render(n)); !strings.Contains(out, "#240") || strings.Contains(out, "Next tick") {
		t.Errorf("no full detail:\n%s", out)
	}
	// a queued row approves; a blocked row does not.
	a := model(160, 45, mdSnap(false)).WithApprove(func(int) (string, error) { return "", nil })
	a.selected = 2
	if a, _ = send(a, "a"); a.confirmApprove == nil || a.confirmApprove.Issue != 659 {
		t.Error("a on a queued row must ask")
	}
	b := model(160, 45, mdSnap(false)).WithApprove(func(int) (string, error) { return "", nil })
	if b, _ = send(b, "a"); b.confirmApprove != nil {
		t.Error("a on a blocked row must not ask")
	}
}

func TestMasterDetailBreakpoints(t *testing.T) {
	has := func(w int, want string) bool {
		return strings.Contains(ansi.Strip(Render(model(w, 45, mdSnap(false)))), want)
	}
	// wide: the list sits left of the detail on the same row.
	if !has(140, "┓╔═ #") || has(139, "┓╔═ #") {
		t.Error("140 must be wide, 139 not")
	}
	// stack: the Running panel is beside the list; narrow has only Next tick.
	if !has(100, "┓┌─ Running") || has(99, "┓┌─ Running") {
		t.Error("100 must be the stack, 99 not")
	}
	if !has(99, "enter: details") {
		t.Error("99 must be narrow")
	}
}

func TestMasterDetailASCII(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
		m := model(sz[0], sz[1], mdSnap(true))
		m.ascii = true
		out := ansi.Strip(Render(m))
		// the shared frame draws "·" in the help line only in Unicode text; check the view's own glyphs.
		for _, r := range "┏┓┗┛┃━║═╔╗╚╝▸▰▱╌●○┌┐└┘│─" {
			if strings.ContainsRune(out, r) {
				t.Errorf("%dx%d: ASCII output has %q", sz[0], sz[1], r)
			}
		}
		checkFrame(t, Render(m), sz[0], sz[1])
	}
}

func TestMasterDetailEdges(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}, {18, 8}, {100, 9}, {140, 9}, {80, 9}} {
		for _, s := range []snapshot.Snapshot{{}, stress(mdSnap(true)), mdSnap(true)} {
			m := model(sz[0], sz[1], s)
			for sel := -1; sel < 9; sel++ {
				m.selected = sel
				checkFrame(t, Render(m), sz[0], sz[1])
			}
			m.selected, m.tab = 1, 3
			checkFrame(t, Render(m), sz[0], sz[1])
		}
	}
	// the selected issue vanishes after a refresh: selection is clamped.
	m := model(160, 45, mdSnap(false))
	m.selected = 5
	n, _ := m.Update(snapMsg(snapshot.Snapshot{}))
	if got := n.(Model).selected; got != 0 {
		t.Errorf("selected = %d", got)
	}
}

func TestAsciiFromEnv(t *testing.T) {
	for env, want := range map[string]bool{"en_US.UTF-8": false, "C": true, "": true, "de_DE.utf8": false} {
		t.Setenv("LC_ALL", "")
		t.Setenv("LC_CTYPE", "")
		t.Setenv("LANG", env)
		if got := asciiFromEnv(); got != want {
			t.Errorf("LANG=%q: ascii=%v", env, got)
		}
	}
}
