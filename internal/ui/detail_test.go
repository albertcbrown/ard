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

func detailSnap() snapshot.Snapshot {
	t0 := time.Date(2026, 12, 10, 2, 28, 4, 0, time.UTC)
	c := 1.23
	one := func(stage, role, status, cause string) snapshot.TimelineEntry {
		return snapshot.TimelineEntry{Stage: stage, Role: role, Status: status, Attempt: 1, Cause: cause, CostUSD: &c}
	}
	blk := func(code string) *snapshot.BlockReason {
		for _, g := range snapshot.Glossary {
			if g.Code == code {
				g := g
				return &g
			}
		}
		return &snapshot.BlockReason{Code: code}
	}
	s := snapshot.Snapshot{
		TakenAt:     t0,
		SessionFrom: t0.Add(-time.Hour),
		Spend:       snapshot.SpendView{Session: snapshot.SpendPeriod{Period: snapshot.PeriodSession, USD: 2.5, Any: true}},
		Ticks:       []snapshot.TickView{{Loop: "worker", Count: 3, NextAt: t0.Add(150 * time.Second)}},
		Queued:      []snapshot.QueuedETAView{{Class: "worker", Role: "engineer", ETA: snapshot.ETA{Known: true, At: t0.Add(15 * time.Minute)}}},
		Open: []snapshot.OpenIssue{
			{Number: 1, Title: "needs human", Labels: []string{"ard:needs-human", "ard:approved"}, Block: blk("needs-human"),
				Timeline: []snapshot.TimelineEntry{one("worker", "engineer", "failed", "gave up")},
				Closeout: snapshot.Closeout{Phase: "done", Status: "failed", Reason: "gave up: the tests need a database"}},
			{Number: 2, Title: "diff guard hold", Labels: []string{"ard:needs-human"}, Block: blk("diff-guard"),
				Timeline: []snapshot.TimelineEntry{one("worker", "engineer", "held", "diff guard: protected path deploy/")},
				Closeout: snapshot.Closeout{Phase: "done", Status: "held", Reason: "diff guard: protected path deploy/"}},
			{Number: 3, Title: "review failed", Labels: []string{"ard:review:eng-review:failed"}, Block: &snapshot.BlockReason{Code: "review failed", Text: "The eng-review job failed before a verdict.", Clear: "remove the failed label to re-run the review"},
				Timeline: []snapshot.TimelineEntry{one("worker", "engineer", "done", ""), one("review", "eng-review", "failed", "turn cap")}},
			{Number: 4, Title: "tests failed", Labels: []string{"ard:tests:failed"}, Block: blk("tests-failed"),
				Timeline: []snapshot.TimelineEntry{one("worker", "engineer", "done", "")}},
			{Number: 6, Title: "checks pending", Labels: []string{"ard:approved"}, Block: blk("checks-pending")},
		},
		Queue: []snapshot.QueueItem{{Issue: 5, Title: "not approved", Role: "engineer", PlanURL: "https://example.test/plan.md"}},
		Issues: []snapshot.IssueView{
			{Issue: 1, State: "worker:engineer failed", Jobs: 2, CostUSD: &c, Period: snapshot.PeriodTotal},
			{Issue: 2, State: "worker:engineer failed", Jobs: 2, CostUSD: &c, Period: snapshot.PeriodTotal},
		},
		NeedsYou: []snapshot.NeedsItem{{Code: "needs-human", Issue: 1, Title: "needs human", Text: "The worker asked for a human.", Clear: "answer on the issue, then remove ard:needs-human"}},
	}
	return s
}

var detailFixtures = []struct {
	name string
	n    int
}{{"needs-human", 1}, {"diff-guard-hold", 2}, {"review-failed", 3}, {"tests-failed", 4}, {"not-approved", 5}, {"checks-pending", 6}}

func detailModel(w, h, n int) Model {
	m := model(w, h, detailSnap())
	m.detail, m.detailIssue = true, n
	return m
}

