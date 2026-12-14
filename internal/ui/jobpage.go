package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/keymap"
)

// NoRedactedCopy is shown for a job log that has no committed, redacted copy.
// The UI never reads a raw log path and never runs the redactor (invariant 7);
// the one exception is the live tail of a running job, which comes through
// AgentLogSource.
const NoRedactedCopy = "no redacted copy yet"

// JobTokens are a job's token counts.
type JobTokens struct{ Input, Output, CacheWrite, CacheRead int64 }

// JobFacts are the facts of one job. Every string is untrusted.
type JobFacts struct {
	ID, Stage, Role, Status string
	Attempt                 int
	Start, End              time.Time
	Duration                time.Duration
	CostUSD                 *float64
	Tokens                  *JobTokens
	FailReason, Branch      string
	PR                      int
}

// JobFile is one output file of a job. Present is false when it is not
// committed yet; Note then says why.
type JobFile struct {
	Label, Path string
	Present     bool
	Note        string
}

// JobSource supplies the job page. It may block (SQL, git), so the UI calls
// it only from a tea.Cmd. File accepts only paths Job listed for that job.
type JobSource interface {
	Job(ctx context.Context, id string) (JobFacts, []JobFile, error)
	File(ctx context.Context, jobID, path string) (content string, ok bool, err error)
	// IssueJobs returns every job of one issue, oldest first, uncapped.
	IssueJobs(ctx context.Context, issue int) ([]IssueJob, error)
	// Prompt returns what the job was told: the role prompt at the job's
	// config snapshot, the user message and the input file names.
	Prompt(ctx context.Context, jobID string) (JobPrompt, error)
}

// JobPrompt is what a job was told. Every string is untrusted. Note says what
// is missing or approximate; UserMessageOK is false when the message could
// only be rebuilt in part.
type JobPrompt struct {
	RolePrompt    string
	RolePromptOK  bool
	UserMessage   string
	UserMessageOK bool
	Inputs        []string
	Note          string
}

// IssueJob is one job of an issue as the detail page lists it. Duration is
// zero while the job runs; CostUSD is nil when unknown. Strings are untrusted.
type IssueJob struct {
	JobID, Stage, Role, Status string
	Attempt                    int
	Start, End                 time.Time
	Duration                   time.Duration
	CostUSD                    *float64
	PR                         int
}

type issueJobsLoadedMsg struct {
	issue int
	jobs  []IssueJob
	err   error
}

// loadDetailJobs starts the load of the open detail's jobs once per issue
// shown. It runs after a key, never on a snapshot tick.
func (m Model) loadDetailJobs() (Model, tea.Cmd) {
	if !m.detail || m.jobs == nil || m.detailIssue <= 0 || m.detailJobsFor == m.detailIssue {
		return m, nil
	}
	n, src := m.detailIssue, m.jobs
	m.detailJobsFor, m.detailJobs, m.detailJobsErr = n, nil, ""
	return m, func() tea.Msg {
		jobs, err := src.IssueJobs(context.Background(), n)
		return issueJobsLoadedMsg{issue: n, jobs: jobs, err: err}
	}
}

func (m *Model) onIssueJobsLoaded(msg issueJobsLoadedMsg) {
	if !m.detail || msg.issue != m.detailIssue {
		return
	}
	if msg.err != nil {
		m.detailJobsErr = msg.err.Error()
		return
	}
	m.detailJobs = msg.jobs
}

// WithJobs enables the job page; nil keeps enter inert on the issue detail.
func (m Model) WithJobs(src JobSource) Model { m.jobs = src; return m }

type jobLoadedMsg struct {
	id    string
	facts JobFacts
	files []JobFile
	err   error
}

type fileLoadedMsg struct {
	id, path string
	content  string
	ok       bool
	err      error
}

