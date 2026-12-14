package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/timefmt"
)

// The view-3 Log tab: controller events merged with the agent's own output
// for the issue's latest job. The UI never gets a log path: it asks an
// AgentLogSource, which reads only the host-local .tail file of a running job
// and only filtered (redacted) copies of a finished one.

// Caps on the agent output the tab holds in memory.
const (
	logMaxEntries = 2000
	logMaxBytes   = 256 << 10
)

// AgentLine is one display line parsed by an adapter. Every string is untrusted.
type AgentLine struct {
	Kind string // thinking, text, tool, result, error, meta
	Text string
	Tool string
	Arg  string
}

// AgentEntry is one raw stream-json line and the display lines parsed from it.
type AgentEntry struct {
	Raw   string
	Lines []AgentLine
}

// AgentLogResult is the log of one agent job. State is one of the Log*
// constants: LogRunning entries come from the unredacted host-local tail,
// LogRedacted entries from the filtered copy of a finished job.
type AgentLogResult struct {
	State   string
	Note    string
	Entries []AgentEntry
}

// AgentLogSource supplies the Log tab. It may block, so the UI calls it only
// from a tea.Cmd. jobID is a job of the selected issue taken from the snapshot.
type AgentLogSource interface {
	AgentLog(ctx context.Context, jobID string) (AgentLogResult, error)
}

// WithAgentLog enables the agent output in the Log tab; nil keeps the
// events-only tab.
func (m Model) WithAgentLog(src AgentLogSource) Model { m.agentLog = src; return m }

type logEntry struct {
	AgentEntry
	At time.Time
}

type logLoadedMsg struct {
	key string
	res AgentLogResult
	err error
}

// logJob is the latest agent job of issue n in the snapshot.
func (m Model) logJob(n int) (snapshot.TimelineEntry, bool) {
	o := findOpen(m.snap, n)
	if o == nil {
		return snapshot.TimelineEntry{}, false
	}
	var best snapshot.TimelineEntry
	found := false
	for _, t := range o.Timeline {
		if t.JobID == "" || t.Stage == "scanner" {
			continue
		}
		if !found || t.StartedAt.After(best.StartedAt) {
			best, found = t, true
		}
	}
	return best, found
}

func logKeyOf(n int, jobID string) string { return fmt.Sprintf("%d/%s", n, jobID) }

func (m Model) logActive() bool {
	return m.view == 3 && detailTabs[m.tab] == "Log" && m.agentLog != nil && !m.detail && !m.jobPage && !m.scPage
}

// logRefresh runs on each tick: it resets the held output when the selected
// job changed and reloads a running job's tail (a finished job's log once).
func (m *Model) logRefresh() tea.Cmd {
	if !m.logActive() {
		return nil
	}
	n := m.sel()
	j, ok := m.logJob(n)
	if !ok {
		m.logKey = ""
		return nil
	}
	key := logKeyOf(n, j.JobID)
	if key != m.logKey {
		m.logKey = key
		m.logEntries, m.logState, m.logNote, m.logErr, m.logLoaded = nil, "", "", "", false
		m.logTrimmed, m.logPaused, m.logTop = false, false, 0
	}
	if m.logLoaded && j.Status != "running" && m.logState != LogRunning {
		return nil
	}
	src := m.agentLog
	return func() tea.Msg {
		res, err := src.AgentLog(context.Background(), j.JobID)
		return logLoadedMsg{key: key, res: res, err: err}
	}
}

func (m *Model) onLogLoaded(msg logLoadedMsg) {
	if msg.key != m.logKey {
		return
	}
	if msg.err != nil {
		m.logErr = Clean(msg.err.Error())
		return
	}
	m.logErr, m.logLoaded = "", true
	j, _ := m.logJob(m.sel())
	running := j.Status == "running"
	if msg.res.State == LogRunning && !running {
		// A finished job never shows tail content.
		m.logEntries, m.logState, m.logNote = nil, LogWithheld, "job finished; reloading the filtered log"
		m.logLoaded = false
		return
	}
	m.logState, m.logNote = msg.res.State, msg.res.Note
	if msg.res.State != LogRunning {
		m.logEntries, m.logTrimmed = nil, false
		for _, e := range msg.res.Entries {
			m.logEntries = append(m.logEntries, logEntry{e, j.StartedAt})
		}
		m.trimLog()
		return
	}
	m.mergeTail(msg.res.Entries)
}

