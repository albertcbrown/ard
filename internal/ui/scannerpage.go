package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/keymap"
)

// Log states a ScannerSource reports for one run.
const (
	LogRunning  = "running"  // Content is the host-local, unredacted tail of the running scan
	LogRedacted = "redacted" // Content is the redacted, secret-scanned log of a finished run
	LogWithheld = "withheld" // the log exists but is not marked redacted
	LogExpired  = "expired"  // the log is gone (retention)
	LogNone     = "none"     // the run has no log (built-in scanner, never started)
)

// maxLogContent caps the log text the view holds; a larger log is an error.
const maxLogContent = 1 << 20

// ScannerFacts are the header facts of one scanner. Every string is untrusted.
type ScannerFacts struct {
	Name                        string
	Every                       time.Duration
	LastRun                     time.Time
	LastOutcome, LastSHA        string
	Spend24h, Spend7d, Spend30d *float64
	SpendNote                   string    // e.g. "n/a (no LLM)"; replaces the amounts when set
	Failing                     int       // consecutive failed runs (outcome=error)
	LastOK                      time.Time // last successful run; zero: none recorded
	LastError                   string    // first line of the last error

	// MaxOpen is max_open and Open the scanner's open issues. GlobalOpen and
	// GlobalMax are the same across all scanners. OpenFindings counts open
	// findings on issues that are open now.
	MaxOpen, Open, OpenFindings int
	GlobalOpen, GlobalMax       int
	// Created7d and Created30d are issues the scanner opened in the windows.
	Created7d, Created30d int
	// HeldRuns is the streak of newest recorded runs held at max_open (or the
	// global cap, GlobalCap); HeldSince is the start of the oldest of them.
	HeldRuns  int
	HeldSince time.Time
	GlobalCap bool
	// Backlog is the findings the newest scan stored as found but not filed
	// (nil: unknown), and BacklogAt when that scan started.
	Backlog   *int
	BacklogAt time.Time
	// LastFailLog is the base name of the newest failed run's job log and
	// LastFailTail its last redacted lines (empty unless redacted).
	LastFailLog  string
	LastFailTail []string
}

// ScannerRunRow is one run, newest first. Key identifies it for RunLog.
type ScannerRunRow struct {
	Key                  string
	Start, End           time.Time
	Outcome, SHA         string // Outcome is "running" while the job runs
	Found, Filed, Closed int
	Held                 int // findings found but not filed for lack of budget
	CostUSD              *float64
	Running              bool
}

// ScannerIssueRow is one issue the scanner filed or tracks.
type ScannerIssueRow struct {
	Issue    int
	Title    string
	Open     bool
	Findings int
	LastSeen time.Time
}

// LogResult is the log of one run.
type LogResult struct {
	State, Content, Note string
}

// ScannerSource supplies the scanner page. It may block, so the UI calls it
// only from a tea.Cmd. RunLog accepts only keys Scanner listed.
type ScannerSource interface {
	Scanner(ctx context.Context, name string) (ScannerFacts, []ScannerRunRow, []ScannerIssueRow, error)
	RunLog(ctx context.Context, name, runKey string) (LogResult, error)
}

// WithScanners enables the scanner page; nil keeps enter inert on scanner rows.
func (m Model) WithScanners(src ScannerSource) Model { m.scanners = src; return m }

type scannerLoadedMsg struct {
	name   string
	facts  ScannerFacts
	runs   []ScannerRunRow
	issues []ScannerIssueRow
	err    error
}

type runLogLoadedMsg struct {
	name, key string
	res       LogResult
	err       error
}

// openScanner opens the scanner page for the selected Next tick row. ok is
// false when the row is not a scanner row or no source is wired.
func (m *Model) openScanner() (tea.Cmd, bool) {
	items := tickItems(m.snap)
	if m.scanners == nil || len(items) == 0 {
		return nil, false
	}
	it := items[m.boxSelClamped(boxTick)]
	if !it.Scanner {
		return nil, false
	}
	m.dashNav = append(m.dashNav, dashNavEntry{m.focus, m.boxSel, m.selected})
	m.scPage, m.scName, m.scLog = true, it.Name, false
	m.scFacts, m.scRuns, m.scIssues, m.scErr, m.scLoaded = nil, nil, nil, "", false
	m.scSel, m.scSelKey = 0, ""
	return m.loadScanner(), true
}