// openJob opens the job page for the selected job of the issue detail.
func (m *Model) openJob() tea.Cmd {
	jl := detailJobList(*m)
	if len(jl) == 0 || m.jobs == nil {
		return nil
	}
	id := jl[m.jobSel()].JobID
	m.jobPage, m.jobView, m.jobID = true, false, id
	m.jobFile, m.jobScroll = 0, 0
	m.jobFacts, m.jobFiles, m.jobErr, m.jobLoaded = nil, nil, "", false
	m.jobLive, m.jobLog, m.jobLogPaused, m.jobLogRaw = false, logHolder{}, false, false
	m.jobPrompt, m.jobPromptErr, m.jobPromptFor, m.jobPromptFolded = nil, "", "", false
	src := m.jobs
	return func() tea.Msg {
		f, files, err := src.Job(context.Background(), id)
		return jobLoadedMsg{id: id, facts: f, files: files, err: err}
	}
}

func (m *Model) onJobLoaded(msg jobLoadedMsg) {
	if !m.jobPage || msg.id != m.jobID {
		return
	}
	m.jobLoaded = true
	if msg.err != nil {
		if m.jobFacts == nil { // a failed refresh keeps the page shown
			m.jobErr = msg.err.Error()
		}
		return
	}
	f := msg.facts
	m.jobFacts, m.jobFiles = &f, msg.files
}

func (m *Model) onFileLoaded(msg fileLoadedMsg) {
	if !m.jobPage || !m.jobView || msg.id != m.jobID || m.jobFile >= len(m.jobFiles) || m.jobFiles[m.jobFile].Path != msg.path {
		return
	}
	m.jobText, m.jobTextErr, m.jobTextOK, m.jobTextLoaded = nil, "", msg.ok, true
	if msg.err != nil {
		m.jobTextErr = msg.err.Error()
		return
	}
	if msg.ok {
		m.jobText = strings.Split(strings.ReplaceAll(msg.content, "\r\n", "\n"), "\n")
	}
}

// jobKey handles a key on the job page.
func (m Model) jobKey(key string) (Model, tea.Cmd) {
	switch m.act(keymap.ScreenJob, key) {
	case "back":
		if m.jobView {
			m.jobView = false
		} else {
			m.jobPage = false // detailJob stays: the same job is selected
		}
	case "open":
		if m.jobView || m.jobFile >= len(m.jobFiles) {
			return m, nil
		}
		return m.openFile()
	case "move_down":
		if !m.jobView {
			m.jobFile = min(m.jobFile+1, max(len(m.jobFiles)-1, 0))
		} else if m.jobIsLog() {
			m.jobScrollBy(1)
		}
	case "move_up":
		if !m.jobView {
			m.jobFile = max(m.jobFile-1, 0)
		} else if m.jobIsLog() {
			m.jobScrollBy(-1)
		}
	case "raw_log":
		if m.jobView && m.jobIsLog() {
			m.jobLogRaw = !m.jobLogRaw
		}
	case "follow":
		if m.jobView && m.jobIsLog() {
			m.jobLogPaused = false
			m.jobScrollBy(1 << 20)
		}
	case "toggle_prompt":
		if m.jobView && m.jobIsLog() {
			m.jobPromptFolded = !m.jobPromptFolded
		}
	case "page_down":
		m.jobScrollBy(fileRows(m.height) - 1)
	case "page_up":
		m.jobScrollBy(-(fileRows(m.height) - 1))
	case "help":
		m.help = true
	case "quit":
		m.confirmQuit = true
	}
	return m, nil
}

// pageHint is the footer hint for the job and scanner pages. With the default
// keys it is def, unchanged; otherwise it names the effective keys. noun is the
// thing the move keys select and openWord what the open key does.
func (m Model) pageHint(s keymap.Screen, def, noun, openWord string, log bool) string {
	names := []string{"back", "move_down", "move_up", "open", "page_up", "page_down"}
	same := true
	for _, n := range names {
		a, b := m.km().Keys(s, n), defaultKeyMap().Keys(s, n)
		if strings.Join(a, " ") != strings.Join(b, " ") {
			same = false
		}
	}
	if same {
		return def
	}
	if log {
		return fmt.Sprintf("%s back  %s/%s scroll", m.keyLabel(s, "back"), m.keyLabel(s, "page_up"), m.keyLabel(s, "page_down"))
	}
	return fmt.Sprintf("%s back  %s/%s %s  %s %s", m.keyLabel(s, "back"), m.keyLabel(s, "move_down"), m.keyLabel(s, "move_up"), noun, m.keyLabel(s, "open"), openWord)
}

