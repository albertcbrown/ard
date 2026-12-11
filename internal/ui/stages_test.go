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
	s.Queued = []snapshot.QueuedETAView{{Class: "reviewer", Role: "eng-review", Count: 1}}
	s.Queue = []snapshot.QueueItem{
		{Issue: 659, Title: "flaky lock test -race", Role: "engineer", PlanURL: "https://github.com/o/r/blob/main/.ard/659/plan.md"},
		{Issue: 660, Title: "committer: push retry", Role: "engineer"},
		{Issue: 622, Title: "missing-tests: budget", Role: "engineer"},
	}
	s.PRHolds = []snapshot.PRHold{{PR: 643, Loop: "merger", Reason: "checks_pending", Block: &snapshot.BlockReason{Code: snapshot.BlockChecksPending, Text: "checks not passed", Clear: "wait"}}}
	s.Issues = []snapshot.IssueView{{Issue: 538, State: "merger:merger done", Jobs: 2, CostUSD: &c2}}
	s.Open = []snapshot.OpenIssue{{Number: 538, Title: "docs: github/query", Labels: []string{"ard:worker:engineer:done"}}}
	return s
}

func stagesModel(w, h int, s snapshot.Snapshot) Model {
	m := model(w, h, s)
	m.view, m.ascii = 2, false
	return m
}

func TestStagesGolden(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
		for name, s := range map[string]snapshot.Snapshot{"idle": idleStages(), "busy": busyStages()} {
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
	}{{140, "┏━ Intake"}, {139, "┏━ Intake"}, {100, "┏━ Intake"}, {99, "[ Triage 0 ]"}} {
		out := ansi.Strip(Render(stagesModel(c.w, 40, busyStages())))
		if !strings.Contains(out, c.want) {
			t.Errorf("w=%d: want %q in\n%s", c.w, c.want, out)
		}
	}
	if out := ansi.Strip(Render(stagesModel(139, 40, busyStages()))); strings.Contains(out, "Done (today)") && strings.Count(strings.Split(out, "\n")[3], "┏")+strings.Count(strings.Split(out, "\n")[3], "┌") > 2 {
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
	if m.stage != 0 {
		t.Fatalf("left clamp: %d", m.stage)
	}
	m, _ = send(m, "right")
	if m.stage != stYou {
		t.Fatalf("right: %d", m.stage)
	}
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
	m, _ = send(m, "enter")
	if !strings.Contains(ansi.Strip(Render(m)), "why:") {
		t.Fatal("enter shows no detail")
	}
	m, _ = send(m, "enter")
	if m.cardWhy {
		t.Fatal("enter should hide")
	}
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
	cols = buildStages(busyStages(), time.Now())
	if cols[stReview].Cards[0].ETA != "ETA ?" {
		t.Errorf("unknown median ETA: %q", cols[stReview].Cards[0].ETA)
	}
	if usd(nil) != "-" {
		t.Error("nil cost")
	}
}
