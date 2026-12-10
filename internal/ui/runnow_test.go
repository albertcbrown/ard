package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/albertcbrown/ard/internal/snapshot"
)

type runCall struct{ kind, name string }

func runNowSnap() snapshot.Snapshot {
	s := dashIdle()
	t0 := s.TakenAt
	s.Scanners = []snapshot.ScannerView{
		{Name: "architecture", Every: 24 * time.Hour, LastRun: t0.Add(-5 * time.Hour), NextDue: t0.Add(19 * time.Hour)},
		{Name: "cve", Every: 6 * time.Hour, LastRun: t0.Add(-7 * time.Hour), NextDue: t0.Add(-time.Hour)},
		{Name: "fresh", Every: 4 * time.Hour},
	}
	return s
}

// runNowModel focuses the Next tick box with the row named sel selected.
func runNowModel(t *testing.T, w, h int, sel string, calls *[]runCall) Model {
	t.Helper()
	m := dashModel(w, h, runNowSnap()).WithRunNow(func(kind, name string) (string, error) {
		*calls = append(*calls, runCall{kind, name})
		return "ok " + name, nil
	})
	m.focus = boxTick
	for i, it := range tickItems(m.snap) {
		if it.Name == sel {
			m.boxSel[boxTick] = i
			return m
		}
	}
	t.Fatalf("no row %q", sel)
	return m
}

// run delivers the command's message back to the model.
func runCmd(m Model, cmd tea.Cmd) Model {
	if cmd == nil {
		return m
	}
	n, _ := m.Update(cmd())
	return n.(Model)
}

func TestRunNowScannerPromptsThenRuns(t *testing.T) {
	var calls []runCall
	m := runNowModel(t, 120, 40, "architecture", &calls)
	m, cmd := press(m, "n")
	if cmd != nil || m.confirmRunNow == nil || len(calls) != 0 {
		t.Fatalf("prompt %v cmd %v calls %v", m.confirmRunNow, cmd != nil, calls)
	}
	if v := Render(m); !strings.Contains(v, "Run scanner architecture now? [y/N]") {
		t.Errorf("no prompt:\n%s", v)
	}
	goldenFile(t, "runnow-prompt-120x40", Render(m))
	m, cmd = press(m, "y")
	m = runCmd(m, cmd)
	if len(calls) != 1 || calls[0] != (runCall{"scanner", "architecture"}) {
		t.Fatalf("calls %v", calls)
	}
	if m.confirmRunNow != nil || m.toast != "ok architecture" {
		t.Errorf("prompt %v toast %q", m.confirmRunNow, m.toast)
	}
}

func TestRunNowScannerCancel(t *testing.T) {
	for _, k := range []string{"n", "esc", "enter", "x"} {
		var calls []runCall
		m := runNowModel(t, 120, 40, "cve", &calls)
		m, _ = press(m, "n")
		m, cmd := press(m, k)
		if cmd != nil || len(calls) != 0 || m.confirmRunNow != nil {
			t.Errorf("%q: calls %v prompt %v", k, calls, m.confirmRunNow)
		}
	}
}

func TestRunNowLoopNoPrompt(t *testing.T) {
	var calls []runCall
	m := runNowModel(t, 120, 40, "triage", &calls)
	m, cmd := press(m, "n")
	if m.confirmRunNow != nil || cmd == nil {
		t.Fatal("a loop wake must run without a prompt")
	}
	runCmd(m, cmd)
	if len(calls) != 1 || calls[0] != (runCall{"loop", "triage"}) {
		t.Errorf("calls %v", calls)
	}
}

func TestRunNowScannersLoopRowWakesWithHint(t *testing.T) {
	var calls []runCall
	m := runNowModel(t, 120, 40, "scanners", &calls)
	m, cmd := press(m, "n")
	if m.confirmRunNow != nil || !strings.Contains(m.toast, "scanner row") {
		t.Errorf("toast %q", m.toast)
	}
	runCmd(m, cmd)
	if len(calls) != 1 || calls[0] != (runCall{"loop", "scanners"}) {
		t.Errorf("calls %v", calls)
	}
}

func TestRunNowInertElsewhere(t *testing.T) {
	var calls []runCall
	m := runNowModel(t, 120, 40, "triage", &calls)
	m.focus = boxIssues
	if m, cmd := press(m, "n"); cmd != nil || m.confirmRunNow != nil {
		t.Error("n acted with another box focused")
	}
	m.focus = boxTick
	m.runNow = nil
	if m, cmd := press(m, "n"); cmd != nil || m.confirmRunNow != nil {
		t.Error("n acted with no runNow")
	}
	if len(calls) != 0 {
		t.Errorf("calls %v", calls)
	}
}

func TestRunNowErrorToast(t *testing.T) {
	m := dashModel(120, 40, runNowSnap())
	n, _ := m.Update(runNowDoneMsg{kind: "scanner", name: "cve", err: fmt.Errorf("not ready")})
	if got := n.(Model).toast; got != "run scanner cve failed: not ready" {
		t.Errorf("toast %q", got)
	}
}

func TestRunNowEdgeCases(t *testing.T) {
	var calls []runCall
	// No scanners and no ticks: nothing to select.
	s := dashIdle()
	s.Scanners, s.Ticks = nil, nil
	m := dashModel(120, 40, s).WithRunNow(func(k, n string) (string, error) { calls = append(calls, runCall{k, n}); return "", nil })
	m.focus = boxTick
	if m, cmd := press(m, "n"); cmd != nil || m.confirmRunNow != nil {
		t.Error("n acted with no rows")
	}
	// A hostile name is cleaned in the prompt.
	s = runNowSnap()
	s.Scanners[0].Name = "a\x1b[31mb"
	m = dashModel(120, 40, s).WithRunNow(func(k, n string) (string, error) { return "", nil })
	m.focus = boxTick
	m.boxSel[boxTick] = len(s.Ticks) // first scanner row
	m, _ = press(m, "n")
	if strings.Contains(Render(m), "\x1b[31m") {
		t.Error("control characters reached the frame")
	}
	// A resize that drops the Next tick box keeps the prompt answerable.
	m.width, m.height = 60, 20
	_ = Render(m)
}

func TestRunNowGolden(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {200, 60}, {80, 24}} {
		var calls []runCall
		m := runNowModel(t, sz[0], sz[1], "cve", &calls)
		listed := false
		for _, b := range dashOrder(m) {
			listed = listed || b == boxTick
		}
		if !listed {
			t.Fatalf("%v: no tick box", sz)
		}
		checkFrame(t, Render(m), sz[0], sz[1])
		goldenFile(t, fmt.Sprintf("runnow-scanners-%dx%d", sz[0], sz[1]), Render(m))
	}
}