func defaultKeyMap() *keymap.KeyMap { return Model{}.km() }

// fileRows is how many content rows the file view shows at height h.
func fileRows(h int) int { return max(h-3-2-1, 1) }

func (m *Model) jobScrollBy(d int) {
	if !m.jobView {
		return
	}
	bottom := max(len(m.jobLines(m.width-4))-fileRows(m.height), 0)
	top := min(max(m.jobScroll, 0), bottom)
	if m.jobLive && !m.jobLogPaused {
		top = bottom
	}
	top = min(max(top+d, 0), bottom)
	m.jobScroll = top
	if m.jobLive {
		m.jobLogPaused = top < bottom
	}
}

func fileDisplayName(f JobFile) string { return Trunc(f.Label, 40) }

// renderJobPage draws the job page or the file view: two header rows and
// bodyH body rows.
func renderJobPage(m Model, bodyH int) []string {
	w := m.width
	g := mdGlyphs(m.ascii)
	name := Trunc(m.jobID, 30)
	if f := m.jobFacts; f != nil {
		name = Trunc(f.Stage+":"+f.Role, 40)
	}
	hint := m.pageHint(keymap.ScreenJob, "esc back  ↑/↓ file  enter view", "file", "view", false)
	if m.jobView {
		hint = m.pageHint(keymap.ScreenJob, "esc back  pgup/pgdn scroll", "", "", true)
	}
	if w < 100 {
		hint = "esc back"
	}
	l1 := joinEnds(titleStyle.Render(Trunc(fmt.Sprintf("ard › %s › #%d › job %s", m.Repo, m.detailIssue, name), w-4)), dimStyle.Render(hint), w)

	var body []string
	switch {
	case m.jobView:
		l2 := ""
		if m.jobFile < len(m.jobFiles) {
			l2 = "file " + fileDisplayName(m.jobFiles[m.jobFile]) + " (read-only)"
		}
		return append([]string{l1, l2}, fileView(m, g, bodyH)...)
	case m.jobs == nil:
		body = []string{"", "  job details unavailable"}
	case m.jobErr != "":
		body = []string{"", "  " + Trunc("cannot load job: "+m.jobErr, w-4)}
	case !m.jobLoaded:
		body = []string{"", "  loading..."}
	default:
		body = pack([]panel{
			{"Job", "", g.heavy, jobFactLines(m, w-4)},
			{"Output files", "", g.light, jobFileLines(m, g, w-4)},
		}, w, bodyH)
	}
	return append([]string{l1, withMeters(m, "job "+Trunc(m.jobID, w-8), w)}, padTo(body, bodyH)...)
}

func jobTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return tz().ShortSec(t)
}

func jobFactLines(m Model, w int) []string {
	f := m.jobFacts
	if f == nil {
		return nil
	}
	d := "-"
	if f.Duration > 0 {
		d = dur(f.Duration)
	}
	tok := "-"
	if t := f.Tokens; t != nil {
		tok = fmt.Sprintf("in %d  out %d  cache write %d  cache read %d", t.Input, t.Output, t.CacheWrite, t.CacheRead)
	}
	out := []string{
		Trunc("ID        "+f.ID, w),
		Trunc("Stage     "+f.Stage+":"+f.Role, w),
		Trunc(fmt.Sprintf("Status    %s · attempt %d", f.Status, f.Attempt), w),
		Trunc(fmt.Sprintf("Start     %s   End %s   Took %s", jobTime(f.Start), jobTime(f.End), d), w),
		Trunc("Cost      "+usd(f.CostUSD), w),
		Trunc("Tokens    "+tok, w),
	}
	if f.FailReason != "" {
		out = append(out, wrapText("Failed    "+f.FailReason, w, "")...)
	}
	if f.Branch != "" {
		out = append(out, Trunc("Branch    "+f.Branch, w))
	}
	if f.PR > 0 {
		out = append(out, Trunc(fmt.Sprintf("PR        https://github.com/%s/pull/%d", m.Repo, f.PR), w))
	}
	return out
}