// logHolder is the agent output held for one log view: the Log tab and the
// job page each keep one.
type logHolder struct {
	entries []logEntry
	trimmed bool
}

func (m *Model) mergeTail(win []AgentEntry) {
	h := logHolder{m.logEntries, m.logTrimmed}
	h.mergeTail(win, m.clock())
	m.logEntries, m.logTrimmed = h.entries, h.trimmed
}

func (m *Model) trimLog() {
	h := logHolder{m.logEntries, m.logTrimmed}
	h.trim()
	m.logEntries, m.logTrimmed = h.entries, h.trimmed
}

// mergeTail appends the entries of a new tail window that are not held yet.
// The window is a rolling suffix of the log, so the held lines it starts
// after are found by their raw text; no overlap means output scrolled past.
func (h *logHolder) mergeTail(win []AgentEntry, now time.Time) {
	start := 0
	if k := len(h.entries); k > 0 {
		start = -1
		for i := len(win) - 1; i >= 0 && start < 0; i-- {
			if win[i].Raw != h.entries[k-1].Raw {
				continue
			}
			match := true
			for d := 1; d <= 2 && i-d >= 0 && k-1-d >= 0; d++ {
				if win[i-d].Raw != h.entries[k-1-d].Raw {
					match = false
				}
			}
			if match {
				start = i + 1
			}
		}
		if start < 0 {
			start = 0
			h.trimmed = true
		}
	} else {
		size := 0
		for _, e := range win {
			size += len(e.Raw) + 1
		}
		// A window near the tail file's 64 KiB cap started mid-log.
		h.trimmed = h.trimmed || size >= 60<<10
	}
	for _, e := range win[start:] {
		h.entries = append(h.entries, logEntry{e, now})
	}
	h.trim()
}

func (h *logHolder) trim() {
	size := 0
	for _, e := range h.entries {
		size += len(e.Raw)
	}
	drop := 0
	for (len(h.entries)-drop > logMaxEntries || size > logMaxBytes) && drop < len(h.entries) {
		size -= len(h.entries[drop].Raw)
		drop++
	}
	if drop > 0 {
		h.entries = append([]logEntry(nil), h.entries[drop:]...)
		h.trimmed = true
	}
}

// logItem is one row group of the merged timeline.
type logItem struct {
	t     time.Time
	glyph string
	label string
	text  string
	wrap  bool
}

// mergeLog interleaves controller events and agent lines by time. The sort
// is stable, so items with the same time keep their source order: events
// first, then agent lines in the order the agent wrote them.
func mergeLog(events []snapshot.Event, n int, entries []logEntry, raw bool, ascii bool) []logItem {
	ev, ag, rs := "●", "▸", "◂"
	if ascii {
		ev, ag, rs = "*", ">", "<"
	}
	var items []logItem
	for _, e := range events {
		if eventMatches(e, n) {
			items = append(items, logItem{t: e.Time, glyph: ev, label: e.Msg, text: e.Attrs})
		}
	}
	for _, e := range entries {
		if raw {
			items = append(items, logItem{t: e.At, glyph: ag, label: "raw", text: e.Raw})
			continue
		}
		for _, l := range e.Lines {
			it := logItem{t: e.At, glyph: ag, label: l.Kind}
			switch l.Kind {
			case "thinking", "text":
				it.text, it.wrap = l.Text, true
			case "tool":
				it.text = strings.TrimSpace(l.Tool + " " + l.Arg)
			case "result":
				it.glyph, it.text = rs, l.Text
			default:
				it.text = l.Text
			}
			items = append(items, it)
		}
	}
	sort.SliceStable(items, func(a, b int) bool { return items[a].t.Before(items[b].t) })
	return items
}

