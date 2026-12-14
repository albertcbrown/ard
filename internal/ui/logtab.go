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
	Kind string // thinking, text, tool, result, error, meta, done, plain, malformed
	Text string
	Tool string
	Arg  string

	Body   string // result: the full text
	Input  string // tool: the full command, pattern or path
	Detail string // tool: Edit/Write outcome
	Tokens int    // thinking: output tokens, 0 when unknown

	Time time.Time // the event's own time, zero when the log has none

	// done: the footer details
	Status       string
	Turns        int
	DurationMS   int64
	InputTokens  int
	OutputTokens int
	CacheTokens  int
	CostUSD      float64
	Result       string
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
	At  time.Time
	Seq uint64 // 1, 2, ... in arrival order; survives trimming the front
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
		m.logTrimmed, m.logVP = false, logViewport{}
		m.logFilter.clear()
		m.logMarks = nil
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
		for i, e := range msg.res.Entries {
			m.logEntries = append(m.logEntries, logEntry{e, j.StartedAt, uint64(i + 1)})
		}
		m.trimLog()
		return
	}
	m.mergeTail(msg.res.Entries)
	if len(m.logEntries) > 0 {
		m.logMarks.prune(m.logEntries[0].Seq)
	}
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
	var seq uint64
	if k := len(h.entries); k > 0 {
		seq = h.entries[k-1].Seq
	}
	for _, e := range win[start:] {
		seq++
		h.entries = append(h.entries, logEntry{e, now, seq})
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
	seq   uint64 // entry sequence number; events take the one before them
}

// mergeLog interleaves controller events and agent lines by time. The sort
// is stable, so items with the same time keep their source order: events
// first, then agent lines in the order the agent wrote them.
func mergeLog(events []snapshot.Event, n int, entries []logEntry, mode logMode, ascii bool) []logItem {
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
		if mode == modeRaw {
			items = append(items, logItem{t: e.At, glyph: ag, label: "raw", text: e.Raw, seq: e.Seq})
			continue
		}
		for _, l := range e.Lines {
			it := logItem{t: e.At, glyph: ag, label: l.Kind, seq: e.Seq}
			switch l.Kind {
			case "thinking", "text":
				it.text, it.wrap = l.Text, true
			case "tool":
				it.text = strings.TrimSpace(l.Tool + " " + l.Arg)
			case "result":
				it.glyph, it.text = rs, l.Text
			case "done":
				it.glyph, it.label, it.text = rs, "result", l.Text
			case "plain":
				it.label, it.text, it.wrap = "output", l.Text, true
			case "malformed":
				it.label, it.text = "?", l.Text
			default:
				it.text = l.Text
			}
			items = append(items, it)
		}
	}
	sort.SliceStable(items, func(a, b int) bool { return items[a].t.Before(items[b].t) })
	var last uint64
	for i := range items {
		if items[i].seq == 0 {
			items[i].seq = last
		}
		last = items[i].seq
	}
	return items
}

// logWidthRows is the width and the number of body rows of the Log tab's
// pane, as renderMasterDetail lays it out. rows is 0 when there is no pane.
func (m Model) logWidthRows() (w, rows int) {
	l := mdLayoutFor(m.width, m.height-3, m.fullLog())
	if l.detailH == 0 {
		return m.width, 0
	}
	return l.detailW, max(l.detailH-2-2-1, 1) // box border, tab bar and rule, marker line
}

// fullLog says view 3 shows the Log tab full screen.
func (m Model) fullLog() bool { return m.logPrefs.full && m.logActive() }

// logAllLines renders the whole timeline wrapped to a pane of width w, with
// the entry sequence number of each line. The result is cached by what it
// depends on, so scrolling and repeated frames do not rebuild it.
func (m Model) logAllLines(w int) ([]string, []uint64) {
	var first, last uint64
	if k := len(m.logEntries); k > 0 {
		first, last = m.logEntries[0].Seq, m.logEntries[k-1].Seq
	}
	var evTime time.Time
	if k := len(m.snap.Events); k > 0 {
		evTime = m.snap.Events[k-1].Time
	}
	key := fmt.Sprint("tab|", m.logKey, "|", m.sel(), "|", w, "|", m.logMode, "|", m.logPrefs.wrap, "|", m.hoffFor(m.logVP), "|", m.ascii, "|", m.logFilter.cacheKey(), "|", m.logMarks.key(), "|", m.logTrimmed, "|", len(m.logEntries), "|", first, "|", last,
		"|", len(m.snap.Events), "|", evTime.UnixNano(), "|", timefmt.Current().ShortSec(time.Unix(86399, 0)))
	return m.logCache.get(key, func() ([]string, []uint64) {
		lines, seqs := renderLogMode(m.snap.Events, m.sel(), m.logEntries, m.logMode, m.logTrimmed, w, m.logPrefs, m.hoffFor(m.logVP), m.ascii, m.logFilter)
		return insertMarks(lines, seqs, m.logMarks, w, m.ascii)
	})
}

// renderLogMode renders a log in one of the modes. The transcript always
// wraps, so wrap and sideways scrolling apply to the other two.
func renderLogMode(events []snapshot.Event, n int, entries []logEntry, mode logMode, trimmed bool, w int, p logPrefs, hoff int, ascii bool, f logFilter) ([]string, []uint64) {
	items := mergeLog(events, n, entries, mode, ascii)
	if mode != modeTranscript {
		return renderLogItems(items, trimmed, w, p, hoff, f)
	}
	lines, seqs := transcriptLinesF(eventItems(events, n), entries, trimmed, w, ascii, f.re)
	if f.hides() {
		lines, seqs = keepStyledMatching(lines, seqs, f.re)
	}
	return lines, seqs
}

