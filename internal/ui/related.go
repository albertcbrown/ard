package ui

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// Kinds of a RelatedRow, in the order the panel lists them.
const (
	RelBlockedBy = "blocked_by"
	RelBlocking  = "blocking"
	RelParent    = "parent"
	RelSub       = "sub_issue"
	RelPR        = "pr"
)

// RelatedRow is one row of the Related panel. All strings are untrusted.
// Repo is "" for this repository; Number is 0 when unknown.
type RelatedRow struct {
	Kind, Name, Repo, State, Reason, Title string
	Number                                 int
	PR                                     bool
}

// Related is what a RelatedSource reports for one issue. Err is set when part
// of the read failed; Rows then holds what was read.
type Related struct {
	Rows []RelatedRow
	Err  string
}

// RelatedSource supplies the Related panel. It may block and read GitHub, so
// the UI calls it off the update loop and only when a detail page opens.
type RelatedSource interface {
	Related(ctx context.Context, n int) (Related, error)
}

// WithRelated enables the Related panel's lazy reads; nil keeps the panel to
// what the snapshot knows.
func (m Model) WithRelated(src RelatedSource) Model { m.related = src; return m }

type relatedLoadedMsg struct {
	issue int
	rel   Related
	err   error
}

// loadDetailRelated starts the load of the open detail's related issues once
// per issue shown. It runs after a key, never on a snapshot tick.
func (m Model) loadDetailRelated() (Model, tea.Cmd) {
	if !m.detail || m.related == nil || m.detailIssue <= 0 || m.detailRelatedFor == m.detailIssue {
		return m, nil
	}
	n, src := m.detailIssue, m.related
	m.detailRelatedFor, m.detailRelated, m.detailRelatedErr = n, nil, ""
	return m, func() tea.Msg {
		rel, err := src.Related(context.Background(), n)
		return relatedLoadedMsg{issue: n, rel: rel, err: err}
	}
}

func (m *Model) onRelatedLoaded(msg relatedLoadedMsg) {
	if !m.detail || msg.issue != m.detailIssue {
		return
	}
	if msg.err != nil {
		m.detailRelatedErr = msg.err.Error()
		return
	}
	r := msg.rel
	m.detailRelated = &r
}

// backEntry is one page to return to: a list (detail false) or an issue page.
type backEntry struct {
	view, selected     int
	detail             bool
	issue, scroll, job int
	focus, relatedSel  int
}

const (
	focusJobs    = 0
	focusRelated = 1
	focusDesc    = 2
)

// resetDetailPage clears the per-issue state of the detail page so the lazy
// loads run again for the issue now shown.
func (m *Model) resetDetailPage() {
	m.detailScroll, m.detailJob = 0, -1
	m.detailFocus, m.relatedSel = focusJobs, 0
	m.descFull, m.descFullScroll = false, 0
	m.detailRelated, m.detailRelatedFor, m.detailRelatedErr = nil, 0, ""
}

// openRelated pushes the current page and shows issue n, so esc comes back.
func (m *Model) openRelated(n int) {
	if n <= 0 || n == m.detailIssue {
		return
	}
	m.backStack = append(m.backStack, backEntry{view: m.view, selected: m.selected, detail: true,
		issue: m.detailIssue, scroll: m.detailScroll, job: m.detailJob, focus: m.detailFocus, relatedSel: m.relatedSel})
	m.detailIssue = n
	m.detailJobs, m.detailJobsFor, m.detailJobsErr = nil, 0, ""
	m.resetDetailPage()
}

// relatedRows is what the panel lists: the loaded rows, else what the
// snapshot knows (the blockers and the PR).
func (m Model) relatedRows() []RelatedRow {
	if m.detailRelated != nil {
		return m.detailRelated.Rows
	}
	if m.related != nil && m.detailRelatedErr == "" {
		return nil // still loading
	}
	var rows []RelatedRow
	if oi := findOpen(m.snap, m.detailIssue); oi != nil {
		for _, b := range oi.Blockers {
			rows = append(rows, blockerRow(b))
		}
	} else if cl, ok := m.snap.ClosedIssue(m.detailIssue); ok {
		for _, b := range cl.Blockers {
			rows = append(rows, blockerRow(b))
		}
	}
	if pr := m.detailPR(m.detailIssue); pr > 0 {
		rows = append(rows, RelatedRow{Kind: RelPR, Name: fmt.Sprintf("PR#%d", pr), Number: pr, PR: true})
	}
	return rows
}

