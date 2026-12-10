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

func calmIdle() snapshot.Snapshot {
	t0 := time.Date(2026, 12, 10, 2, 28, 4, 0, time.UTC)
	return snapshot.Snapshot{
		TakenAt: t0,
		Pool:    snapshot.PoolView{Max: 3},
		Idle:    snapshot.Idle{Code: snapshot.IdleWaitingOnYou, Text: "Nothing is approved to work on. 4 issues are waiting on you."},
		Ticks: []snapshot.TickView{
			{Loop: "triage", NextAt: t0.Add(52 * time.Second)},
			{Loop: "workers", NextAt: t0.Add(85 * time.Second)},
		},
		NeedsYou: []snapshot.NeedsItem{
			{Code: "approval", Issue: 659, Title: "flaky lock test", Text: "plan ready, not approved", Clear: "add ard:approved"},
			{Code: "needs-human", Issue: 56, Title: "kimi agent adapter", Text: "The diff guard held the worker.", Clear: "land the change, then remove ard:needs-human"},
			{Code: "failed", Issue: 240, Title: "limits notices", Text: "review job failed (turn cap)", Clear: "fix and re-label"},
		},
		PRHolds: []snapshot.PRHold{{PR: 662, Loop: "merger", Reason: "checks_pending"}},
		Spend:   snapshot.SpendView{Session: snapshot.SpendPeriod{Period: snapshot.PeriodSession, USD: 1.03, Any: true}},
	}
}

func calmBusy() snapshot.Snapshot {
	s := calmIdle()
	s.Idle = snapshot.Idle{}
	s.Pool.Used = 2
	s.Running = []snapshot.RunningJob{
		{Issue: 414, Stage: "worker", Role: "engineer", Elapsed: 5 * time.Minute},
		{Stage: "scan", Role: "lint", Elapsed: time.Minute},
	}
	return s
}

func calmModel(w, h int, s snapshot.Snapshot) Model {
	m := model(w, h, s)
	m.view = 5
	return m
}

func TestCalmGolden(t *testing.T) {
	for _, fx := range []struct {
		name string
		s    snapshot.Snapshot
	}{{"idle", calmIdle()}, {"busy", calmBusy()}} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 45}} {
			name := fmt.Sprintf("calm-%s-%dx%d", fx.name, sz[0], sz[1])
			t.Run(name, func(t *testing.T) {
				out := Render(calmModel(sz[0], sz[1], fx.s))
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

func TestCalmOldestBlock(t *testing.T) {
	it, ok := oldestBlock(calmIdle())
	if !ok || it.Issue != 56 {
		t.Fatalf("oldest = %+v, %v", it, ok)
	}
	out := ansi.Strip(Render(calmModel(160, 45, calmIdle())))
	if !strings.Contains(out, "! #56") || !strings.Contains(out, "#240") || !strings.Contains(out, "#659") {
		t.Errorf("card and lists missing:\n%s", out)
	}
	if _, ok := oldestBlock(snapshot.Snapshot{}); ok {
		t.Error("empty snapshot has a block")
	}
}

func TestCalmKeys(t *testing.T) {
	var opened []string
	m := calmModel(120, 40, calmIdle())
	m.open = func(u string) error { opened = append(opened, u); return nil }
	m = pressKey(m, "k")
	if m.calmSel != 0 {
		t.Fatalf("k went below 0: %d", m.calmSel)
	}
	m = pressKey(m, "j")
	if !strings.Contains(ansi.Strip(Render(m)), "! #240") {
		t.Error("j did not move the card")
	}
	m = pressKey(m, "j")
	m = pressKey(m, "j")
	if m.calmSel != 2 {
		t.Fatalf("j did not clamp: %d", m.calmSel)
	}
	m = pressKey(m, "o")
	if len(opened) != 1 || !strings.HasSuffix(opened[0], "/issues/659") {
		t.Errorf("o opened %v", opened)
	}
	m = pressKey(m, "enter")
	if !m.calmOpen || !strings.Contains(ansi.Strip(Render(m)), "esc: collapse") {
		t.Error("enter did not expand")
	}
	m = pressKey(m, "esc")
	if m.calmOpen {
		t.Error("esc did not collapse")
	}
	m.snap.NeedsYou = m.snap.NeedsYou[:1]
	m, _ = press(m, "j")
	if got := m.selectedIssue(); got == 0 {
		t.Error("selection lost")
	}
	Render(m)
}

func TestCalmBreakpoints(t *testing.T) {
	s := calmIdle()
	for w, want := range map[int]string{139: "Also waiting on you", 140: "Also waiting on you", 99: "wait on you", 100: "Waiting on others"} {
		out := ansi.Strip(Render(calmModel(w, 45, s)))
		if !strings.Contains(out, want) {
			t.Errorf("w=%d lacks %q", w, want)
		}
	}
	wide := strings.Split(ansi.Strip(Render(calmModel(140, 45, s))), "\n")
	mid := strings.Split(ansi.Strip(Render(calmModel(139, 45, s))), "\n")
	if !strings.HasPrefix(wide[4], strings.Repeat(" ", 30)) || strings.HasPrefix(mid[4], strings.Repeat(" ", 30)) {
		t.Error("indent does not switch at 140")
	}
	if strings.Contains(ansi.Strip(Render(calmModel(99, 45, s))), "Next ticks") {
		t.Error("narrow layout at 99 shows wide sections")
	}
}

func TestCalmASCII(t *testing.T) {
	m := calmModel(120, 40, calmBusy())
	m.ascii = true
	out := ansi.Strip(Render(m))
	if strings.ContainsAny(out, "●○╭╮╰╯│─▲→") {
		t.Errorf("ascii output has fancy glyphs:\n%s", out)
	}
	m.ascii = false
	if !strings.Contains(ansi.Strip(Render(m)), "╭") {
		t.Error("utf-8 output lost the card border")
	}
}

func TestCalmEdges(t *testing.T) {
	out := ansi.Strip(Render(calmModel(80, 24, snapshot.Snapshot{})))
	checkFrame(t, out, 80, 24)
	if strings.Contains(out, "Do next") || !strings.Contains(out, "idle") {
		t.Errorf("empty snapshot:\n%s", out)
	}
	for _, sz := range [][2]int{{18, 8}, {80, 24}, {160, 45}} {
		s := stress(calmBusy())
		s.NeedsYou = append(s.NeedsYou, snapshot.NeedsItem{Code: "failed", Issue: 3, Title: "\x1b[31m" + strings.Repeat("日本語🎉", 100), Text: "x\x1b]0;pwn\x07", Clear: strings.Repeat("y", 500)})
		for _, open := range []bool{false, true} {
			m := calmModel(sz[0], sz[1], s)
			m.calmOpen = open
			out := Render(m)
			checkFrame(t, out, sz[0], sz[1])
			if strings.Contains(out, "pwn") || strings.Contains(out, "\x1b]") {
				t.Error("escape leaked")
			}
		}
	}
	if !strings.Contains(Render(calmModel(18, 8, calmIdle())), "terminal too small") {
		t.Error("18x8")
	}
}