func (m Model) loadScanner() tea.Cmd {
	src, name := m.scanners, m.scName
	return func() tea.Msg {
		f, r, i, err := src.Scanner(context.Background(), name)
		return scannerLoadedMsg{name: name, facts: f, runs: r, issues: i, err: err}
	}
}

func (m Model) loadRunLog() tea.Cmd {
	src, name, key := m.scanners, m.scName, m.scSelKey
	return func() tea.Msg {
		r, err := src.RunLog(context.Background(), name, key)
		return runLogLoadedMsg{name: name, key: key, res: r, err: err}
	}
}

func (m *Model) onScannerLoaded(msg scannerLoadedMsg) {
	if !m.scPage || msg.name != m.scName {
		return
	}
	m.scLoaded = true
	if msg.err != nil {
		m.scErr = msg.err.Error()
		return
	}
	m.scErr = ""
	f := msg.facts
	m.scFacts, m.scRuns, m.scIssues = &f, msg.runs, msg.issues
	// The selection follows the run, not the row, so a new run prepended by a
	// refresh does not move it.
	if m.scSelKey != "" {
		for i, r := range m.scRuns {
			if r.Key == m.scSelKey {
				m.scSel = i
				return
			}
		}
	}
	m.scSel = min(max(m.scSel, 0), max(len(m.scRuns)-1, 0))
	if len(m.scRuns) > 0 && !m.scLog {
		m.scSelKey = m.scRuns[m.scSel].Key
	}
}

func (m *Model) onRunLogLoaded(msg runLogLoadedMsg) {
	if !m.scPage || !m.scLog || msg.name != m.scName || msg.key != m.scSelKey {
		return
	}
	m.scLogLoaded = true
	oldText, oldSeqs := m.scLogText, m.scSeqs
	m.scLogErr, m.scLogState, m.scLogNote, m.scLogText, m.scSeqs = "", "", "", nil, nil
	if msg.err != nil {
		m.scLogErr = msg.err.Error()
		return
	}
	if len(msg.res.Content) > maxLogContent {
		m.scLogErr = "log is larger than 1 MiB; not shown"
		return
	}
	// A finished run never shows tail content.
	if msg.res.State == LogRunning && !m.scRunning() {
		m.scLogState, m.scLogNote = LogWithheld, "run finished; reloading the redacted log"
		return
	}
	m.scLogState, m.scLogNote = msg.res.State, msg.res.Note
	if msg.res.Content != "" {
		m.scLogText = strings.Split(strings.TrimSuffix(strings.ReplaceAll(msg.res.Content, "\r\n", "\n"), "\n"), "\n")
	}
	m.scSeqs = replaceTail(oldText, oldSeqs, m.scLogText)
}

// replaceTail numbers the lines of a reloaded log. The log is a rolling
// window, so the new text starts somewhere inside the old one: the longest
// stretch of old lines that begins the new text keeps its numbers and the
// rest continue after the last old number. A new text that overlaps nothing
// is numbered after the old one, so an anchor into old lines clamps to the
// start.
func replaceTail(old []string, oldSeqs []uint64, text []string) []uint64 {
	var next uint64 = 1
	if k := len(oldSeqs); k > 0 {
		next = oldSeqs[k-1] + 1
	}
	out := make([]uint64, len(text))
	start, overlap := len(old), 0
	if len(text) > 0 {
		for j := range old {
			if old[j] != text[0] || len(old)-j > len(text) {
				continue
			}
			ok := true
			for i := j; i < len(old); i++ {
				if old[i] != text[i-j] {
					ok = false
					break
				}
			}
			if ok {
				start, overlap = j, len(old)-j
				break
			}
		}
	}
	for i := range out {
		if i < overlap {
			out[i] = oldSeqs[start+i]
		} else {
			out[i] = next
			next++
		}
	}
	return out
}

// scRunning reports whether the selected run is running.
func (m Model) scRunning() bool {
	return m.scSel < len(m.scRuns) && m.scRuns[m.scSel].Running
}