func blockerRow(b snapshot.Blocker) RelatedRow {
	r := RelatedRow{Kind: RelBlockedBy, Name: b.Name, State: b.State, Reason: b.Reason}
	if i := strings.LastIndex(b.Name, "#"); i >= 0 {
		if i > 0 {
			r.Repo = b.Name[:i]
		}
		// A name that does not parse leaves Number at zero; "#12abc" still parses as 12.
		if _, err := fmt.Sscanf(b.Name[i:], "#%d", &r.Number); err != nil {
			r.Number = 0
		}
	}
	return r
}

var repoNameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

func (m Model) relSel(rows []RelatedRow) int {
	return min(max(m.relatedSel, 0), max(len(rows)-1, 0))
}

func (m *Model) relatedMove(d int) {
	rows := m.relatedRows()
	m.relatedSel = min(max(m.relSel(rows)+d, 0), max(len(rows)-1, 0))
}

// openSelectedRelated acts on the selected Related row: a same-repository
// issue opens its page, a PR or an issue of another repository the browser.
func (m *Model) openSelectedRelated() {
	rows := m.relatedRows()
	if len(rows) == 0 {
		return
	}
	r := rows[m.relSel(rows)]
	switch {
	case r.PR && r.Number > 0:
		if m.open != nil {
			m.openURL(r.Number, PRURL(m.Repo, r.Number))
		}
	case r.Repo != "" && r.Number > 0:
		if m.open == nil {
			return
		}
		if !repoNameRe.MatchString(r.Repo) {
			m.setToast("not a valid repository name")
			return
		}
		m.openURL(r.Number, fmt.Sprintf("https://github.com/%s/issues/%d", r.Repo, r.Number))
	case r.Number > 0:
		m.openRelated(r.Number)
	}
}

var relatedLabels = map[string]string{
	RelBlockedBy: "blocked by", RelBlocking: "blocking", RelParent: "parent", RelSub: "sub-issue", RelPR: "PR",
}

// relatedLines draws the panel's rows: at most max rows around the selection.
func relatedLines(m Model, rows []RelatedRow, w, max_ int, focused bool, mark string) []string {
	var out []string
	switch {
	case m.detailRelatedErr != "":
		out = append(out, dimStyle.Render("related not loaded: "+Trunc(Clean(m.detailRelatedErr), w-22)))
	case m.related != nil && m.detailRelated == nil:
		return []string{dimStyle.Render("loading…")}
	case m.detailRelated != nil && m.detailRelated.Err != "":
		out = append(out, dimStyle.Render("partly loaded: "+Trunc(Clean(m.detailRelated.Err), w-16)))
	}
	if len(rows) == 0 {
		return append(out, dimStyle.Render("No related issues."))
	}
	room := max(max_-len(out), 1)
	sel := m.relSel(rows)
	start := min(max(sel-room+1, 0), max(len(rows)-room, 0))
	nw := 0
	for _, r := range rows {
		nw = min(max(nw, len([]rune(Clean(r.Name)))), 16)
	}
	for k := start; k < min(start+room, len(rows)); k++ {
		r := rows[k]
		pre := "  "
		if focused && k == sel {
			pre = mark + " "
		}
		name := Clean(r.Name)
		if name == "" {
			name = fmt.Sprintf("#%d", r.Number)
		}
		st := Clean(r.State)
		if st != "" && Clean(r.Reason) != "" {
			st += " (" + Clean(r.Reason) + ")"
		}
		if st == "" && !r.PR {
			st = "unknown"
		}
		st = strings.TrimSpace(st)
		line := fmt.Sprintf("%s%-10s %-*s  %s  %s", pre, relatedLabels[r.Kind], nw, Trunc(name, nw), st, Clean(r.Title))
		line = Trunc(line, w)
		if r.State == "closed" {
			line = dimStyle.Render(line)
		}
		out = append(out, line)
	}
	if len(rows) > room {
		out = append(out, dimStyle.Render(fmt.Sprintf("%d of %d", sel+1, len(rows))))
	}
	return out
}