func jobFileLines(m Model, g glyphs, w int) []string {
	var out []string
	for i, f := range m.jobFiles {
		pre := "  "
		if i == m.jobFile {
			pre = g.ptr + " "
		}
		l := fmt.Sprintf("%s%-12s %s", pre, Trunc(f.Label, 12), Trunc(f.Path, max(w-16, 8)))
		if !f.Present {
			note := f.Note
			if f.Label == "log" {
				note = NoRedactedCopy
			} else if note == "" {
				note = "not committed yet"
			}
			l = dimStyle.Render(Trunc(l+"  ("+Clean(note)+")", w))
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		out = []string{dimStyle.Render("no output files")}
	}
	return out
}

// fileView is the scrollable, read-only view of the open file. Content is
// cleaned line by line, only for the lines on screen.
func fileView(m Model, g glyphs, bodyH int) []string {
	w := m.width
	rows := fileRows(m.height)
	lines := m.jobLines(w - 4)
	bottom := max(len(lines)-rows, 0)
	scroll := min(max(m.jobScroll, 0), bottom)
	if m.jobLive && !m.jobLogPaused {
		scroll = bottom
	}
	end := min(scroll+rows, len(lines))
	var in []string
	for _, l := range lines[scroll:end] {
		in = append(in, Trunc(l, w-4))
	}
	for len(in) < rows {
		in = append(in, "")
	}
	marker := ""
	if scroll > 0 || end < len(lines) {
		marker = fmt.Sprintf("↑ %d more / ↓ %d more", scroll, len(lines)-end)
	}
	if lm := jobLogMarker(m); lm != "" {
		marker = lm + "  " + marker
	}
	marker = dimStyle.Render(Trunc(marker, w-4))
	in = append(in, marker)
	title := ""
	if m.jobFile < len(m.jobFiles) {
		f := m.jobFiles[m.jobFile]
		title = Trunc(f.Path, w-8)
		if f.Path == "" {
			title = Trunc(f.Label, w-8)
		}
	}
	return padTo(pack([]panel{{title, "", g.light, in}}, w, bodyH), bodyH)
}

// missingText says why a file has no content: for the log it is always the
// fixed "no redacted copy yet".
func missingText(m Model) string {
	if m.jobFile < len(m.jobFiles) {
		f := m.jobFiles[m.jobFile]
		if f.Label == "log" {
			return NoRedactedCopy
		}
		if f.Note != "" {
			return Clean(f.Note)
		}
	}
	return "not committed yet"
}

func (m Model) jobFileIs(label string) bool {
	return m.jobFile < len(m.jobFiles) && m.jobFiles[m.jobFile].Label == label
}

func (m Model) jobIsLog() bool { return m.jobFileIs("log") }

type promptLoadedMsg struct {
	id  string
	p   JobPrompt
	err error
}

type jobAgentLogMsg struct {
	id  string
	res AgentLogResult
	err error
}

// loadPrompt starts the load of the job's prompt, once per job page.
func (m *Model) loadPrompt() tea.Cmd {
	if m.jobs == nil || m.jobPromptFor == m.jobID {
		return nil
	}
	m.jobPromptFor = m.jobID
	src, id := m.jobs, m.jobID
	return func() tea.Msg {
		p, err := src.Prompt(context.Background(), id)
		return promptLoadedMsg{id: id, p: p, err: err}
	}
}

func (m *Model) onPromptLoaded(msg promptLoadedMsg) {
	if !m.jobPage || msg.id != m.jobID {
		return
	}
	if msg.err != nil {
		m.jobPrompt, m.jobPromptErr = nil, Clean(msg.err.Error())
	} else {
		p := msg.p
		m.jobPrompt, m.jobPromptErr = &p, ""
	}
	m.fillPromptText()
}

// fillPromptText shows the prompt in the open prompt file view.
func (m *Model) fillPromptText() {
	if !m.jobView || !m.jobFileIs("prompt") {
		return
	}
	switch {
	case m.jobPrompt != nil:
		m.jobText, m.jobTextErr, m.jobTextOK, m.jobTextLoaded = promptLines(*m.jobPrompt), "", true, true
	case m.jobPromptErr != "":
		m.jobText, m.jobTextErr, m.jobTextOK, m.jobTextLoaded = nil, m.jobPromptErr, false, true
	}
}

func textLines(s string) []string {
	return strings.Split(strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n")
}

// promptLines lays out what a job was told. Callers clean each line when it
// is drawn.
func promptLines(p JobPrompt) []string {
	var out []string
	out = append(out, "Role prompt")
	if p.RolePromptOK {
		out = append(out, textLines(p.RolePrompt)...)
	} else {
		out = append(out, "  (not available)")
	}
	um := "User message"
	if !p.UserMessageOK && p.UserMessage != "" {
		um += " (partly rebuilt)"
	}
	out = append(out, "", um)
	if p.UserMessage != "" {
		out = append(out, textLines(p.UserMessage)...)
	} else {
		out = append(out, "  (not available)")
	}
	out = append(out, "", "Input files (untrusted, names only)")
	for _, n := range p.Inputs {
		out = append(out, "  - "+n)
	}
	if len(p.Inputs) == 0 {
		out = append(out, "  (none)")
	}
	if p.Note != "" {
		out = append(out, "", "Note: "+p.Note)
	}
	return out
}

// promptHeader is the collapsible prompt section at the top of the log view.
func promptHeader(m Model) []string {
	open, shut := "▾", "▸"
	if m.ascii {
		open, shut = "v", ">"
	}
	switch {
	case m.jobPromptErr != "":
		return []string{shut + " prompt: cannot read: " + m.jobPromptErr}
	case m.jobPrompt == nil:
		return []string{shut + " prompt (loading...)"}
	}
	lines := promptLines(*m.jobPrompt)
	if m.jobPromptFolded {
		return []string{fmt.Sprintf("%s prompt (%d lines)", shut, len(lines))}
	}
	return append(append([]string{open + " prompt"}, lines...), "")
}

// jobLines is every line of the open file view, wrapped to width w.
func (m Model) jobLines(w int) []string {
	if m.jobIsLog() {
		return append(promptHeader(m), m.jobLogBody(w)...)
	}
	return m.jobBody()
}

func (m Model) jobBody() []string {
	switch {
	case !m.jobTextLoaded:
		return []string{"loading..."}
	case m.jobTextErr != "":
		return []string{"cannot read file: " + m.jobTextErr}
	case !m.jobTextOK:
		return []string{missingText(m)}
	}
	return m.jobText
}

func (m Model) jobLogBody(w int) []string {
	if !m.jobLive {
		return m.jobBody()
	}
	switch {
	case m.jobLogErr != "":
		return []string{"agent log: " + m.jobLogErr}
	case !m.jobLogLoaded:
		return []string{"loading agent log..."}
	case len(m.jobLog.entries) == 0:
		return []string{"waiting for output"}
	}
	return renderLogItems(mergeLog(nil, 0, m.jobLog.entries, m.jobLogRaw, m.ascii), m.jobLog.trimmed, w)
}

// jobLogMarker is the state line of the log view.
func jobLogMarker(m Model) string {
	if !m.jobPage || !m.jobView || !m.jobIsLog() {
		return ""
	}
	mode := "parsed"
	if m.jobLogRaw {
		mode = "raw"
	}
	switch {
	case m.jobLive && m.jobLogPaused:
		return "live · paused · " + mode
	case m.jobLive:
		return "live · following · " + mode
	case m.jobTextOK:
		return "finished · filtered log"
	}
	return ""
}

// openFile opens the selected file: the log of a running job tails live, the
// prompt comes from JobSource.Prompt and anything else from File.
func (m Model) openFile() (Model, tea.Cmd) {
	f := m.jobFiles[m.jobFile]
	m.jobView, m.jobScroll = true, 0
	m.jobText, m.jobTextErr, m.jobTextOK, m.jobTextLoaded = nil, "", false, false
	m.jobLive, m.jobLog, m.jobLogPaused, m.jobLogErr, m.jobLogLoaded = false, logHolder{}, false, "", false
	switch f.Label {
	case "prompt":
		m.jobTextLoaded = m.jobs == nil
		if c := m.loadPrompt(); c != nil {
			return m, c
		}
		m.fillPromptText()
		return m, nil
	case "log":
		if m.jobs == nil {
			m.jobTextLoaded = true
			return m, nil
		}
		cmds := []tea.Cmd{m.loadPrompt()}
		if m.agentLog != nil && m.jobFacts != nil && m.jobFacts.Status == "running" {
			m.jobLive = true
			cmds = append(cmds, m.jobAgentLogCmd())
		} else {
			cmds = append(cmds, m.jobFileCmd(f))
		}
		return m, tea.Batch(cmds...)
	}
	return m, m.jobFileCmd(f)
}

// jobFileCmd loads the committed file f; a file that is not committed shows
// its note at once.
func (m *Model) jobFileCmd(f JobFile) tea.Cmd {
	if !f.Present || m.jobs == nil {
		m.jobTextLoaded = true
		return nil
	}
	src, id := m.jobs, m.jobID
	return func() tea.Msg {
		c, ok, err := src.File(context.Background(), id, f.Path)
		return fileLoadedMsg{id: id, path: f.Path, content: c, ok: ok, err: err}
	}
}

func (m Model) jobAgentLogCmd() tea.Cmd {
	src, id := m.agentLog, m.jobID
	return func() tea.Msg {
		res, err := src.AgentLog(context.Background(), id)
		return jobAgentLogMsg{id: id, res: res, err: err}
	}
}

// jobLogRefresh runs on each tick: while a running job's log is open it
// reloads the job (to notice the end) and the tail.
func (m *Model) jobLogRefresh() tea.Cmd {
	if !m.jobPage || !m.jobView || !m.jobLive || m.jobs == nil || m.agentLog == nil {
		return nil
	}
	src, id := m.jobs, m.jobID
	return tea.Batch(m.jobAgentLogCmd(), func() tea.Msg {
		f, files, err := src.Job(context.Background(), id)
		return jobLoadedMsg{id: id, facts: f, files: files, err: err}
	})
}

// jobLogSwitch runs after the job was reloaded: when a job whose log is shown
// live has ended, the tail is dropped and the committed copy is loaded.
func (m *Model) jobLogSwitch(was bool) tea.Cmd {
	if !was || !m.jobLive || m.jobFacts == nil || m.jobFacts.Status == "running" || !m.jobIsLog() {
		return nil
	}
	m.jobLive, m.jobLog, m.jobLogPaused = false, logHolder{}, false
	m.jobLogState, m.jobLogNote, m.jobLogErr = "", "", ""
	m.jobText, m.jobTextErr, m.jobTextOK, m.jobTextLoaded = nil, "", false, false
	return m.jobFileCmd(m.jobFiles[m.jobFile])
}

func (m *Model) onJobAgentLog(msg jobAgentLogMsg) {
	if !m.jobPage || !m.jobView || !m.jobLive || msg.id != m.jobID {
		return
	}
	if msg.err != nil {
		m.jobLogErr = Clean(msg.err.Error())
		return
	}
	m.jobLogErr, m.jobLogLoaded = "", true
	running := m.jobFacts != nil && m.jobFacts.Status == "running"
	if msg.res.State == LogRunning && !running {
		// A finished job never shows tail content.
		m.jobLog = logHolder{}
		m.jobLogState, m.jobLogNote = LogWithheld, "job finished; reloading the filtered log"
		return
	}
	m.jobLogState, m.jobLogNote = msg.res.State, msg.res.Note
	if msg.res.State != LogRunning {
		m.jobLog = logHolder{}
		for _, e := range msg.res.Entries {
			m.jobLog.entries = append(m.jobLog.entries, logEntry{e, m.clock()})
		}
		m.jobLog.trim()
		return
	}
	m.jobLog.mergeTail(msg.res.Entries, m.clock())
}