// scannerRefresh is the periodic reload while the scanner page is open: the
// run list always, and the log too while a running run's log is shown.
func (m Model) scannerRefresh() tea.Cmd {
	if !m.scPage || m.scanners == nil {
		return nil
	}
	cmds := []tea.Cmd{m.loadScanner()}
	if m.scLog && (m.scRunning() || m.scLogState == LogRunning) {
		cmds = append(cmds, m.loadRunLog())
	}
	return tea.Batch(cmds...)
}

func (m *Model) closeScanner() {
	m.scPage, m.scLog = false, false
	m.popDash()
}

// scannerKey handles a key on the scanner page.
func (m Model) scannerKey(key string) (Model, tea.Cmd) {
	if m.scLog {
		if a := m.logAct(key); a != "" {
			if a == "mark" {
				m.setToast("marks are only for live job logs")
				return m, nil
			}
			if m.wrapAct(a, &m.scVP, func() int { return maxTextW(m.scLogText) }) {
				return m, nil
			}
			if m.filterAct(a, &m.scVP, m.scLines, m.fileRows(), m.logPrefs.wrap == wrapOn) {
				return m, nil
			}
			_, seqs := m.scLines()
			m.scVP.handle(a, seqs, m.fileRows(), true)
			return m, nil
		}
	}
	switch m.act(keymap.ScreenScanner, key) {
	case "back":
		if m.scLog && m.filterBack() {
		} else if m.scLog && m.logPrefs.full {
			m.logPrefs.full = false
		} else if m.scLog {
			m.scLog = false
		} else {
			m.closeScanner()
		}
	case "move_down":
		if !m.scLog {
			m.scMove(1)
		}
	case "move_up":
		if !m.scLog {
			m.scMove(-1)
		}
	case "open":
		if m.scLog || m.scSel >= len(m.scRuns) {
			return m, nil
		}
		m.scLog, m.scVP, m.scSeqs = true, logViewport{}, nil
		m.logFilter.clear()
		m.scLogText, m.scLogErr, m.scLogState, m.scLogNote, m.scLogLoaded = nil, "", "", "", false
		m.scSelKey = m.scRuns[m.scSel].Key
		return m, m.loadRunLog()
	case "page_down":
		m.scScrollBy(m.fileRows() - 1)
	case "page_up":
		m.scScrollBy(-(m.fileRows() - 1))
	case "run_now":
		if m.scLog || m.runNow == nil || m.scName == "" {
			return m, nil
		}
		m.confirmRunNow = &runNowPrompt{Name: m.scName}
		m.status = ""
	case "help":
		m.help = true
	case "quit":
		m.confirmQuit = true
	}
	return m, nil
}

// scannerBusy reports whether any run of the page's scanner is running.
func (m Model) scannerBusy() bool {
	for _, r := range m.scRuns {
		if r.Running {
			return true
		}
	}
	return false
}

func (m *Model) scMove(d int) {
	m.scSel = min(max(m.scSel+d, 0), max(len(m.scRuns)-1, 0))
	if m.scSel < len(m.scRuns) {
		m.scSelKey = m.scRuns[m.scSel].Key
	}
}

func (m *Model) scScrollBy(d int) {
	if !m.scLog {
		return
	}
	_, seqs := m.scLines()
	m.scVP.scrollBy(seqs, m.fileRows(), d)
}

func scDur(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	return tz().DateTimeSec(t)
}

func scSpend(f *ScannerFacts) string {
	if f.SpendNote != "" {
		return Clean(f.SpendNote)
	}
	return fmt.Sprintf("24h %s   7d %s   30d %s", usd(f.Spend24h), usd(f.Spend7d), usd(f.Spend30d))
}

