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
// The UI never reads a raw log and never runs the redactor (invariant 7).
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
	oi := findOpen(m.snap, m.detailIssue)
	if oi == nil || len(oi.Timeline) == 0 || m.jobs == nil {
		return nil
	}
	i := len(oi.Timeline) - 1 - min(max(m.detailJob, 0), len(oi.Timeline)-1)
	id := oi.Timeline[i].JobID
	m.jobPage, m.jobView, m.jobID = true, false, id
	m.jobFile, m.jobScroll = 0, 0
	m.jobFacts, m.jobFiles, m.jobErr, m.jobLoaded = nil, nil, "", false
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
		m.jobErr = msg.err.Error()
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
	case "move_down":
		if !m.jobView {
			m.jobFile = min(m.jobFile+1, max(len(m.jobFiles)-1, 0))
		}
	case "move_up":
		if !m.jobView {
			m.jobFile = max(m.jobFile-1, 0)
		}
	case "open":
		if m.jobView || m.jobFile >= len(m.jobFiles) {
			return m, nil
		}
		f := m.jobFiles[m.jobFile]
		m.jobView, m.jobScroll = true, 0
		m.jobText, m.jobTextErr, m.jobTextOK, m.jobTextLoaded = nil, "", false, false
		if !f.Present || m.jobs == nil {
			m.jobTextLoaded = true
			return m, nil
		}
		src, id := m.jobs, m.jobID
		return m, func() tea.Msg {
			c, ok, err := src.File(context.Background(), id, f.Path)
			return fileLoadedMsg{id: id, path: f.Path, content: c, ok: ok, err: err}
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
	m.jobScroll = min(max(m.jobScroll+d, 0), max(len(m.jobText)-fileRows(m.height), 0))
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
	var lines []string
	switch {
	case !m.jobTextLoaded:
		lines = []string{"loading..."}
	case m.jobTextErr != "":
		lines = []string{"cannot read file: " + m.jobTextErr}
	case !m.jobTextOK:
		lines = []string{missingText(m)}
	default:
		lines = m.jobText
	}
	scroll := min(max(m.jobScroll, 0), max(len(lines)-rows, 0))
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
		marker = dimStyle.Render(fmt.Sprintf("↑ %d more / ↓ %d more", scroll, len(lines)-end))
	}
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