// eventItems are the controller events of issue n as timeline items.
func eventItems(events []snapshot.Event, n int) []logItem {
	var items []logItem
	for _, e := range events {
		if eventMatches(e, n) {
			items = append(items, logItem{t: e.Time, label: e.Msg, text: e.Attrs})
		}
	}
	return items
}

// renderLogItems wraps merged log items to width w; seqs holds the entry
// sequence number of each line.
func renderLogItems(items []logItem, trimmed bool, w int, p logPrefs, hoff int, f logFilter) ([]string, []uint64) {
	const lw = 10
	var out []string
	var seqs []uint64
	add := func(seq uint64, l string) { out, seqs = append(out, l), append(seqs, seq) }
	if trimmed {
		add(0, " "+dimStyle.Render("earlier output trimmed"))
	}
	tw := max(w-4-9-4-lw, 8)
	for _, it := range items {
		if f.hides() && !textMatches(f.re, it.label, it.text) {
			continue
		}
		ts := "        "
		if !it.t.IsZero() {
			ts = timefmt.Current().ShortSec(it.t)
		}
		head := fmt.Sprintf(" %s  %s %-*s", ts, it.glyph, lw-1, Trunc(Clean(it.label), lw-1))
		pad := strings.Repeat(" ", ansi.StringWidth(head))
		text := Clean(it.text)
		if f.re != nil { // Clean, then match and style, then wrap or cut
			text = highlightLine(text, f.re)
			if !p.wraps(it.wrap) {
				if hoff > 0 {
					add(it.seq, head+" "+ansi.Cut(text, hoff, hoff+tw))
				} else {
					add(it.seq, head+" "+ansi.Truncate(text, tw, "…"))
				}
				continue
			}
		}
		if !p.wraps(it.wrap) {
			if hoff > 0 {
				add(it.seq, head+" "+cutPad(text, hoff, tw))
			} else {
				add(it.seq, head+" "+Trunc(text, tw))
			}
			continue
		}
		for i, l := range strings.Split(ansi.Wrap(text, tw, ""), "\n") {
			if i == 0 {
				add(it.seq, head+" "+l)
			} else {
				add(it.seq, pad+" "+l)
			}
		}
	}
	return out, seqs
}

// logTabLines is the body of the Log tab, rows lines of width w.
func (m Model) logTabLines(w, rows int) []string {
	mode := m.logMode.String()
	var marker string
	live := m.logState == LogRunning
	switch {
	case m.logErr != "":
		marker = "agent log: " + m.logErr
	case live:
		marker = "live · " + mode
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
	if fl := m.footerFilterTab(); fl != "" {
		marker += "  " + fl
	}
	lines := []string{" " + markerRow(Clean(marker), m.logVP.indicator(true, m.logPrefs, w-4), w-4)}
	all, seqs := m.logAllLines(w)
	if len(all) == 0 {
		return append(lines, " "+dimStyle.Render("no events or agent output for this issue"))
	}
	top := m.logVP.top(seqs, rows)
	end := min(top+rows, len(all))
	return append(lines, all[top:end]...)
}

// logKey handles a key on the Log tab; it reports whether the key was used.
func (m *Model) logKeyPress(key string) bool {
	if !m.logActive() {
		return false
	}
	if m.logAct(key) == "full_screen" { // works below 100 columns too
		m.logPrefs.toggleFull()
		return true
	}
	if m.act(keymap.ScreenGlobal, key) == "back" { // typing is handled before this
		if m.filterBack() {
			return true
		}
		if m.fullLog() {
			m.logPrefs.full = false
			return true
		}
	}
	w, rows := m.logWidthRows()
	if rows == 0 {
		return false
	}
	_, seqs := m.logAllLines(w)
	if m.act(keymap.ScreenMasterDetail, key) == "raw_log" {
		m.logMode = m.logMode.next()
		return true
	}
	act := m.logAct(key)
	if m.filterAct(act, &m.logVP, func() ([]string, []uint64) { return m.logAllLines(w) }, rows, true) {
		return true
	}
	if act == "mark" {
		var last uint64
		if k := len(m.logEntries); k > 0 {
			last = m.logEntries[k-1].Seq
		}
		m.markKey(&m.logMarks, m.logState == LogRunning, last)
		return true
	}
	if m.logMode == modeTranscript && (act == "scroll_left" || act == "scroll_right") {
		return true
	}
	if m.wrapAct(act, &m.logVP, func() int {
		return maxItemsW(mergeLog(m.snap.Events, m.sel(), m.logEntries, m.logMode, m.ascii))
	}) {
		return true
	}
	return m.logVP.handle(act, seqs, rows, true)
}

// maxItemsW is the width of the widest item text.
func maxItemsW(items []logItem) int {
	n := 0
	for _, it := range items {
		n = max(n, ansi.StringWidth(Clean(it.text)))
	}
	return n
}

// footerFilterTab is the filter text for the Log tab's marker row.
func (m Model) footerFilterTab() string { return m.logFilter.label() }
