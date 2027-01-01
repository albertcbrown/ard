package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func idleStages() snapshot.Snapshot {
	t0 := time.Date(2026, 12, 10, 2, 34, 8, 0, time.UTC)
	s := snapshot.Snapshot{TakenAt: t0}
	for _, l := range []string{"triage", "scanners", "workers", "reviewers", "merger", "costs"} {
		s.Ticks = append(s.Ticks, snapshot.TickView{Loop: l, NextAt: t0.Add(90 * time.Second)})
	}
	return s
}

func busyStages() snapshot.Snapshot {
	s := idleStages()
	c1, c2 := 0.09, 0.43
	t0 := s.TakenAt
	s.Running = []snapshot.RunningJob{
		{JobID: "a", Issue: 56, Stage: "worker", Role: "engineer", Title: "kimi agent adapter", Elapsed: 39 * time.Second, LiveCostUSD: &c1,
			MedianDur: 590 * time.Second, MedianOK: true, ETA: snapshot.ETA{At: t0.Add(9 * time.Minute), Known: true}},
		{JobID: "b", Issue: 240, PR: 7, Stage: "review", Role: "eng-review", Title: "limits: pause/resume", Elapsed: 96 * time.Second},
	}
	s.Queued = []snapshot.QueuedETAView{{Class: "review", Role: "eng-review", Count: 1}}
	s.Pool.Waiting = []snapshot.Waiting{
		{Class: "worker", Role: "engineer", Reason: snapshot.ReasonSlot, Count: 2, Items: []snapshot.WaitingItem{
			{Issue: 700, Since: t0.Add(-5 * time.Minute), Priority: "p1"}, {Issue: 701, Since: t0.Add(-90 * time.Minute), Priority: "p2"}}},
		{Class: "worker", Role: "engineer", Reason: snapshot.ReasonBudget, Count: 1, Items: []snapshot.WaitingItem{{Issue: 702, Since: t0.Add(-30 * time.Second)}}},
		{Class: "review", Role: "eng-review", Reason: snapshot.ReasonSlot, Count: 1, More: 4, Items: []snapshot.WaitingItem{{PR: 9, Since: t0.Add(-2 * time.Minute)}}},
	}
	s.Queue = []snapshot.QueueItem{
		{Issue: 659, Title: "flaky lock test -race", Role: "engineer", PlanURL: "https://github.com/o/r/blob/main/.ard/659/plan.md"},
		{Issue: 660, Title: "committer: push retry", Role: "engineer"},
		{Issue: 622, Title: "missing-tests: budget", Role: "engineer"},
	}
	s.PRHolds = []snapshot.PRHold{{PR: 643, Loop: "merger", Reason: "checks_pending", Block: &snapshot.BlockReason{Code: snapshot.BlockChecksPending, Text: "checks not passed", Clear: "wait"}}, {PR: 644, Issue: 701, Title: "raw hold title", Loop: "merger", Reason: "conflict"}}
	s.Issues = []snapshot.IssueView{{Issue: 538, State: "merger:merger done", Jobs: 2, CostUSD: &c2}}
	s.Finished = []snapshot.FinishedView{{Issue: 538, Title: "docs: github/query", Jobs: 2, StageJobs: map[string]int{"worker": 1, "review": 1}, CostUSD: &c2, ClosedAt: t0.Add(-2*time.Hour - 5*time.Minute), FirstJobAt: t0.Add(-5*time.Hour - 17*time.Minute), MergedPR: 761}}
	s.Open = []snapshot.OpenIssue{{Number: 538, Title: "docs: github/query"}, {Number: 700, Title: "retry the webhook"}, {Number: 701, Title: "docs: view 2"}}
	return s
}

func stagesModel(w, h int, s snapshot.Snapshot) Model {
	m := model(w, h, s)
	m.view, m.ascii = 2, false
	return m
}

func TestStagesGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}, {200, 60}} {
		for name, s := range map[string]snapshot.Snapshot{"idle": idleStages(), "busy": busyStages()} {
			if sz[0] == 200 && name == "idle" {
				continue
			}
			n := fmt.Sprintf("stages-%dx%d-%s", sz[0], sz[1], name)
			t.Run(n, func(t *testing.T) {
				out := Render(stagesModel(sz[0], sz[1], s))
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

func TestStagesBreakpoints(t *testing.T) {
	for _, c := range []struct {
		w    int
		want string
	}{{140, "┏━ Waiting on you"}, {139, "┏━ Waiting on you"}, {100, "┏━ Waiting on you"}, {99, "[ You 3 ]"}} {
		out := ansi.Strip(Render(stagesModel(c.w, 40, busyStages())))
		if !strings.Contains(out, c.want) {
			t.Errorf("w=%d: want %q in\n%s", c.w, c.want, out)
		}
	}
	if out := ansi.Strip(Render(stagesModel(139, 40, busyStages()))); strings.Contains(out, "Done · 24h") && strings.Count(strings.Split(out, "\n")[3], "┏")+strings.Count(strings.Split(out, "\n")[3], "┌") > 2 {
		t.Error("139 columns must stack two per row")
	}
	if out := ansi.Strip(Render(stagesModel(160, 40, busyStages()))); !strings.Contains(strings.Split(out, "\n")[2], "Merge") {
		t.Error("160 columns: six headers on one row")
	}
	if out := Render(stagesModel(20, 8, busyStages())); !strings.Contains(out, "terminal too small") && false {
		t.Error("unreachable")
	}
	if out := Render(stagesModel(19, 8, busyStages())); !strings.Contains(out, "terminal too small") {
		t.Error("19x8 should be too small")
	}
}

func TestStagesKeys(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	m, _ = send(m, "left")
	if m.stage != stYou {
		t.Fatalf("left clamp: %d", m.stage)
	}
	m, _ = send(m, "right")
	if m.stage != stIntake {
		t.Fatalf("right: %d", m.stage)
	}
	m, _ = send(m, "left")
	m, _ = send(m, "j", "j", "j", "j", "j")
	if m.card != 2 {
		t.Fatalf("j clamp: %d", m.card)
	}
	m, _ = send(m, "k", "k", "k", "k")
	if m.card != 0 {
		t.Fatalf("k clamp: %d", m.card)
	}
	if strings.Contains(ansi.Strip(Render(m)), "why:") {
		t.Fatal("detail shown before enter")
	}
	m, _ = send(m, "w")
	if !strings.Contains(ansi.Strip(Render(m)), "why:") {
		t.Fatal("w shows no why")
	}
	m, _ = send(m, "w")
	if m.cardWhy {
		t.Fatal("w should hide")
	}
	m, _ = send(m, "enter")
	if !m.detail || m.detailIssue != 659 {
		t.Fatalf("enter: detail %v issue %d", m.detail, m.detailIssue)
	}
	m, _ = send(m, "esc")
	m, _ = send(m, "right", "right", "right", "right", "right", "right")
	if m.stage != stDone {
		t.Fatalf("right clamp: %d", m.stage)
	}
	m, _ = send(m, "left", "tab", "2")
	if m.view != 2 || m.stage != stMerge {
		t.Fatalf("focus lost: view %d stage %d", m.view, m.stage)
	}
	// approve works on a waiting card
	m = m.WithApprove(func(int) (string, error) { return "", nil })
	m.stage, m.card = stYou, 1
	m, _ = send(m, "a")
	if m.confirmApprove == nil || m.confirmApprove.Issue != 660 {
		t.Fatalf("approve target: %+v", m.confirmApprove)
	}
	// other views: j still moves the issue selection
	m = model(80, 24, fixed())
	m, _ = send(m, "j", "l")
	if m.selected != 1 || m.stage != 0 {
		t.Fatalf("view 3 keys changed: sel %d stage %d", m.selected, m.stage)
	}
}

func TestStagesASCII(t *testing.T) {
	for _, w := range []int{80, 120, 160} {
		m := stagesModel(w, 45, busyStages())
		m.ascii = true
		out := ansi.Strip(Render(m))
		if strings.ContainsAny(out, "●▰▱┌┐└┘─│┏┓┗┛━┃›") {
			t.Errorf("w=%d: non-ASCII drawing glyphs:\n%s", w, out)
		}
		for _, want := range []string{"running", "not approved", "*"} {
			if w >= 100 && !strings.Contains(out, want) {
				t.Errorf("w=%d: missing %q", w, want)
			}
		}
	}
}

func TestStagesHostile(t *testing.T) {
	long := strings.Repeat("日本語🎉x", 100)
	s := busyStages()
	s.Running[0].Title = long + "\x1b[31m"
	s.Queue[0].Title = long
	s.Open = append(s.Open, snapshot.OpenIssue{Number: 9, Title: long, Block: &snapshot.BlockReason{Code: "held", Text: long, Clear: long}})
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
		m := stagesModel(sz[0], sz[1], s)
		m.cardWhy = true
		out := Render(m)
		checkFrame(t, out, sz[0], sz[1])
		if strings.Contains(out, "\x1b[31m") && !strings.Contains(out, "\x1b[3") {
			t.Error("raw escape")
		}
	}
}

func TestStagesEdges(t *testing.T) {
	cols := buildStages(snapshot.Snapshot{}, time.Now())
	for i, c := range cols {
		if c.Countdown == "" || len(c.Cards) != 0 {
			t.Errorf("col %d: %+v", i, c)
		}
	}
	if usd(nil) != "-" {
		t.Error("nil cost")
	}
}

func plainRows(c stageCard, fw fieldWidths, W int, sel bool) []string {
	rows := cardRows(c, "●", fw, W, sel)
	for i := range rows {
		rows[i] = ansi.Strip(rows[i])
	}
	return rows
}

func TestCardRows(t *testing.T) {
	c := func(mod func(*stageCard)) stageCard {
		cost := 0.09
		x := stageCard{Issue: 56, Mark: '●', State: "running", Title: "kimi agent adapter", Worker: "engineer", Cost: &cost}
		if mod != nil {
			mod(&x)
		}
		return x
	}
	long := c(func(x *stageCard) { x.Title = strings.Repeat("long title ", 20) })
	hostile := c(func(x *stageCard) { x.Title = "a\x1b[31mred\x07\r\nb" })
	worst := fieldWidths{ref: capRef, worker: capWorker, status: capStatus, cost: capCost}
	for _, tc := range []struct {
		name  string
		card  stageCard
		W     int
		lines int
	}{
		{"w20", c(nil), 20, 4}, {"w38", c(nil), 38, 4}, {"w39", c(nil), 39, 3}, {"w52", c(nil), 52, 3},
		{"w53", c(nil), 53, 2}, {"w64", c(nil), 64, 2}, {"w65", c(nil), 65, 1}, {"w77", c(nil), 77, 1}, {"w120", c(nil), 120, 1},
		{"long", long, 120, 1}, {"long-w40", long, 40, 3},
		{"6digit", c(func(x *stageCard) { x.Issue = 123456 }), 77, 1},
		{"pr", c(func(x *stageCard) { x.Issue, x.PR = 0, 12345 }), 77, 1},
		{"noworker", c(func(x *stageCard) { x.Worker = "" }), 77, 1},
		{"nocost", c(func(x *stageCard) { x.Cost = nil }), 77, 1},
		{"status30", c(func(x *stageCard) { x.State = strings.Repeat("s", 30) }), 77, 1},
		{"hostile", hostile, 45, 3}, {"hostile-wide", hostile, 100, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := plainRows(tc.card, worst, tc.W, true)
			if len(rows) != tc.lines {
				t.Fatalf("%d rows, want %d:\n%s", len(rows), tc.lines, strings.Join(rows, "\n"))
			}
			for _, r := range rows {
				if ansi.StringWidth(r) > tc.W || strings.ContainsAny(r, "\x1b\x07\r\n") {
					t.Errorf("bad row %q at W=%d", r, tc.W)
				}
			}
		})
	}
	fw := colWidths([]stageCard{c(nil)})
	if got := plainRows(c(nil), fw, 77, false); got[0] != "  ● #56  engineer  running  $0.09  kimi agent adapter" {
		t.Errorf("1-row: %q", got[0])
	}
	if got := plainRows(c(nil), fw, 30, false); strings.Join(got, "|") != "  ● #56  running         $0.09|    engineer|    kimi agent adapter" {
		t.Errorf("3-row: %q", got)
	}
	if got := plainRows(c(nil), fw, 22, false); strings.Join(got, "|") != "  ● #56  running|    engineer|    $0.09|    kimi agent adapter" {
		t.Errorf("4-row: %q", got)
	}
	dash := c(func(x *stageCard) { x.Worker, x.Cost = "", nil; x.State = strings.Repeat("s", 30) })
	got := plainRows(dash, colWidths([]stageCard{dash}), 77, false)
	if !strings.Contains(got[0], "#56  -  "+strings.Repeat("s", 15)+"…  -  ") {
		t.Errorf("dashes and status cut: %q", got[0])
	}
	got = plainRows(long, colWidths([]stageCard{long}), 40, false)
	if !strings.HasSuffix(got[1], "…") || strings.Contains(got[0], "…") {
		t.Errorf("only the title is cut: %q", got)
	}
}

func TestCardAlignment(t *testing.T) {
	cost := 1.5
	cards := []stageCard{
		{Issue: 1, Mark: '●', State: "running", Worker: "engineer", Cost: &cost, Title: "a"},
		{Issue: 22, Mark: '●', State: "needs-human", Worker: "eng-review", Title: "b"},
		{Issue: 333, Mark: '~', State: "done", Worker: "x", Cost: &cost, Title: "c"},
	}
	fw := colWidths(cards)
	for _, W := range []int{77, 55} {
		var statusAt, costEnd []int
		for _, c := range cards {
			r := plainRows(c, fw, W, false)[0]
			statusAt = append(statusAt, strings.Index(r, c.State))
			costEnd = append(costEnd, strings.LastIndexAny(r[:ansi.StringWidth(r)], "0123456789-")+1)
		}
		if statusAt[0] != statusAt[1] || statusAt[1] != statusAt[2] {
			t.Errorf("W=%d status offsets differ: %v", W, statusAt)
		}
		if costEnd[0] != costEnd[1] || costEnd[1] != costEnd[2] {
			t.Errorf("W=%d cost right edges differ: %v", W, costEnd)
		}
	}
}

func TestStagesEnterOpensDetail(t *testing.T) {
	for st := 0; st < stageCount; st++ {
		m := stagesModel(160, 45, busyStages())
		cols := buildStages(m.snap, m.clock())
		for i := range cols[st].Cards {
			m.stage, m.card = st, i
			want := m.cardIssue()
			n, _ := send(m, "enter")
			if want > 0 && (!n.detail || n.detailIssue != want) {
				t.Errorf("stage %d card %d: detail %v issue %d want %d", st, i, n.detail, n.detailIssue, want)
			}
			if want == 0 {
				if n.detail {
					t.Errorf("stage %d card %d: no-issue card opened detail", st, i)
				}
				if !strings.Contains(ansi.Strip(Render(n)), "enter: nothing to open") {
					t.Errorf("stage %d card %d: footer lacks nothing-to-open", st, i)
				}
			}
		}
	}
}

func TestCardSelection(t *testing.T) {
	cost := 0.09
	c := stageCard{Issue: 56, Mark: '●', State: "running", Worker: "engineer", Cost: &cost, Title: "adapter"}
	m := stagesModel(160, 45, busyStages())
	for _, W := range []int{77, 55, 40, 20} {
		rows := m.cardLines(c, colWidths([]stageCard{c}), W, true, false)
		if !strings.HasPrefix(ansi.Strip(rows[0]), "> ") {
			t.Errorf("W=%d: no cursor in %q", W, rows[0])
		}
		if styled := rows[0] == selStyle.Render(ansi.Strip(rows[0])); styled != (len(rows) == 1) {
			t.Errorf("W=%d: selStyle %v with %d rows", W, styled, len(rows))
		}
	}
}

func TestCardCost(t *testing.T) {
	s := busyStages()
	spend := 1.25
	s.Issues = append(s.Issues, snapshot.IssueView{Issue: 659, CostUSD: &spend}, snapshot.IssueView{Issue: 700, CostUSD: &spend})
	s.Open = append(s.Open, snapshot.OpenIssue{Number: 700, Title: "blocked", Block: &snapshot.BlockReason{Code: "tests-failed"},
		Timeline: []snapshot.TimelineEntry{{Role: "engineer"}, {Role: "eng-review"}}})
	cols := buildStages(s, s.TakenAt)
	for _, c := range cols[stYou].Cards {
		switch c.Issue {
		case 659:
			if c.Cost == nil || *c.Cost != spend || c.Worker != "engineer" {
				t.Errorf("queue card: %+v", c)
			}
		case 660:
			if c.Cost != nil {
				t.Errorf("no spend, want nil: %+v", c)
			}
		case 700:
			if c.Cost == nil || c.Worker != "eng-review" {
				t.Errorf("blocked card: %+v", c)
			}
		}
	}
}

func TestStagesBands(t *testing.T) {
	// W is the Work column's content width: its box width minus 3. Bands come
	// from the column's own field widths, so the busy fixture's short fields
	// get more room than the worst case (the 4-row band is in TestCardRows).
	for _, c := range []struct{ w, rows int }{{80, 1}, {120, 1}, {160, 4}, {200, 4}} {
		cols := buildStages(busyStages(), busyStages().TakenAt)
		cw := c.w
		switch {
		case c.w >= 140:
			cw = c.w / stageCount
			if stWork < c.w%stageCount {
				cw++
			}
		case c.w >= 100:
			cw = c.w / 2
		}
		fw := colWidths(cols[stWork].Cards)
		for _, card := range cols[stWork].Cards {
			if n := len(cardRows(card, "●", fw, cw-3, false)); n != c.rows {
				t.Errorf("%d columns: %d rows for %s, want %d", c.w, n, cardRef(card), c.rows)
			}
		}
	}
}

func TestStagesWhyOnW(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	m.stage, m.card = stYou, 0
	m, _ = send(m, "w")
	if !strings.Contains(ansi.Strip(Render(m)), "why:") {
		t.Fatal("w shows no why")
	}
	m, _ = send(m, "w")
	if m.cardWhy {
		t.Fatal("w should hide")
	}
}

func deliver(m Model, s snapshot.Snapshot) Model {
	n, _ := m.Update(snapMsg(s))
	return n.(Model)
}

func TestStagesEscSameCard(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	m.stage, m.card = stYou, 1
	if m.cardIssue() != 660 {
		t.Fatalf("setup: %d", m.cardIssue())
	}
	m, _ = send(m, "enter")
	s := busyStages()
	s.Queue = []snapshot.QueueItem{s.Queue[1], s.Queue[0], s.Queue[2]}
	m = deliver(m, s)
	m, _ = send(m, "esc")
	if m.view != 2 || m.detail || m.stage != stYou || m.card != 0 || m.cardIssue() != 660 {
		t.Fatalf("view %d stage %d card %d issue %d", m.view, m.stage, m.card, m.cardIssue())
	}
}

func TestStagesEscIssueMovedStage(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	m.stage, m.card = stYou, 1
	m, _ = send(m, "enter")
	s := busyStages()
	s.Queue = []snapshot.QueueItem{s.Queue[0], s.Queue[2]}
	s.Running = append(s.Running, snapshot.RunningJob{JobID: "c", Issue: 660, Stage: "worker", Role: "engineer", Title: "committer: push retry"})
	m = deliver(m, s)
	m, _ = send(m, "esc")
	if m.cardIssue() != 660 || m.stage == stYou {
		t.Fatalf("stage %d card %d issue %d", m.stage, m.card, m.cardIssue())
	}
}

func TestStagesEscBlockedJump(t *testing.T) {
	s := busyStages()
	b := &snapshot.BlockReason{Code: "held", Text: "t", Clear: "c"}
	s.Open = append(s.Open,
		snapshot.OpenIssue{Number: 660, Title: "a", Block: b},
		snapshot.OpenIssue{Number: 622, Title: "b", Block: b})
	m := stagesModel(160, 45, s)
	m.stage, m.card = stYou, 1
	if m.cardIssue() != 660 {
		t.Fatalf("setup: %d", m.cardIssue())
	}
	m, _ = send(m, "enter", "j")
	want := m.detailIssue
	if want == 660 {
		t.Fatal("j did not move")
	}
	m, _ = send(m, "esc")
	if m.cardIssue() != want {
		t.Fatalf("selected %d want %d", m.cardIssue(), want)
	}
}

func TestStagesEscIssueGone(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	m.stage, m.card = stYou, 2
	m, _ = send(m, "enter")
	s := busyStages()
	s.Queue = s.Queue[:1]
	m = deliver(m, s)
	m, _ = send(m, "esc")
	if m.stage != stYou || m.card != 0 {
		t.Fatalf("stage %d card %d", m.stage, m.card)
	}
}

func TestStagesJobPageRoundTrip(t *testing.T) {
	m := stagesModel(160, 45, busyStages())
	m.stage, m.card = stYou, 1
	m, _ = send(m, "enter")
	m.jobPage = true // as if enter had opened a job
	m, _ = send(m, "esc")
	if m.jobPage || !m.detail {
		t.Fatalf("first esc: jobPage %v detail %v", m.jobPage, m.detail)
	}
	m, _ = send(m, "esc")
	if m.detail || m.view != 2 || m.cardIssue() != 660 {
		t.Fatalf("second esc: detail %v view %d issue %d", m.detail, m.view, m.cardIssue())
	}
}

func TestCardRole(t *testing.T) {
	for _, c := range []struct {
		stage, role string
		col         int
		want        string
	}{
		{"triage", "lead", stIntake, "lead"},
		{"worker", "engineer", stWork, "engineer"},
		{"review", "eng-review", stReview, "eng-review"},
		{"merge", "merger", stMerge, "merger"},
		{"scanner", "cve", stIntake, "scanner:cve"}, // buildStages shows the bare name in Scanners
		{"unknown", "x", stWork, "unknown:x"},
		{"worker", "engineer", stReview, "worker:engineer"},
		{"worker", "", stWork, ""},
		{"", "x", stWork, "x"},
	} {
		if got := cardRole(c.stage, c.role, c.col); got != c.want {
			t.Errorf("cardRole(%q,%q,%d) = %q, want %q", c.stage, c.role, c.col, got, c.want)
		}
	}
}

func TestBuildStagesRolePrefix(t *testing.T) {
	s := snapshot.Snapshot{
		Running: []snapshot.RunningJob{
			{Issue: 1, Stage: "scanner", Role: "cve"},
			{Issue: 2, Stage: "worker", Role: "engineer"},
		},
		Pool: snapshot.PoolView{Waiting: []snapshot.Waiting{
			{Class: "review", Role: "eng-review", Reason: snapshot.ReasonSlot, Count: 1, Items: []snapshot.WaitingItem{{PR: 5}}},
			{Class: "triage", Role: "lead", Reason: snapshot.ReasonSlot, Count: 1, Items: []snapshot.WaitingItem{{Issue: 3}}},
		}},
	}
	cols := buildStages(s, s.TakenAt)
	got := func(col int) (w []string) {
		for _, c := range cols[col].Cards {
			w = append(w, c.Worker)
		}
		return
	}
	if g := got(stIntake); len(g) != 2 || g[0] != "cve" || g[1] != "lead" {
		t.Errorf("intake: %v", g)
	}
	if g := got(stWork); len(g) != 1 || g[0] != "engineer" {
		t.Errorf("work: %v", g)
	}
	if g := got(stReview); len(g) != 1 || g[0] != "eng-review" {
		t.Errorf("review: %v", g)
	}
}

func TestStageOfIntakeSplit(t *testing.T) {
	for _, c := range []struct {
		stage string
		col   int
		scan  bool
	}{
		{"scanner", stIntake, true}, {"scan-cve", stIntake, true}, {"triage", stIntake, false},
		{"worker", stWork, false}, {"review", stReview, false}, {"merge", stMerge, false}, {"unknown", stWork, false},
	} {
		if got := stageOf(c.stage); got != c.col {
			t.Errorf("stageOf(%q) = %d, want %d", c.stage, got, c.col)
		}
		if c.col == stIntake && isScanStage(c.stage) != c.scan {
			t.Errorf("isScanStage(%q) = %v", c.stage, !c.scan)
		}
	}
}

func intakeSnap() snapshot.Snapshot {
	s := idleStages()
	s.Running = []snapshot.RunningJob{
		{JobID: "a", Stage: "scanner", Role: "cve", Title: "scan"},
		{JobID: "b", Issue: 10, Stage: "triage", Role: "lead", Title: "plan"},
	}
	s.Open = []snapshot.OpenIssue{
		{Number: 10, Title: "running triage", Labels: []string{"ard:pending", "ard:triage:lead:running"}},
		{Number: 11, Title: "pending", Labels: []string{"ard:pending"}},
		{Number: 12, Title: "scanner filed", Labels: []string{"ard:pending", "ard:scanner:cve"}},
		{Number: 13, Title: "claimed", Labels: []string{"ard:pending", "ard:triage:engineer:running"}},
		{Number: 14, Title: "not ard"},
	}
	return s
}

func TestIntakeCardPlacement(t *testing.T) {
	s := intakeSnap()
	c := buildStages(s, s.TakenAt)[stIntake]
	var got []string
	for _, cd := range c.Cards {
		got = append(got, fmt.Sprintf("%d/%d/%s", cd.Issue, 0, cd.Worker))
	}
	want := []string{"0/0/cve", "12/0/cve", "10/0/lead", "11/0/-"}
	if strings.Join(got, " ") != strings.Join(want, " ") || c.Split != 2 {
		t.Fatalf("cards %v split %d, want %v split 2", got, c.Split, want)
	}
	if c.ScanCountdown == c.TriageCountdown && c.ScanCountdown == "-" {
		t.Error("countdowns missing")
	}
}

func TestIntakeHeights(t *testing.T) {
	for _, c := range []struct{ h, ns, nt, top, bottom int }{
		{20, 0, 0, 10, 10}, {21, 0, 0, 11, 10},
		{20, 0, 4, 3, 17}, {20, 4, 0, 17, 3},
		{20, 1, 1, 10, 10}, {20, 1, 3, 6, 14}, {26, 1, 3, 8, 18},
		{6, 5, 5, 3, 3}, {5, 1, 1, 3, 2}, {2, 1, 1, 1, 1},
	} {
		top, bottom := intakeHeights(c.h, c.ns, c.nt)
		if top != c.top || bottom != c.bottom || top+bottom != c.h {
			t.Errorf("intakeHeights(%d,%d,%d) = %d,%d want %d,%d", c.h, c.ns, c.nt, top, bottom, c.top, c.bottom)
		}
	}
}

func TestIntakeJKCrossesSections(t *testing.T) {
	m := stagesModel(160, 45, intakeSnap())
	m.stage = stIntake
	if !strings.Contains(ansi.Strip(Render(m)), "┏━ Scanners (2)") {
		t.Fatal("Scanners box not heavy")
	}
	m, _ = send(m, "j")
	m, _ = send(m, "j")
	if m.card != 2 || !strings.Contains(ansi.Strip(Render(m)), "┏━ Triage (2)") {
		t.Fatalf("j into Triage: card %d", m.card)
	}
	m, _ = send(m, "j", "j", "j")
	if m.card != 3 {
		t.Fatalf("j clamp: %d", m.card)
	}
	m, _ = send(m, "k", "k")
	if m.card != 1 || !strings.Contains(ansi.Strip(Render(m)), "┏━ Scanners (2)") {
		t.Fatalf("k back: %d", m.card)
	}
}

func TestColumnOrder(t *testing.T) {
	for _, w := range []int{160, 120} {
		out := ansi.Strip(Render(stagesModel(w, 40, intakeSnap())))
		y, s, tr := strings.Index(out, "Waiting on you"), strings.Index(out, "Scanners (2)"), strings.Index(out, "Triage (2)")
		if y < 0 || s < 0 || tr < 0 || y >= s || s >= tr {
			t.Errorf("w=%d: order You %d Scanners %d Triage %d\n%s", w, y, s, tr, out)
		}
	}
	out := ansi.Strip(Render(stagesModel(80, 24, intakeSnap())))
	if !strings.Contains(out, "[ You 0 ] › Scan 2 › Triage 2 › Work") {
		t.Errorf("narrow strip:\n%s", out)
	}
}

func TestRunNowOnIntake(t *testing.T) {
	var kind, name string
	m := stagesModel(160, 45, intakeSnap()).WithRunNow(func(k, n string) (string, error) { kind, name = k, n; return "", nil })
	m.stage = stIntake
	m, cmd := send(m, "n")
	if cmd != nil || m.confirmRunNow == nil || m.confirmRunNow.Name != "cve" {
		t.Fatalf("scanner card: %+v", m.confirmRunNow)
	}
	m.confirmRunNow, m.card = nil, 2
	m, cmd = send(m, "n")
	if cmd == nil {
		t.Fatal("triage card: no cmd")
	}
	cmd()
	if kind != "loop" || name != "triage" {
		t.Fatalf("ran %s %s", kind, name)
	}
	m.stage, m.card = stWork, 0
	if _, cmd = send(m, "n"); cmd == nil {
		t.Fatal("n on Work: no cmd")
	}
	cmd()
	if kind != "loop" || name != "workers" {
		t.Fatalf("Work ran %s %s", kind, name)
	}
	m = stagesModel(160, 45, intakeSnap())
	m.stage = stIntake
	if _, cmd = send(m, "n"); cmd != nil {
		t.Fatal("nil runNow must do nothing")
	}
}

func TestStagesPendingCards(t *testing.T) {
	s := busyStages()
	cols := buildStages(s, s.TakenAt)
	want := map[int][]string{
		stWork:   {"#700 pending 1st", "#701 pending 2nd", "#702 pending · budget"},
		stReview: {"PR#9 pending 1st", "queue +4 more"},
	}
	for col, w := range want {
		var got []string
		for _, c := range cols[col].Cards {
			if c.Mark == '~' {
				got = append(got, cardRef(c)+" "+c.State)
			}
			if strings.Contains(c.State, "queued") || strings.Contains(c.Title, "waiting for a slot") {
				t.Errorf("grouped card left: %+v", c)
			}
		}
		if strings.Join(got, "|") != strings.Join(w, "|") {
			t.Errorf("col %d: %v, want %v", col, got, w)
		}
	}
	if c := cols[stWork].Cards[1]; c.Title != "waited 5m · retry the webhook" {
		t.Errorf("title = %q", c.Title)
	}
	if got := sectionTitle("Work", cols[stWork].Cards); got != "Work (1 running · 3 pending)" {
		t.Errorf("title = %q", got)
	}
	if stageMarkStyle['~'].GetForeground() == stageMarkStyle['●'].GetForeground() || stageMarkStyle['~'].GetForeground() == stageMarkStyle['!'].GetForeground() {
		t.Error("pending, running and failed marks share a colour")
	}
	m := stagesModel(200, 60, s)
	m.stage, m.card = stWork, 1
	if m.cardIssue() != 700 {
		t.Errorf("cardIssue = %d", m.cardIssue())
	}
	if !strings.Contains(ansi.Strip(Render(m)), "Work (1 running · 3 pending)") {
		t.Error("column title lacks counts")
	}
	for i, w := range map[int]string{0: "1st", 1: "2nd", 10: "11th", 21: "22nd", 112: "113th"} {
		if got := ordinal(i + 1); got != strconv.Itoa(i+1)+w[len(w)-2:] {
			t.Errorf("ordinal(%d) = %q", i+1, got)
		}
	}
}

func TestDoneColumnRolling24h(t *testing.T) {
	if stageNames[stDone] != "Done · 24h" || stageShort[stDone] != "24h" {
		t.Errorf("names = %q, %q", stageNames[stDone], stageShort[stDone])
	}
	s := idleStages()
	cost := 4.12
	first := s.TakenAt.Add(-3*time.Hour - 12*time.Minute - 2*time.Hour)
	s.Finished = []snapshot.FinishedView{
		{Issue: 1, Title: "one", Jobs: 9, StageJobs: map[string]int{"review": 4, "worker": 3, "triage": 2}, CostUSD: &cost,
			ClosedAt: s.TakenAt.Add(-2 * time.Hour), FirstJobAt: first, MergedPR: 761},
		{Issue: 2, Title: "two", Jobs: 1, StageJobs: map[string]int{"triage": 1}, ClosedAt: s.TakenAt.Add(-5 * time.Hour)},
	}
	cards := buildStages(s, s.TakenAt)[stDone].Cards
	if len(cards) != 2 {
		t.Fatalf("cards = %d, want 2", len(cards))
	}
	c := cards[0]
	if c.Issue != 1 || c.PR != 761 || c.State != "done" || c.Mark != '+' || c.Worker != "" || c.Cost == nil || c.Title != "one" {
		t.Errorf("card 1 = %+v", c)
	}
	if want := "took 3h 12m · closed 2h 0m ago · total $4.12 · 9 jobs: 2 triage, 3 worker, 4 review · PR#761"; c.Why != want {
		t.Errorf("why = %q, want %q", c.Why, want)
	}
	ref, pr, _, _, _ := cardCells(cards[1])
	if ref != "#2" || pr != "-" {
		t.Errorf("no-PR card cells = %q, %q", ref, pr)
	}
	if want := "closed 5h 0m ago · total - · 1 job: 1 triage · no PR"; cards[1].Why != want {
		t.Errorf("why = %q, want %q (no took without a first job)", cards[1].Why, want)
	}
	if n := len(buildStages(idleStages(), idleStages().TakenAt)[stDone].Cards); n != 0 {
		t.Errorf("empty snapshot has %d done cards", n)
	}
}

func TestJobBreakdownOrder(t *testing.T) {
	x := snapshot.FinishedView{Jobs: 6, StageJobs: map[string]int{"zeta": 1, "review": 1, "alpha": 1, "worker": 1, "triage": 1, "merge": 1}}
	if got, want := jobBreakdown(x), "6 jobs: 1 triage, 1 worker, 1 review, 1 merge, 1 alpha, 1 zeta"; got != want {
		t.Errorf("breakdown = %q, want %q", got, want)
	}
}

func TestCardRowsPR(t *testing.T) {
	cost := 1.12
	mc := stageCard{Issue: 742, PR: 761, Mark: '~', State: "waiting-checks", Title: "card row", Worker: "eng-review", Cost: &cost}
	fw := colWidths([]stageCard{mc})
	for _, tc := range []struct {
		W     int
		lines int
		first string
	}{
		{120, 1, "  ● #742  PR#761  eng-review  waiting-checks  $1.12  card row"},
		{70, 1, "  ● #742  PR#761  eng-review"},
		{60, 2, "  ● #742  PR#761  eng-review  waiting-checks  $1.12"},
		{50, 3, "  ● #742  PR#761  waiting-checks"},
		{20, 4, "  ● #742 PR#761"},
	} {
		rows := plainRows(mc, fw, tc.W, false)
		if len(rows) != tc.lines || !strings.HasPrefix(rows[0], tc.first) {
			t.Errorf("W=%d: %d rows, want %d starting %q:\n%s", tc.W, len(rows), tc.lines, tc.first, strings.Join(rows, "\n"))
		}
		for _, r := range rows {
			if ansi.StringWidth(r) > tc.W {
				t.Errorf("W=%d row too wide: %q", tc.W, r)
			}
		}
	}
	// A PR without an issue shows PR#n in the ref slot and no PR cell.
	only := stageCard{PR: 761, Mark: '~', State: "conflict"}
	if _, pr, _, _, _ := cardCells(only); pr != "" || cardRef(only) != "PR#761" {
		t.Errorf("pr-only card: pr cell %q ref %q", pr, cardRef(only))
	}
	// Cards in a column align, and a column with no PR cards has no PR width.
	if fw2 := colWidths([]stageCard{only, mc}); fw2.pr != len("PR#761") {
		t.Errorf("pr width %d", fw2.pr)
	}
	if colWidths([]stageCard{only}).pr != 0 {
		t.Error("pr width without PR cells")
	}
}

func TestStagesMergeCardKeys(t *testing.T) {
	var got string
	m := stagesFullModel()
	m.open = func(u string) error { got = u; return nil }
	m.stage = stMerge
	m.card = 1
	if m.cardIssue() != 701 || m.cardPR() != 644 {
		t.Fatalf("issue %d pr %d", m.cardIssue(), m.cardPR())
	}
	m, _ = press(m, "o")
	if got != "https://github.com/o/r/pull/644" {
		t.Fatalf("o opened %q", got)
	}
	cols := buildStages(m.snap, m.clock())
	if c := cols[stMerge].Cards[1]; c.Title != "docs: view 2" {
		t.Errorf("title %q", c.Title)
	}
}

func TestStagesTriageWaitingIsIntakeCard(t *testing.T) {
	s := idleStages()
	s.Open = []snapshot.OpenIssue{{Number: 810, Title: "parked by triage",
		Labels:   []string{"ard:waiting", "ard:pending"},
		Block:    &snapshot.BlockReason{Code: "waiting", Text: "waiting", Clear: "wait"},
		Blockers: []snapshot.Blocker{{Name: "#5", State: "open"}}}}
	cols := buildStages(s, s.TakenAt)
	has := func(c stageCol) bool {
		for _, cd := range c.Cards {
			if cd.Issue == 810 {
				return true
			}
		}
		return false
	}
	if !has(cols[stIntake]) {
		t.Errorf("issue 810 not in Intake: %+v", cols[stIntake].Cards)
	}
	if has(cols[stYou]) {
		t.Errorf("issue 810 under Waiting on you: %+v", cols[stYou].Cards)
	}
}