// logWidthRows is the width and the number of body rows of the Log tab's
// pane, as renderMasterDetail lays it out. rows is 0 when there is no pane.
func (m Model) logWidthRows() (w, rows int) {
	bodyH := m.height - 3
	switch {
	case m.width >= wideFrom:
		w, rows = m.width-62, bodyH
	case m.width >= stackFrom:
		w, rows = m.width, bodyH-max(bodyH*2/5, 6)
	default:
		return m.width, 0
	}
	return w, max(rows-2-2-1, 1) // box border, tab bar and rule, marker line
}

// logAllLines renders the whole timeline wrapped to a pane of width w.
func (m Model) logAllLines(w int) []string {
	return renderLogItems(mergeLog(m.snap.Events, m.sel(), m.logEntries, m.logRaw, m.ascii), m.logTrimmed, w)
}

// renderLogItems wraps merged log items to width w.
func renderLogItems(items []logItem, trimmed bool, w int) []string {
	const lw = 10
	var out []string
	if trimmed {
		out = append(out, " "+dimStyle.Render("earlier output trimmed"))
	}
	tw := max(w-4-9-4-lw, 8)
	for _, it := range items {
		ts := "        "
		if !it.t.IsZero() {
			ts = timefmt.Current().ShortSec(it.t)
		}
		head := fmt.Sprintf(" %s  %s %-*s", ts, it.glyph, lw-1, Trunc(Clean(it.label), lw-1))
		pad := strings.Repeat(" ", ansi.StringWidth(head))
		text := Clean(it.text)
		if !it.wrap {
			out = append(out, head+" "+Trunc(text, tw))
			continue
		}
		for i, l := range strings.Split(ansi.Wrap(text, tw, ""), "\n") {
			if i == 0 {
				out = append(out, head+" "+l)
			} else {
				out = append(out, pad+" "+l)
			}
		}
	}
	return out
}

// logTabLines is the body of the Log tab, rows lines of width w.
func (m Model) logTabLines(w, rows int) []string {
	mode := "parsed"
	if m.logRaw {
		mode = "raw"
	}
	var marker string
	live := m.logState == LogRunning
	switch {
	case m.logErr != "":
		marker = "agent log: " + m.logErr
	case live && m.logPaused:
		marker = "live · paused · " + mode
	case live:
		marker = "live · following · " + mode
	case m.logState == LogRedacted:
		marker = "finished · filtered log · " + mode
	case m.logState != "":
		marker = m.logState
		if m.logNote != "" {
			marker += ": " + m.logNote
		}
	default:
		marker = "loading agent log…"
	}
	lines := []string{" " + dimStyle.Render(Trunc(Clean(marker), w-4))}
	all := m.logAllLines(w)
	if len(all) == 0 {
		return append(lines, " "+dimStyle.Render("no events or agent output for this issue"))
	}
	top := max(len(all)-rows, 0)
	if m.logPaused {
		top = min(m.logTop, top)
	}
	end := min(top+rows, len(all))
	return append(lines, all[top:end]...)
}

// logKey handles a key on the Log tab; it reports whether the key was used.
func (m *Model) logKeyPress(key string) bool {
	if !m.logActive() {
		return false
	}
	w, rows := m.logWidthRows()
	if rows == 0 {
		return false
	}
	scroll := func(d int) {
		all := len(m.logAllLines(w))
		bottom := max(all-rows, 0)
		top := bottom
		if m.logPaused {
			top = min(m.logTop, bottom)
		}
		top = min(max(top+d, 0), bottom)
		m.logTop, m.logPaused = top, top < bottom
	}
	switch a := m.act(keymap.ScreenMasterDetail, key); a {
	case "raw_log":
		m.logRaw = !m.logRaw
	case "move_up", "move_down":
		// j/k move the list; only named keys (the arrows, or a remapped ctrl+p) scroll the log.
		if len(key) == 1 {
			return false
		}
		if a == "move_up" {
			scroll(-1)
		} else {
			scroll(1)
		}
	case "page_up":
		scroll(-(rows - 1))
	case "page_down":
		scroll(rows - 1)
	case "follow":
		m.logPaused = false
	default:
		return false
	}
	return true
}