func TestDetailGolden(t *testing.T) {
	for _, f := range detailFixtures {
		for _, sz := range [][2]int{{80, 24}, {160, 45}} {
			name := fmt.Sprintf("detail-%s-%dx%d", f.name, sz[0], sz[1])
			t.Run(name, func(t *testing.T) {
				out := Render(detailModel(sz[0], sz[1], f.n))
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

func TestDetailEscRestores(t *testing.T) {
	m := model(160, 45, detailSnap())
	m.view, m.selected = 3, 1 // views 1, 2 and 5 use enter themselves (#670, #671, #674)
	m.snap.Issues = append(m.snap.Issues, snapshot.IssueView{Issue: 9}, snapshot.IssueView{Issue: 10})
	m, _ = send(m, "enter")
	if !m.detail || m.detailIssue != 2 {
		t.Fatalf("detail=%v issue=%d", m.detail, m.detailIssue)
	}
	m, _ = send(m, "3", "tab")
	if m.view != 3 {
		t.Error("view keys must be inert in the detail")
	}
	m, _ = press(m, "esc")
	if m.detail || m.view != 3 || m.selected != 1 {
		t.Errorf("detail=%v view=%d selected=%d", m.detail, m.view, m.selected)
	}
}

func TestDetailEnterNoIssue(t *testing.T) {
	m := model(80, 24, snapshot.Snapshot{})
	m, _ = send(m, "enter")
	if m.detail {
		t.Error("no issue, no detail")
	}
}

func TestDetailSanitizes(t *testing.T) {
	m := detailModel(160, 45, 1)
	evil := "x\x1b[31mred\x1b]0;title\x07 \u202eRTL\u009b1m end"
	m.snap.Open[0].Title = evil
	m.snap.Open[0].Block.Text = evil
	m.snap.Open[0].Closeout.Reason = evil
	m.snap.Open[0].Labels = []string{evil}
	out := Render(m)
	for _, bad := range []string{"\x1b]", "\x07", "\u202e", "\u009b", "\x1b[31m"} {
		if strings.Contains(out, bad) {
			t.Errorf("output holds %q", bad)
		}
	}
	if !strings.Contains(out, "Written by ard.") {
		t.Error("no quote footer")
	}
}

func TestDetailNoRerunKeys(t *testing.T) {
	m := detailModel(160, 45, 1)
	before := Render(m)
	n, cmd := send(m, "R", "U")
	if cmd != nil || Render(n) != before || n.confirmApprove != nil {
		t.Error("R and U must do nothing")
	}
	if f := m.footer(); strings.Contains(f, "R ") || strings.Contains(f, "U ") {
		t.Errorf("footer lists R/U: %s", f)
	}
}

func TestDetailOpenAndNext(t *testing.T) {
	var opened []string
	m := detailModel(160, 45, 1)
	m.open = func(u string) error { opened = append(opened, u); return nil }
	m, _ = send(m, "o", "j", "o")
	if len(opened) != 2 || opened[0] != "https://github.com/o/r/issues/1" || opened[1] != "https://github.com/o/r/issues/2" {
		t.Errorf("opened %v", opened)
	}
	m, _ = send(m, "k", "k")
	if m.detailIssue != 6 {
		t.Errorf("k wraps to %d", m.detailIssue)
	}
}

func TestDetailEdges(t *testing.T) {
	m := detailModel(80, 24, 99)
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "no longer open") {
		t.Errorf("closed issue:\n%s", out)
	}
	m, _ = press(m, "esc")
	if m.detail {
		t.Error("esc must leave")
	}
	d := detailModel(30, 5, 1)
	if out := ansi.Strip(Render(d)); !strings.Contains(out, "terminal too small") {
		t.Error("too small")
	}
	e := detailModel(160, 45, 4)
	e.snap.Open[3].Timeline[0].CostUSD = nil
	e.snap.Issues = nil
	e.snap.SessionFrom = time.Time{}
	if out := ansi.Strip(Render(e)); strings.Contains(out, "$0") || !strings.Contains(out, "this session (all issues) -") {
		t.Errorf("nil costs:\n%s", out)
	}
}

func TestDetailFinishedBlock(t *testing.T) {
	s := detailSnap()
	cost := 4.12
	s.Finished = []snapshot.FinishedView{{Issue: 742, Title: "card row", Jobs: 3, StageJobs: map[string]int{"triage": 1, "worker": 2},
		CostUSD: &cost, ClosedAt: s.TakenAt.Add(-2 * time.Hour), FirstJobAt: s.TakenAt.Add(-5*time.Hour - 12*time.Minute), MergedPR: 761}}
	m := model(160, 45, s)
	m.detail, m.detailIssue = true, 742
	out := ansi.Strip(strings.Join(renderDetail(m, 30), "\n"))
	for _, want := range []string{"closed", "2h 0m ago", "took 3h 12m", "$4.12", "3 jobs: 1 triage, 2 worker", "PR #761", "card row", "closed-issue cache"} {
		if !strings.Contains(out, want) {
			t.Errorf("detail lacks %q:\n%s", want, out)
		}
	}
}

func TestOpenText(t *testing.T) {
	tests := []struct {
		name  string
		block *snapshot.BlockReason
		want  string
	}{
		{"not blocked", nil, "open · not blocked"},
		{"waiting", &snapshot.BlockReason{Code: snapshot.BlockWaiting}, "open · waiting"},
		{"needs human", &snapshot.BlockReason{Code: snapshot.BlockNeedsHuman}, "open · blocked (" + snapshot.BlockNeedsHuman + ")"},
		{"empty code", &snapshot.BlockReason{}, "open · blocked ()"},
		{"escape in code", &snapshot.BlockReason{Code: "x\x1b[31my"}, "open · blocked (xy)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := openText(tt.block); got != tt.want {
				t.Errorf("openText = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestQueueText(t *testing.T) {
	cases := []struct {
		oi   *snapshot.OpenIssue
		want string
	}{
		{nil, ""},
		{&snapshot.OpenIssue{}, ""},
		{&snapshot.OpenIssue{QueuePos: 1}, " · merge queue #1 (head)"},
		{&snapshot.OpenIssue{QueuePos: 2}, " · merge queue #2"},
	}
	for _, c := range cases {
		if got := queueText(c.oi); got != c.want {
			t.Errorf("queueText(%+v) = %q, want %q", c.oi, got, c.want)
		}
	}
}