// renderScannerPage draws the scanner page or the run log view: two header
// rows and bodyH body rows.
func renderScannerPage(m Model, bodyH int) []string {
	w := m.width
	g := mdGlyphs(m.ascii)
	hint := m.pageHint(keymap.ScreenScanner, "esc back  ↑/↓ run  enter log", "run", "log", false)
	if m.runNow != nil {
		hint += "  " + m.keyLabel(keymap.ScreenScanner, "run_now") + " run now"
	}
	if m.scLog {
		hint = m.pageHint(keymap.ScreenScanner, "esc back  pgup/pgdn scroll  s autoscroll  f full", "", "", true)
	}
	if w < 100 {
		hint = "esc back"
	}
	l1 := joinEnds(titleStyle.Render(Trunc(fmt.Sprintf("ard › scanner %s", m.scName), w-4)), dimStyle.Render(hint), w)
	if m.scLog {
		l2 := ""
		if m.scSel < len(m.scRuns) {
			r := m.scRuns[m.scSel]
			l2 = "run " + scDur(r.Start) + " " + r.Outcome + " (read-only)"
		}
		if m.pageFull() {
			return runLogView(m, g, bodyH+2)
		}
		return append([]string{l1, Trunc(l2, w)}, runLogView(m, g, bodyH)...)
	}
	var body []string
	switch {
	case m.scErr != "":
		body = []string{"", "  " + Trunc("cannot load scanner: "+m.scErr, w-4)}
	case !m.scLoaded:
		body = []string{"", "  loading..."}
	default:
		body = pack([]panel{
			{"Scanner", "", g.heavy, scannerFactLines(m, w-4)},
			{"Runs", "", g.light, scannerRunLines(m, g, w-4)},
			{"Issues", "", g.light, scannerIssueLines(m, w-4)},
		}, w, bodyH)
	}
	return append([]string{l1, withMeters(m, "scanner "+Trunc(m.scName, w-10), w)}, padTo(body, bodyH)...)
}

func scannerFactLines(m Model, w int) []string {
	f := m.scFacts
	if f == nil {
		return nil
	}
	every, lastRun := f.Every, f.LastRun
	for _, sc := range m.snap.Scanners { // the schedule comes from the snapshot
		if sc.Name == f.Name {
			if every == 0 {
				every = sc.Every
			}
			if lastRun.IsZero() {
				lastRun = sc.LastRun
			}
		}
	}
	everyS := "-"
	if every > 0 {
		everyS = dur(every)
	}
	last := scDur(lastRun)
	if f.LastOutcome != "" {
		last += " · " + f.LastOutcome
	}
	if f.LastSHA != "" {
		last += " · " + Trunc(f.LastSHA, 13)
	}
	lines := []string{
		Trunc("Name      "+f.Name, w),
		Trunc("Every     "+everyS, w),
		Trunc("Last run  "+last, w),
		Trunc("Spend     "+scSpend(f), w),
	}
	for _, l := range scannerHeldLines(f) {
		lines = append(lines, Trunc(l, w))
	}
	if f.Failing > 0 {
		ok := "never succeeded"
		if !f.LastOK.IsZero() {
			ok = scDur(f.LastOK)
		}
		lines = append(lines,
			Trunc(fmt.Sprintf("State     error · %d consecutive failures", f.Failing), w),
			Trunc("Last ok   "+ok, w))
		if e := Clean(f.LastError); e != "" {
			lines = append(lines, Trunc("Error     "+e, w))
		}
	}
	if f.LastFailLog != "" {
		lines = append(lines, Trunc("Log       "+Clean(f.LastFailLog), w))
		for _, t := range f.LastFailTail {
			lines = append(lines, Trunc("Tail      "+Clean(t), w))
		}
	}
	return lines
}

// scannerHeldLines are the Held (only while held), Filed and Backlog facts.
func scannerHeldLines(f *ScannerFacts) []string {
	var out []string
	if f.HeldRuns > 0 {
		noun := "runs"
		if f.HeldRuns == 1 {
			noun = "run"
		}
		if f.GlobalCap {
			out = append(out, fmt.Sprintf("Held      at global_max_open since %s · %d %s skipped · open %d/%d across scanners",
				tz().DateTime(f.HeldSince), f.HeldRuns, noun, f.GlobalOpen, f.GlobalMax))
		} else {
			out = append(out, fmt.Sprintf("Held      at max_open since %s · %d %s skipped · open %d/%d",
				tz().DateTime(f.HeldSince), f.HeldRuns, noun, f.Open, f.MaxOpen))
		}
	}
	out = append(out, fmt.Sprintf("Filed     created %d issues in 7d, %d in 30d · %d open now (%d open findings)",
		f.Created7d, f.Created30d, f.Open, f.OpenFindings))
	switch {
	case f.Backlog == nil:
		out = append(out, "Backlog   unknown · no scan recorded since upgrade")
	case *f.Backlog == 0:
		out = append(out, "Backlog   none · from scan "+tz().DateTime(f.BacklogAt))
	default:
		out = append(out, fmt.Sprintf("Backlog   %d findings found but not filed · from scan %s", *f.Backlog, tz().DateTime(f.BacklogAt)))
	}
	return out
}

