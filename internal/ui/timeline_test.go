package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func utf8Env(k string) string {
	if k == "LANG" {
		return "en_US.UTF-8"
	}
	return ""
}

func asciiEnv(k string) string {
	if k == "LANG" {
		return "C"
	}
	return ""
}

func tlModel(w, h int, s snapshot.Snapshot) Model {
	m := model(w, h, s)
	m.view = 4
	m.env = utf8Env
	return m
}

func tlIdle() snapshot.Snapshot {
	t0 := time.Date(2026, 12, 9, 2, 34, 8, 0, time.UTC)
	return snapshot.Snapshot{
		TakenAt: t0, DayFrom: t0.Truncate(24 * time.Hour),
		Pool:  snapshot.PoolView{Max: 3},
		Ticks: []snapshot.TickView{{Loop: "triage", NextAt: t0.Add(2*time.Minute + 5*time.Second)}},
	}
}

func tlBusy() snapshot.Snapshot {
	s := tlIdle()
	t0 := s.TakenAt
	f := 1.06
	s.Pool.Used = 2
	s.Running = []snapshot.RunningJob{
		{Issue: 414, PR: 628, Stage: "worker", Role: "engineer", Elapsed: 4 * time.Minute, Timeout: time.Hour, LiveCostUSD: &f, ETA: snapshot.ETA{At: t0.Add(6 * time.Minute), Known: true}},
		{Issue: 0, Stage: "scanner", Role: "cve", Elapsed: 90 * time.Second},
	}
	s.Ticks = append(s.Ticks,
		snapshot.TickView{Loop: "workers", NextAt: t0.Add(40 * time.Second)},
		snapshot.TickView{Loop: "merger", Active: true},
		snapshot.TickView{Loop: "scan", NextAt: t0.Add(25 * time.Minute)},
		snapshot.TickView{Loop: "review", Backoff: true, NextAt: t0.Add(4 * time.Minute)})
	s.Queued = []snapshot.QueuedETAView{{Role: "reviewer", Count: 1, NextTick: t0.Add(40 * time.Second), Median: 3 * time.Minute, MedianOK: true, ETA: snapshot.ETA{At: t0.Add(5 * time.Minute), Known: true}}}
	s.Limits.Windows = []snapshot.WindowView{{Window: "5h", Utilization: 0.42, ResetsAt: t0.Add(2 * time.Hour)}, {Window: "7d", Utilization: 0.8, ResetsAt: t0.Add(40 * time.Hour)}}
	s.Spend = snapshot.SpendView{RepoUSD: 1.06, RepoCap: 50, Today: snapshot.SpendPeriod{USD: 1.06, Any: true}, Session: snapshot.SpendPeriod{USD: 0.5, Any: true}}
	s.Paused = []snapshot.PausedETA{{Kind: snapshot.PausedLimit, Family: "opus", At: t0.Add(3 * time.Hour)}}
	s.Queue = []snapshot.QueueItem{{Issue: 7}}
	s.Open = []snapshot.OpenIssue{
		{Number: 7, Title: "Needs a plan", Block: &snapshot.BlockReason{Code: "approval", Text: "waiting for ard:approved", Clear: "add ard:approved"}},
		{Number: 9, Title: "Broken build", Block: &snapshot.BlockReason{Code: "needs-human", Text: "agent gave up", Clear: "fix by hand"}},
		{Number: 11, Title: "Checks running", Block: &snapshot.BlockReason{Code: "checks_pending", Text: "CI is pending", Clear: "wait"}},
		{Number: 12, Title: "free"},
	}
	s.NeedsYou = []snapshot.NeedsItem{{Code: "host-untrusted", Title: "host", Text: "untrusted", Clear: "use a container"}}
	return s
}

