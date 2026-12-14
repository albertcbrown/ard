package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// scannersLoop is the loop whose row expands into one row per scanner.
const scannersLoop = "scanners"

// tickItem is one selectable row of the Next tick box: a loop, or a scanner
// under the scanners loop.
type tickItem struct {
	Scanner bool
	Name    string
	Loop    snapshot.TickView // set for a loop row
	Sc      snapshot.ScannerView
}

// tickItems lists the rows of the Next tick box: each loop, with the scanner
// rows right after the scanners loop.
func tickItems(s snapshot.Snapshot) []tickItem {
	var out []tickItem
	for _, t := range s.Ticks {
		out = append(out, tickItem{Name: t.Loop, Loop: t})
		if t.Loop == scannersLoop {
			for _, sc := range s.Scanners {
				out = append(out, tickItem{Scanner: true, Name: sc.Name, Sc: sc})
			}
		}
	}
	return out
}

// runNowKey handles n on the focused Next tick box.
func (m *Model) runNowKey() tea.Cmd {
	items := tickItems(m.snap)
	if m.runNow == nil || len(items) == 0 {
		return nil
	}
	it := items[m.boxSelClamped(boxTick)]
	switch {
	case it.Scanner:
		m.confirmRunNow = &runNowPrompt{Name: it.Name}
		m.status = ""
		return nil
	case it.Name == scannersLoop:
		cmd := m.runNowCmd("loop", it.Name)
		m.setToast("waking scanners; runs the due ones. Select a scanner row to force one")
		return cmd
	}
	return m.runNowCmd("loop", it.Name)
}

func (m Model) runNowCmd(kind, name string) tea.Cmd {
	run := m.runNow
	return func() tea.Msg {
		line, err := run(kind, name)
		return runNowDoneMsg{kind: kind, name: name, line: line, err: err}
	}
}

// runNowScannerCmd forces a scanner; running says it is mid-run, so the
// toast tells the run is queued behind it.
func (m Model) runNowScannerCmd(name string, running bool) tea.Cmd {
	run := m.runNow
	return func() tea.Msg {
		line, err := run("scanner", name)
		return runNowDoneMsg{kind: "scanner", name: name, line: line, err: err, running: running}
	}
}

func runNowPromptLine(m Model, p *runNowPrompt, w int) string {
	return warnStyle.Render(Trunc(m.yn(fmt.Sprintf("Run scanner %s now? [y/N]", Clean(p.Name))), w))
}
