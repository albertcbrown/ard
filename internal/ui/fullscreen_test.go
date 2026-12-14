package ui

import (
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFullScreenGoldens(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 40}} {
		m := longLogModel(t, sz[0], sz[1])
		m, _ = send(m, "f")
		if !m.logPrefs.full {
			t.Fatalf("%v: f did not toggle", sz)
		}
		out := Render(m)
		checkFrame(t, out, m.width, m.height)
		if !strings.Contains(ansi.Strip(out), "FullScreen:On") {
			t.Errorf("%v: indicator", sz)
		}
		name := "view3-log-full-" + itoa(sz[0]) + "x" + itoa(sz[1])
		goldenFile(t, name, out)
	}
	s := scLogModel(t)
	s.scLogText = []string{"one", "two"}
	s.scLogLoaded, s.scLogState = true, LogRedacted
	s.logPrefs.full = true
	goldenFile(t, "scanner-log-full-80x24", Render(s))
	j, _, _ := liveJob(t, 120, 30)
	j, _ = press(j, "f")
	if !strings.Contains(plain(j), "FullScreen:On") {
		t.Error("job page indicator")
	}
	goldenFile(t, "job-log-full-120x30", Render(j))
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestFullScreenLayout(t *testing.T) {
	m := longLogModel(t, 80, 24)
	if _, rows := m.logWidthRows(); rows != 0 {
		t.Fatalf("80 cols not full: rows %d", rows)
	}
	m, _ = send(m, "f")
	if w, rows := m.logWidthRows(); rows == 0 || w != 80 {
		t.Fatalf("80 cols full: %d %d", w, rows)
	}
	// the rendered pane agrees with logWidthRows
	_, rows := m.logWidthRows()
	if got := len(strings.Split(ansi.Strip(Render(m)), "\n")); got < rows {
		t.Errorf("frame %d lines, log rows %d", got, rows)
	}
	for _, sz := range [][3]int{{100, 40, 0}, {120, 40, 0}, {160, 40, 0}} {
		n := longLogModel(t, sz[0], sz[1])
		w1, r1 := n.logWidthRows()
		n.logPrefs.full = true
		w2, r2 := n.logWidthRows()
		if w2 != sz[0] || r2 < r1 || r1 == 0 || w1 > w2 {
			t.Errorf("%v: %d,%d vs %d,%d", sz, w1, r1, w2, r2)
		}
	}
}

func TestFullScreenEsc(t *testing.T) {
	m := longLogModel(t, 80, 24)
	m, _ = send(m, "f")
	m, _ = send(m, "esc")
	if m.logPrefs.full || m.view != 3 {
		t.Fatalf("esc: full=%v view=%d", m.logPrefs.full, m.view)
	}
	// shared: set on view 3, seen on the job page; esc leaves full first
	m.logPrefs.full = true
	j, _, _ := liveJob(t, 120, 30)
	j.logPrefs = m.logPrefs
	j, _ = press(j, "esc")
	if j.logPrefs.full || !j.jobView {
		t.Errorf("job: full=%v jobView=%v", j.logPrefs.full, j.jobView)
	}
	j, _ = press(j, "esc")
	if j.jobView {
		t.Error("second esc must leave the file")
	}
	s := scLogModel(t)
	s.logPrefs.full = true
	s, _ = mdPress(s, "esc")
	if s.logPrefs.full || !s.scLog {
		t.Errorf("scanner: full=%v scLog=%v", s.logPrefs.full, s.scLog)
	}
	s, _ = mdPress(s, "esc")
	if s.scLog {
		t.Error("second esc must leave the log")
	}
}

func TestFullScreenOtherTabAndTiny(t *testing.T) {
	m := longLogModel(t, 120, 40)
	m, _ = send(m, "f")
	m, _ = send(m, "[")
	if m.fullLog() {
		t.Error("full screen applies only on the Log tab")
	}
	_ = Render(m)
	tiny := longLogModel(t, 18, 8)
	tiny.logPrefs.full = true
	_ = Render(tiny)
}
