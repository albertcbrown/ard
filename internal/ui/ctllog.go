package ui

import (
	"fmt"
	"io"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/keymap"
)

// ctlLogMax is how much of the end of the controller log the page reads.
const ctlLogMax = 1 << 20

// tailFile returns the lines of the last ctlLogMax bytes of the file at path.
// A partial first line (the cut fell inside it) is dropped.
func tailFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	cut := st.Size() > ctlLogMax
	if cut {
		if _, err := f.Seek(st.Size()-ctlLogMax, io.SeekStart); err != nil {
			return nil, err
		}
	}
	b, err := io.ReadAll(io.LimitReader(f, ctlLogMax))
	if err != nil {
		return nil, err
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	if cut {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		} else {
			s = ""
		}
	}
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil, nil
	}
	return strings.Split(s, "\n"), nil
}

// hasLogPath says the controller log can be opened from the dashboard.
func (m Model) hasLogPath() bool { return m.LogPath != "" }

// logHint is the dashboard's Recent events hint, built from the effective
// key; it is empty when there is no log to open or the action is unbound.
func (m Model) logHint() string {
	if !m.hasLogPath() {
		return ""
	}
	return hintFor(m.keyLabel(keymap.ScreenDashboard, "full_log"))
}

// hintFor words the hint for key label k; no label (unbound) means no hint.
func hintFor(k string) string {
	if k == "" {
		return ""
	}
	return k + ": full log"
}

// eventsRight is the right-hand title of the Recent events box; wide adds the
// log path.
func (m Model) eventsRight(wide bool) string {
	h := m.logHint()
	if wide && m.hasLogPath() {
		return strings.TrimSpace(h + "  " + Trunc(m.LogPath, 60))
	}
	return h
}

func (m Model) readCtlLog() ([]string, error) {
	if m.readLog != nil {
		return m.readLog(m.LogPath)
	}
	return tailFile(m.LogPath)
}

// loadCtlLog re-reads the log, keeping the line numbers of lines that stay.
func (m *Model) loadCtlLog() {
	text, err := m.readCtlLog()
	if err != nil {
		m.ctlErr, m.ctlText, m.ctlSeqs = err.Error(), nil, nil
		return
	}
	m.ctlErr = ""
	m.ctlSeqs = replaceTail(m.ctlText, m.ctlSeqs, text)
	m.ctlText = text
}

func (m Model) openCtlLog() Model {
	m.ctlLog, m.ctlVP, m.ctlText, m.ctlSeqs, m.ctlErr = true, logViewport{}, nil, nil, ""
	m.logFilter.clear()
	m.loadCtlLog()
	return m
}

// ctlRefresh runs on each tick while the page is open.
func (m *Model) ctlRefresh() {
	if m.ctlLog {
		m.loadCtlLog()
	}
}

// ctlLines is the page's lines with sequence numbers, filtered and wrapped.
func (m Model) ctlLines() ([]string, []uint64) {
	if m.ctlErr != "" {
		return m.scFilter([]string{"cannot read log: " + m.ctlErr}, seqRange(1))
	}
	if len(m.ctlText) == 0 {
		return m.scFilter([]string{"log is empty"}, seqRange(1))
	}
	return m.scFilter(m.ctlText, m.ctlSeqs)
}

// ctlLogKey handles a key while the controller log page is open.
func (m Model) ctlLogKey(key string) (Model, tea.Cmd) {
	if a := m.logAct(key); a != "" {
		if a == "mark" {
			m.setToast("marks are only for live job logs")
			return m, nil
		}
		if m.wrapAct(a, &m.ctlVP, func() int { return maxTextW(m.ctlText) }) {
			return m, nil
		}
		if m.filterAct(a, &m.ctlVP, m.ctlLines, m.fileRows(), m.logPrefs.wrap == wrapOn) {
			return m, nil
		}
		_, seqs := m.ctlLines()
		m.ctlVP.handle(a, seqs, m.fileRows(), true)
		return m, nil
	}
	switch m.act(keymap.ScreenGlobal, key) {
	case "back":
		switch {
		case m.filterBack():
		case m.logPrefs.full:
			m.logPrefs.full = false
		default:
			m.ctlLog = false
		}
	case "help":
		m.help = true
	case "quit":
		m.confirmQuit = true
	}
	return m, nil
}

// renderCtlLog draws the controller log page: two header rows and bodyH body
// rows, or the whole body when full screen.
func renderCtlLog(m Model, bodyH int) []string {
	w := m.width
	g := mdGlyphs(m.ascii)
	rows := m.fileRows()
	lines, seqs := m.ctlLines()
	scroll := m.ctlVP.top(seqs, rows)
	end := min(scroll+rows, len(lines))
	var in []string
	for _, l := range lines[scroll:end] {
		in = append(in, m.viewLine(l, m.hoffFor(m.ctlVP), w-4))
	}
	for len(in) < rows {
		in = append(in, "")
	}
	marker := ""
	if scroll > 0 || end < len(lines) {
		marker = fmt.Sprintf("↑ %d more / ↓ %d more", scroll, len(lines)-end)
	}
	if fl := m.logFilter.label(); fl != "" {
		marker = fl + "  " + marker
	}
	in = append(in, markerRow(marker, m.ctlVP.indicator(true, m.logPrefs, w-4), w-4))
	if m.pageFull() {
		return padTo(pack([]panel{{Trunc("Controller log", w-8), "", g.light, in}}, w, bodyH+2), bodyH+2)
	}
	body := padTo(pack([]panel{{Trunc("Controller log", w-8), "", g.light, in}}, w, bodyH), bodyH)
	hint := m.keyLabel(keymap.ScreenGlobal, "back") + " back"
	l1 := joinEnds(titleStyle.Render(Trunc("ard › controller log", w-4)), dimStyle.Render(hint), w)
	return append([]string{l1, Trunc(m.LogPath, w)}, body...)
}