func TestTimelineGolden(t *testing.T) {
	for name, s := range map[string]snapshot.Snapshot{"idle": tlIdle(), "busy": tlBusy()} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
			n := fmt.Sprintf("timeline-%s-%dx%d", name, sz[0], sz[1])
			t.Run(n, func(t *testing.T) {
				out := Render(tlModel(sz[0], sz[1], s))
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

func TestTimelineBreakpoints(t *testing.T) {
	for w, want := range map[int]string{99: "+5 min", 100: "Jobs\n", 139: "Jobs\n", 140: "Jobs (2)"} {
		out := ansi.Strip(Render(tlModel(w, 45, tlBusy())))
		if !strings.Contains(out, want) && !strings.Contains(out, strings.TrimSuffix(want, "\n")) {
			t.Errorf("width %d: missing %q", w, want)
		}
		checkFrame(t, Render(tlModel(w, 45, tlBusy())), w, 45)
	}
	if strings.Contains(ansi.Strip(Render(tlModel(139, 45, tlBusy()))), "Jobs (2)") {
		t.Error("139 must not use the wide layout")
	}
	if strings.Contains(ansi.Strip(Render(tlModel(100, 45, tlBusy()))), "+5 min") {
		t.Error("100 must not use the narrow layout")
	}
}

func TestTimelineASCIIFallback(t *testing.T) {
	m := tlModel(160, 45, tlBusy())
	m.env = asciiEnv
	for _, l := range renderTimeline(m, 42) {
		for _, r := range ansi.Strip(l) {
			if r > 0x7f {
				t.Fatalf("non-ASCII %q in %q", r, l)
			}
		}
	}
	m.env = utf8Env
	if !strings.Contains(strings.Join(renderTimeline(m, 42), "\n"), "◆") {
		t.Error("UTF-8 should draw diamonds")
	}
}

func TestTimelineKeys(t *testing.T) {
	m := tlModel(120, 40, tlBusy())
	m, _ = press(m, "k")
	if m.tlSel != 0 {
		t.Errorf("k at top: %d", m.tlSel)
	}
	for i := 0; i < 9; i++ {
		m, _ = press(m, "j")
	}
	if m.tlSel != 3 { // 3 open + 1 needs-you
		t.Errorf("j clamp: %d", m.tlSel)
	}
	m, _ = press(m, "enter")
	if !m.tlWhy || !strings.Contains(ansi.Strip(Render(m)), "why: untrusted -> use a container") {
		t.Error("enter should open the why line")
	}
	m, _ = press(m, "enter")
	if m.tlWhy {
		t.Error("enter should close")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "esc")
	if m.tlWhy {
		t.Error("esc should close")
	}
	bs := tlBusy()
	bs.Issues = []snapshot.IssueView{{Issue: 1}, {Issue: 2}}
	v3 := tlModel(120, 40, bs)
	v3.view = 3
	v3, _ = press(v3, "j")
	v3, _ = press(v3, "enter")
	if v3.selected != 1 || v3.tlSel != 0 || v3.tlWhy {
		t.Error("view 3 keys changed")
	}
}

func TestTimelineStatusMarksNotColourOnly(t *testing.T) {
	out := ansi.Strip(strings.Join(renderTimeline(tlModel(160, 45, tlBusy()), 42), "\n"))
	for _, w := range []string{"! blocked", "? approval", "~ waiting", "● running"} {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q", w)
		}
	}
}

func TestTimelineEdges(t *testing.T) {
	// Empty snapshot, zero NextAt, far reset, hostile titles, odd pools.
	s := stress(tlBusy())
	long := strings.Repeat("日本語🎉x", 100)
	s.Open[0].Title = long
	s.Ticks[0].NextAt = time.Time{}
	s.Limits.Windows[0].ResetsAt = s.TakenAt.Add(100 * time.Hour)
	s.Running[0].Elapsed = 48 * time.Hour
	s.Running[1].Elapsed = -time.Hour
	s.Running[1].ETA = snapshot.ETA{At: s.TakenAt.Add(-time.Hour), Known: true}
	s.Paused = append(s.Paused, snapshot.PausedETA{Kind: snapshot.PausedBudget, At: s.TakenAt.Add(-time.Hour)})
	s.Pause = []snapshot.PauseView{{Loop: "triage", Reason: controller.ReasonLabel}}
	for _, mx := range []int{0, 16} {
		s.Pool.Max = mx
		for _, sz := range [][2]int{{80, 24}, {100, 30}, {140, 45}, {20, 8}} {
			checkFrame(t, Render(tlModel(sz[0], sz[1], s)), sz[0], sz[1])
		}
	}
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}, {19, 7}} {
		checkFrame(t, Render(tlModel(sz[0], sz[1], snapshot.Snapshot{})), sz[0], sz[1])
	}
	out := ansi.Strip(strings.Join(renderTimeline(tlModel(160, 45, snapshot.Snapshot{}), 42), "\n"))
	if !strings.Contains(out, "paused work: none") {
		t.Error("empty snapshot should say no paused work")
	}
}