func scannerRunLines(m Model, g glyphs, w int) []string {
	var out []string
	for i, r := range m.scRuns {
		pre := "  "
		if i == m.scSel {
			pre = g.ptr + " "
		}
		took := "-"
		if !r.End.IsZero() && !r.Start.IsZero() {
			took = dur(r.End.Sub(r.Start))
		}
		sha := "-"
		if r.SHA != "" {
			sha = Trunc(r.SHA, 9)
		}
		held := ""
		if r.Held > 0 {
			held = fmt.Sprintf(" held %d", r.Held)
		}
		out = append(out, Trunc(fmt.Sprintf("%s%s  %-20s %-8s found %d filed %d%s closed %d  %s  %s",
			pre, scDur(r.Start), Clean(r.Outcome), sha, r.Found, r.Filed, held, r.Closed, took, usd(r.CostUSD)), w))
	}
	if len(out) == 0 {
		out = []string{dimStyle.Render("never run")}
	}
	return out
}

func scannerIssueLines(m Model, w int) []string {
	var out []string
	for _, is := range m.scIssues {
		state := "closed"
		if is.Open {
			state = "open"
		}
		out = append(out, Trunc(fmt.Sprintf("#%d  %-6s %d finding(s)  %s", is.Issue, state, is.Findings, Clean(is.Title)), w))
	}
	if len(out) == 0 {
		out = []string{dimStyle.Render("no issues filed")}
	}
	return out
}

// runLogView is the scrollable, read-only log of the selected run. Content is
// cleaned line by line, only for the lines on screen.
func runLogView(m Model, g glyphs, bodyH int) []string {
	w := m.width
	rows := m.fileRows()
	lines, seqs := m.scLines()
	scroll := m.scVP.top(seqs, rows)
	end := min(scroll+rows, len(lines))
	var in []string
	for _, l := range lines[scroll:end] {
		in = append(in, m.viewLine(l, m.hoffFor(m.scVP), w-4))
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
	in = append(in, markerRow(marker, m.scVP.indicator(true, m.logPrefs, w-4), w-4))
	title := "log"
	switch m.scLogState {
	case LogRunning:
		title = "log (running: live tail, unredacted, local only)"
	case LogRedacted:
		title = "log (redacted)"
	}
	return padTo(pack([]panel{{Trunc(title, w-8), "", g.light, in}}, w, bodyH), bodyH)
}

// scLines is the run log's lines with their sequence numbers.
func (m Model) scLines() ([]string, []uint64) {
	var lines []string
	switch {
	case !m.scLogLoaded:
		lines = []string{"loading..."}
	case m.scLogErr != "":
		lines = []string{"cannot read log: " + m.scLogErr}
	case m.scLogState == LogWithheld:
		lines = []string{"withheld: not redacted"}
		if m.scLogNote != "" {
			lines = []string{"withheld: " + m.scLogNote}
		}
	case m.scLogState == LogExpired:
		lines = []string{"log expired (7-day retention)"}
	case m.scLogState == LogNone:
		lines = []string{"no log for this run"}
	default:
		lines = m.scLogText
		if len(m.scSeqs) == len(lines) {
			return m.scFilter(lines, m.scSeqs)
		}
	}
	return m.scFilter(lines, seqRange(len(lines)))
}

// scFilter applies the filter and the wrap to the run log's lines.
func (m Model) scFilter(lines []string, seqs []uint64) ([]string, []uint64) {
	re := m.logFilter.re
	if m.logFilter.hides() {
		lines, seqs = keepMatching(lines, seqs, re)
	}
	if m.logPrefs.wrap == wrapOn {
		return wrapPlain(lines, seqs, m.width-4, re)
	}
	return lines, seqs
}
