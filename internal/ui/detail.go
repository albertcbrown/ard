package ui

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/mirror"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// detailWide is the width from which the drill-in uses two columns.
const detailWide = 120

// openDetail is the one hook the views call: it remembers the view and the
// selection and shows the full-screen detail of issue n.
func (m *Model) openDetail(n int) {
	if n <= 0 {
		return
	}
	m.backStack = []backEntry{{view: m.view, selected: m.selected}}
	m.detail, m.detailIssue = true, n
	m.resetDetailPage()
}

// closeDetail goes back one page: to the issue page it was opened from, or
// else leaves the detail and restores the view and the selection.
func (m *Model) closeDetail() {
	var e backEntry
	if n := len(m.backStack); n > 0 {
		e = m.backStack[n-1]
		m.backStack = m.backStack[:n-1]
	}
	m.detailJobs, m.detailJobsFor, m.detailJobsErr = nil, 0, ""
	m.detailRelated, m.detailRelatedFor, m.detailRelatedErr = nil, 0, ""
	m.descFull, m.descFullScroll = false, 0
	if e.detail {
		m.detailIssue, m.detailScroll, m.detailJob = e.issue, e.scroll, e.job
		m.detailFocus, m.relatedSel = e.focus, e.relatedSel
		return
	}
	m.detail = false
	m.view, m.selected = e.view, e.selected
	if m.view == 1 {
		m.popDash()
	}
	if m.view == 2 {
		m.selectCardIssue(m.detailIssue)
	}
	if m.view == 6 {
		m.selectListIssue(m.detailIssue)
	}
	m.move(0)
}

// blockedIssues are the numbers of the open issues that have a blocking reason.
func blockedIssues(s snapshot.Snapshot) []int {
	var out []int
	for _, o := range s.Open {
		if o.Block != nil {
			out = append(out, o.Number)
		}
	}
	return out
}

// nextBlocked moves the detail to the next (d=1) or previous (d=-1) blocked issue.
func (m *Model) nextBlocked(d int) {
	ns := blockedIssues(m.snap)
	if len(ns) == 0 {
		return
	}
	for i, n := range ns {
		if n == m.detailIssue {
			m.detailIssue = ns[(i+d+len(ns))%len(ns)]
			m.resetDetailPage()
			return
		}
	}
	if d > 0 {
		m.detailIssue = ns[0]
	} else {
		m.detailIssue = ns[len(ns)-1]
	}
	m.resetDetailPage()
}

// wrapText cleans text and wraps it to w cells, each line starting with prefix.
func wrapText(text string, w int, prefix string) []string {
	text = Clean(text)
	if text == "" {
		return nil
	}
	var out []string
	for _, l := range strings.Split(ansi.Wrap(text, max(w-ansi.StringWidth(prefix), 4), ""), "\n") {
		out = append(out, prefix+l)
	}
	return out
}

// ardSaid is the quote of what ard recorded for the issue. The snapshot holds
// no comment text, so it is built from the close-out and the blocking reason.
func ardSaid(oi *snapshot.OpenIssue, w int) []string {
	if oi == nil {
		return nil
	}
	var out []string
	if c := oi.Closeout; c.Phase != "" || c.Status != "" {
		out = append(out, wrapText(fmt.Sprintf("close-out %s: %s", c.Phase, c.Status), w, "┊ ")...)
	}
	if oi.Closeout.Reason != "" {
		out = append(out, wrapText(oi.Closeout.Reason, w, "┊ ")...)
	}
	if oi.Block != nil && oi.Block.Text != "" {
		out = append(out, wrapText(oi.Block.Text, w, "┊ ")...)
	}
	if len(oi.Blockers) > 0 {
		out = append(out, "Blocked by:")
		for _, b := range oi.Blockers {
			st := b.State
			if st == "" {
				st = "unreadable, treated as open"
			} else if b.Reason != "" {
				st += " (" + b.Reason + ")"
			}
			out = append(out, "┊ "+Clean(b.Name)+"  "+Clean(st))
		}
	}
	if len(out) > 0 {
		out = append(out, "", dimStyle.Render("Written by ard."))
	}
	return out
}

// panel is a titled box with content and a lowest priority for cutting.
type panel struct {
	title, right string
	set          [6]string
	lines        []string
}

// pack stacks panels in order into h rows of width w. A panel that does not
// fit whole is cut and marked with …; the panels after it are dropped.
func pack(ps []panel, w, h int) []string {
	var out []string
	for _, p := range ps {
		room := h - len(out)
		if room < 3 {
			break
		}
		lines := make([]string, len(p.lines))
		for i, l := range p.lines {
			lines[i] = " " + l
		}
		need := len(lines) + 2
		if need > room {
			lines = append(append([]string{}, lines[:room-3]...), " …")
			need = room
		}
		out = append(out, box(p.set, p.title, p.right, lines, w, need)...)
	}
	for len(out) < h {
		out = append(out, strings.Repeat(" ", w))
	}
	return out
}

func tickOf(s snapshot.Snapshot, loop string) (snapshot.TickView, bool) {
	for _, t := range s.Ticks {
		if t.Loop == loop {
			return t, true
		}
	}
	return snapshot.TickView{}, false
}

// thenLine is the next tick of the claiming loop and the ETA after acting.
func thenLine(s snapshot.Snapshot, now time.Time) string {
	next := "?"
	if t, ok := tickOf(s, "worker"); ok {
		paused := false
		for _, p := range s.Pause {
			paused = paused || p.Loop == "worker"
		}
		next = countdown(t, t.Active, paused, s.TakenAt)
	}
	eta := "?"
	for _, q := range s.Queued {
		if q.ETA.Known {
			eta = etaRemaining(q.ETA, now)
			if q.ETA.PastMedianAt.IsZero() {
				eta += dimStyle.Render(" (" + absTime(q.ETA.At) + ")")
			}
			break
		}
	}
	return fmt.Sprintf("Then      next worker tick %s · ETA after acting %s", next, eta)
}

func jobName(t snapshot.TimelineEntry) string { return t.Stage + ":" + t.Role }

// detailTitle finds the title of issue n anywhere in the snapshot.
func detailTitle(s snapshot.Snapshot, n int, oi *snapshot.OpenIssue) string {
	if oi != nil {
		return oi.Title
	}
	for _, q := range s.Queue {
		if q.Issue == n {
			return q.Title
		}
	}
	for _, r := range s.Running {
		if r.Issue == n {
			return r.Title
		}
	}
	return ""
}

// renderDetail draws the full-screen detail of m.detailIssue from the
// snapshot only. It returns the two header rows and bodyH body rows.
func renderDetail(m Model, bodyH int) []string {
	rows, _ := renderDetailW(m, bodyH)
	return rows
}

// renderDetailW is renderDetail that also returns the number of Description
// rows it drew, so scrolling can clamp against what is on screen.
func renderDetailW(m Model, bodyH int) ([]string, int) {
	m.fixFocus()
	s, w, n := m.snap, m.width, m.detailIssue
	g := mdGlyphs(m.ascii)
	oi := findOpen(s, n)
	title := detailTitle(s, n, oi)
	for _, x := range s.Finished {
		if title == "" && x.Issue == n {
			title = x.Title
		}
	}

	blocked := blockedIssues(s)
	pos := ""
	for i, b := range blocked {
		if b == n {
			pos = fmt.Sprintf("  (%d of %d)", i+1, len(blocked))
		}
	}
	hint := m.expandRow(keymap.ScreenIssueDetail, "esc back  {panel_left}/{panel_right} panel  ↑/↓ row  enter open  {next_blocked}/{prev_blocked} next blocked") + pos
	if m.detailFocus == focusDesc {
		hint = m.expandRow(keymap.ScreenIssueDetail, "esc back  {panel_left}/{panel_right} panel  ↑/↓ scroll  enter full page  {next_blocked}/{prev_blocked} next blocked") + pos
	}
	if w < 100 {
		hint = "esc back" + pos
	}
	l1 := joinEnds(titleStyle.Render(Trunc(fmt.Sprintf("ard › %s › #%d  %s", m.Repo, n, title), w-4)), dimStyle.Render(hint), w)

	var block *snapshot.BlockReason
	var need *snapshot.NeedsItem
	var queued *snapshot.QueueItem
	if oi != nil {
		block = oi.Block
	}
	for i := range s.NeedsYou {
		if s.NeedsYou[i].Issue == n {
			need = &s.NeedsYou[i]
			break
		}
	}
	for i := range s.Queue {
		if s.Queue[i].Issue == n {
			queued = &s.Queue[i]
			break
		}
	}
	if block == nil && queued != nil {
		b := snapshot.BlockReason{Code: snapshot.BlockAwaiting, Text: "plan ready, waiting for approval", Clear: "add ard:approved"}
		block = &b
	}
	status := "no longer open"
	switch {
	case block != nil && block.Code == snapshot.BlockWaiting:
		status = blueStyle.Render("~ WAITING") + "  " + Clean(block.Text) + " · " + clockText(s, true)
	case block != nil:
		status = warnStyle.Render("! BLOCKED") + "  " + Clean(block.Code) + " · " + clockText(s, true)
	case oi != nil:
		status = "open · not blocked · " + clockText(s, true)
	}
	status += queueText(oi)
	head := []string{l1, withMeters(m, status, w)}

	jl := detailJobList(m)
	var fin *snapshot.FinishedView
	for i := range s.Finished {
		if s.Finished[i].Issue == n {
			fin = &s.Finished[i]
		}
	}
	cl, hasClosed := s.ClosedIssue(n)
	if oi == nil && queued == nil && !hasClosed && fin == nil && len(jl) == 0 {
		body := []string{"", "  #" + fmt.Sprint(n) + " is no longer open. Press esc to go back."}
		return append(head, padTo(body, bodyH)...), 0
	}
	closed := oi == nil && queued == nil
	outside := closed && !hasClosed
	if closed {
		status = closedText(cl, hasClosed, fin, s.TakenAt)
		head[1] = withMeters(m, status, w)
	}
	if title == "" && hasClosed {
		title = cl.Title
	}
	if title == "" {
		head[0] = joinEnds(titleStyle.Render(Trunc(fmt.Sprintf("ard › %s › #%d", m.Repo, n), w-4)), dimStyle.Render(hint), w)
	} else {
		head[0] = joinEnds(titleStyle.Render(Trunc(fmt.Sprintf("ard › %s › #%d  %s", m.Repo, n, title), w-4)), dimStyle.Render(hint), w)
	}

	wide := w >= detailWide
	cw := w
	if wide {
		cw = w * 6 / 10
	}
	rw := w - cw
	inner := func(width int) int { return width - 4 }

	// Why ard stopped.
	var why []string
	if block != nil {
		why = append(why, wrapText("Rule      "+block.Code+": "+block.Text, inner(cw), "")...)
	}
	if oi != nil && (oi.Closeout.Phase != "" || oi.Closeout.Status != "") {
		why = append(why, wrapText(fmt.Sprintf("Held      close-out %s %s %s", oi.Closeout.Phase, oi.Closeout.Status, oi.Closeout.Reason), inner(cw), "")...)
	}
	if need != nil && need.Text != "" {
		why = append(why, wrapText("Needs     "+need.Text, inner(cw), "")...)
	}
	if len(why) == 0 {
		why = []string{"Nothing is stopping ard on this issue."}
	}

	// What you should do.
	var steps []string
	var clear string
	switch {
	case need != nil && need.Clear != "":
		clear = need.Clear
	case block != nil:
		clear = block.Clear
	}
	if clear != "" {
		steps = append(steps, wrapText("1  "+clear, inner(cw), "")...)
		steps = append(steps, wrapText("2  ard picks it up at its next tick.", inner(cw), "")...)
		steps = append(steps, "", Trunc(thenLine(s, m.clock()), inner(cw)))
	} else {
		steps = []string{"Nothing for you to do here."}
	}

	// Facts.
	var lab []string
	var author, descBody string
	switch {
	case oi != nil:
		lab, author, descBody = oi.Labels, oi.Author, oi.Body
	case hasClosed:
		lab, author, descBody = cl.Labels, cl.Author, cl.Body
	}
	pr := m.detailPR(n)
	var facts []string
	facts = append(facts, Trunc("issue  "+IssueURL(m.Repo, n), inner(cw)))
	if queued != nil && queued.PlanURL != "" {
		facts = append(facts, Trunc("plan   "+queued.PlanURL, inner(cw)))
	}
	byPR := "no PR"
	if pr > 0 {
		byPR = fmt.Sprintf("PR #%d  %s", pr, PRURL(m.Repo, pr))
	}
	if !outside {
		who := author
		if who == "" {
			who = "-"
		}
		byPR = "by " + who + " · " + byPR
	}
	facts = append(facts, Trunc(byPR, inner(cw)))
	if outside {
		facts = append(facts, wrapText("note   older than the closed-issue cache (7 days): description, labels and reporter are not kept", inner(cw), "")...)
	} else {
		var cls []string
		for _, l := range sortLabels(lab) {
			cls = append(cls, Clean(l))
		}
		if len(cls) == 0 {
			facts = append(facts, "labels "+dimStyle.Render("none known"))
		} else {
			for i, l := range wrapText(strings.Join(cls, "  "), inner(cw)-7, "") {
				pre := "       "
				if i == 0 {
					pre = "labels "
				}
				facts = append(facts, pre+l)
			}
		}
	}
	facts = append(facts, wrapText("totals "+detailTotals(jl, fin, closed, cl, hasClosed, m.clock()), inner(cw), "")...)

	// Description and jobs.
	descH := panelRows(bodyH)
	allDesc := m.descText(descBody, descWidth(w))
	focusD := m.detailFocus == focusDesc
	dwin := descH
	if focusD {
		if wide {
			factsH := len(facts) + 2
			dwin = max(bodyH-factsH-2, 1)
		} else {
			dwin = max(min(len(allDesc)+2, bodyH-6), 5) - 2
		}
	}
	descTitle, descRight, desc := descWindow(allDesc, m.detailScroll, dwin, g, focusD, m.ascii)
	var jobs []string
	switch {
	case m.detailJobsErr != "":
		jobs = []string{dimStyle.Render("jobs not loaded: " + Trunc(m.detailJobsErr, inner(cw)-18))}
	case len(jl) > 0:
		jmark := g.ptr
		if m.detailFocus != focusJobs {
			jmark = " "
		}
		jobs = jobRows(jl, m.jobSel(), inner(cw), descH, jmark, m.clock())
	default:
		jobs = []string{dimStyle.Render("no jobs recorded")}
	}
	life := "-"
	right := ""
	if iv := findView(s, n); iv != nil {
		life = usd(iv.CostUSD)
		if iv.Period != "" {
			life += " (" + iv.Period + ")"
		}
		right = "lifetime " + life
	}
	session := "-"
	if !s.SessionFrom.IsZero() && s.Spend.Session.Any {
		session = fmt.Sprintf("$%.2f", s.Spend.Session.USD)
	}
	if !closed {
		jobs = append(jobs, fmt.Sprintf("lifetime %s · this session (all issues) %s", life, session))
	}

	said := ardSaid(oi, inner(cw))
	if len(said) == 0 {
		said = []string{dimStyle.Render("no close-out recorded")}
	}

	pWhy := panel{"Why ard stopped", "", g.heavy, why}
	pSaid := panel{"What ard said", "", g.light, said}
	pDo := panel{"What you should do", "", g.double, steps}
	pFacts := panel{"Facts", "", g.light, facts}
	pDesc := panel{descTitle, descRight, g.light, desc}
	if focusD {
		pDesc.set = g.heavy
	}
	pJobs := panel{"Jobs & cost", right, g.light, jobs}
	relRows := m.relatedRows()
	pRel := panel{"Related", "", g.light, relatedLines(m, relRows, inner(cw), descH, m.detailFocus == focusRelated, g.ptr)}
	if m.related == nil && !hasLinked(relRows) {
		pRel.lines = nil // nothing known and no source: keep the page as it was
	}

	var body []string
	switch {
	case focusD && !wide && closed:
		body = pack(append([]panel{pDesc}, withRelated([]panel{pFacts, pJobs}, pRel)...), w, bodyH)
	case focusD && !wide:
		body = pack(append([]panel{pDesc}, withRelated([]panel{pWhy, pDo, pJobs}, pRel, pFacts, pSaid)...), w, bodyH)
	case closed && wide:
		body = joinCols(pack(withRelated([]panel{pJobs}, pRel), cw, bodyH), pack(descPanels(outside, pFacts, pDesc), rw, bodyH))
	case closed:
		body = pack(append(withRelated([]panel{pFacts, pJobs}, pRel), descPanels(outside, pDesc)...), w, bodyH)
	case wide:
		body = joinCols(pack(withRelated([]panel{pWhy, pDo, pJobs}, pRel, pSaid), cw, bodyH), pack([]panel{pFacts, pDesc}, rw, bodyH))
	default:
		body = pack(withRelated([]panel{pWhy, pDo, pJobs}, pRel, pFacts, pDesc, pSaid), w, bodyH)
	}
	return append(head, body...), dwin
}

// sortLabels returns the labels with the ard: ones first, otherwise in order.
func sortLabels(ls []string) []string {
	out := make([]string, 0, len(ls))
	for _, l := range ls {
		if strings.HasPrefix(strings.ToLower(l), labels.Prefix) {
			out = append(out, l)
		}
	}
	for _, l := range ls {
		if !strings.HasPrefix(strings.ToLower(l), labels.Prefix) {
			out = append(out, l)
		}
	}
	return out
}

// descWidth is the content width of the description and jobs panels.
func descWidth(w int) int {
	if w >= detailWide {
		return w - w*6/10 - 4
	}
	return w - 4
}

// descAll is the cleaned, wrapped description. It keeps line breaks, blank
// lines, headings and list items (with a hanging indent); text only.
func descAll(body string, w int) []string {
	out, _ := descAllCut(body, w)
	return out
}

// descRaw is the screen lines of one source line of the description.
func descRaw(raw string, w int) []string {
	l := strings.TrimRight(Clean(raw), " ")
	if strings.TrimSpace(l) == "" {
		return []string{""}
	}
	var out []string
	hang := listIndent(l)
	for i, p := range wrapText(l, w-hang, "") {
		if i > 0 {
			p = strings.Repeat(" ", hang) + p
		}
		out = append(out, p)
	}
	if strings.HasPrefix(strings.TrimSpace(l), "#") {
		out[len(out)-1] = titleStyle.Render(out[len(out)-1])
	}
	return out
}

// descMaxLines is how many screen lines the page draws of a description.
const descMaxLines = 2000

// descAllCut is descAll, and whether the line limit cut the text.
func descAllCut(body string, w int) ([]string, bool) {
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	var out []string
	cut := false
	for _, raw := range strings.Split(body, "\n") {
		if len(out) >= descMaxLines {
			cut = true
			break
		}
		out = append(out, descRaw(raw, w)...)
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out, cut
}

// descText is descAll plus, when the stored body was cut at the storage or
// line limit, a last line saying so.
func (m Model) descText(body string, w int) []string {
	out, cut := descAllCut(body, w)
	if len(out) == 0 {
		return out
	}
	if len(body) >= mirror.MaxBodyBytes-3 {
		cut = true
	}
	if cut {
		out = append(out, dimStyle.Render("… the rest is not kept here; "+m.keyLabel(keymap.ScreenIssueDetail, "open_browser")+" opens the issue on GitHub"))
	}
	return out
}

// sourceLine is the index of the body line shown at screen line scroll when
// the text is wrapped to w, and screenLine the reverse at another width.
func sourceLine(body string, w, scroll int) int {
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	at := 0
	for i, raw := range strings.Split(body, "\n") {
		at += len(descRaw(raw, w))
		if at > scroll {
			return i
		}
	}
	return 0
}

func screenLine(body string, w, src int) int {
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	at := 0
	for i, raw := range strings.Split(body, "\n") {
		if i >= src {
			break
		}
		at += len(descRaw(raw, w))
	}
	return at
}

// listIndent is the hanging indent of a list item line: the leading spaces
// plus its marker (-, *, +, or 1.), else 0.
func listIndent(l string) int {
	t := strings.TrimLeft(l, " ")
	lead := len(l) - len(t)
	for _, mk := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(t, mk) {
			return lead + 2
		}
	}
	i := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	if i > 0 && i < 4 && strings.HasPrefix(t[i:], ". ") {
		return lead + i + 2
	}
	return 0
}

// descWindow is the title, right label and rows of the Description panel
// for h rows of all from scroll. The title carries the position when not
// everything fits.
func descWindow(all []string, scroll, h int, g glyphs, focused, ascii bool) (string, string, []string) {
	title := "Description"
	if focused {
		title = g.ptr + " " + title
	}
	if len(all) == 0 {
		return title, "", []string{dimStyle.Render("no description")}
	}
	if len(all) <= h {
		return title, "", all
	}
	scroll = min(max(scroll, 0), len(all)-h)
	end := min(scroll+h, len(all))
	dot, dash, more := " · ", "–", "↓ more"
	if ascii {
		dot, dash, more = " - ", "-", "v more"
	}
	title += fmt.Sprintf("%s%d%s%d of %d", dot, scroll+1, dash, end, len(all))
	right := ""
	if end < len(all) {
		right = more
	}
	return title, right, append([]string{}, all[scroll:end]...)
}

// jobRows is the job table, oldest first, with the selected row marked and at
// most rows rows of jobs shown around it. A running job's duration is live.
func jobRows(jl []IssueJob, sel, w, rows int, mark string, now time.Time) []string {
	n := len(jl)
	sel = min(max(sel, 0), n-1)
	start := min(max(sel-rows+1, 0), max(n-rows, 0))
	sw := min(max(w-37, 6), 15)
	out := []string{Trunc(fmt.Sprintf("  %-3s %-5s %-*s %-3s %-7s %-6s %s", "#", "start", sw, "stage:role", "try", "status", "took", "cost"), w)}
	for k := start; k < min(start+rows, n); k++ {
		j := jl[k]
		d, c := "-", usd(j.CostUSD)
		switch {
		case isRunning(j) && !j.Start.IsZero():
			d, c = dur(now.Sub(j.Start)), "—"
		case isRunning(j):
			c = "—"
		case j.Duration > 0:
			d = dur(j.Duration)
		}
		at := "-"
		if !j.Start.IsZero() {
			at = tz().Short(j.Start)
		}
		pre := "  "
		if k == sel {
			pre = mark + " "
		}
		out = append(out, Trunc(fmt.Sprintf("%s%-3d %-5s %-*s %-3d %-7s %-6s %s", pre, k+1, at, sw, Trunc(Clean(j.Stage+":"+j.Role), sw), j.Attempt, Trunc(Clean(j.Status), 7), d, c), w))
	}
	if n > rows {
		out = append(out, dimStyle.Render(fmt.Sprintf("%d jobs", n)))
	}
	return out
}

// detailJobMove moves the job selection by d, clamped to the issue's jobs.
func (m *Model) detailJobMove(d int) {
	n := len(detailJobList(*m))
	m.detailJob = min(max(m.jobSel()+d, 0), max(n-1, 0))
}

// detailScrollBy scrolls the description by d lines, clamped.
func (m *Model) detailScrollBy(d int) {
	n := len(m.descText(detailBody(m.snap, m.detailIssue), descWidth(m.width)))
	_, h := renderDetailW(*m, m.height-3)
	m.detailScroll = min(max(m.detailScroll+d, 0), max(n-h, 0))
}

// detailScrollTo scrolls the description to its top or bottom.
func (m *Model) detailScrollTo(top bool) {
	if top {
		m.detailScroll = 0
		return
	}
	m.detailScrollBy(1 << 30)
}

// descWin is how many description rows the page draws now.
func (m Model) descWin() int {
	_, h := renderDetailW(m, m.height-3)
	return h
}

// descAvailable reports whether the open page has a description to focus.
func (m Model) descAvailable() bool {
	n := m.detailIssue
	if oi := findOpen(m.snap, n); oi != nil {
		return strings.TrimSpace(oi.Body) != ""
	}
	for i := range m.snap.Queue {
		if m.snap.Queue[i].Issue == n {
			return false // queued but not open: no body is kept
		}
	}
	if c, ok := m.snap.ClosedIssue(n); ok {
		return strings.TrimSpace(c.Body) != ""
	}
	return false
}

// focusOrder is the focus stops that exist now, in screen order.
func (m Model) focusOrder() []int {
	out := []int{focusJobs}
	if m.related != nil || hasLinked(m.relatedRows()) {
		out = append(out, focusRelated)
	}
	if m.descAvailable() {
		out = append(out, focusDesc)
	}
	return out
}

// fixFocus moves the focus to Jobs when its panel is gone, and closes the
// full-page reader when there is nothing to read.
func (m *Model) fixFocus() {
	ok := false
	for _, f := range m.focusOrder() {
		ok = ok || f == m.detailFocus
	}
	if !ok {
		m.detailFocus = focusJobs
	}
	if m.descFull && m.detailFocus != focusDesc {
		m.descFull = false
	}
}

// focusStep moves the focus d stops through focusOrder, wrapping.
func (m *Model) focusStep(d int) {
	o := m.focusOrder()
	i := 0
	for k, f := range o {
		if f == m.detailFocus {
			i = k
		}
	}
	m.detailFocus = o[(i+d+len(o))%len(o)]
}

// panelRows is how many description or job rows the page shows for a body of
// bodyH rows.
func panelRows(bodyH int) int { return min(max(bodyH/3, 3), 12) }

// openText is the state of an open issue for the facts panel.
func openText(block *snapshot.BlockReason) string {
	switch {
	case block != nil && block.Code == snapshot.BlockWaiting:
		return "open · waiting"
	case block != nil:
		return "open · blocked (" + Clean(block.Code) + ")"
	}
	return "open · not blocked"
}

// closedText is the state of a closed issue: how it closed and when.
func closedText(cl snapshot.ClosedIssue, ok bool, fin *snapshot.FinishedView, now time.Time) string {
	txt := "closed"
	var at time.Time
	if ok {
		switch cl.StateReason {
		case "completed":
			txt = "closed as completed"
		case "not_planned":
			txt = "closed as not planned"
		}
		at = cl.ClosedAt
	}
	if at.IsZero() && fin != nil {
		at = fin.ClosedAt
	}
	if !at.IsZero() {
		txt += " · closed " + remaining(now.Sub(at)) + " ago"
	}
	return txt
}

// detailTotals is the time, cost and job count by stage of the issue. The
// finished-issue record wins when there is one; otherwise it is computed from
// the loaded jobs.
func detailTotals(jl []IssueJob, fin *snapshot.FinishedView, closed bool, cl snapshot.ClosedIssue, hasClosed bool, now time.Time) string {
	var parts []string
	if fin != nil {
		if !fin.FirstJobAt.IsZero() && !fin.ClosedAt.Before(fin.FirstJobAt) {
			parts = append(parts, "took "+remaining(fin.ClosedAt.Sub(fin.FirstJobAt)))
		}
		return strings.Join(append(parts, usd(fin.CostUSD), jobBreakdown(*fin)), " · ")
	}
	if len(jl) == 0 {
		return "no jobs"
	}
	var sum float64
	known := false
	stages := map[string]int{}
	var order []string
	var first time.Time
	for _, j := range jl {
		if j.CostUSD != nil {
			sum += *j.CostUSD
			known = true
		}
		if stages[j.Stage] == 0 {
			order = append(order, j.Stage)
		}
		stages[j.Stage]++
		if !j.Start.IsZero() && (first.IsZero() || j.Start.Before(first)) {
			first = j.Start
		}
	}
	if closed && hasClosed && !first.IsZero() && !cl.ClosedAt.Before(first) {
		parts = append(parts, "took "+remaining(cl.ClosedAt.Sub(first)))
	}
	if known {
		parts = append(parts, fmt.Sprintf("$%.2f", sum))
	} else {
		parts = append(parts, "-")
	}
	var bs []string
	for _, st := range order {
		bs = append(bs, fmt.Sprintf("%d %s", stages[st], Clean(st)))
	}
	parts = append(parts, fmt.Sprintf("%d jobs: %s", len(jl), strings.Join(bs, ", ")))
	return strings.Join(parts, " · ")
}

// descPanels is the description panel, left out beyond the cache window where
// no description is kept.
func descPanels(outside bool, ps ...panel) []panel {
	if outside {
		return ps[:len(ps)-1]
	}
	return ps
}

// detailJobList is the job rows of the open detail, oldest first: the loaded
// IssueJobs, else the snapshot's timeline (which is oldest first too).
func detailJobList(m Model) []IssueJob {
	if m.detailJobsFor == m.detailIssue && m.detailJobs != nil {
		return m.detailJobs
	}
	oi := findOpen(m.snap, m.detailIssue)
	if oi == nil {
		return nil
	}
	out := make([]IssueJob, 0, len(oi.Timeline))
	for _, t := range oi.Timeline { // already oldest first
		j := IssueJob{JobID: t.JobID, Stage: t.Stage, Role: t.Role, Status: t.Status, Attempt: t.Attempt,
			Start: t.StartedAt, Duration: t.Duration, CostUSD: t.CostUSD, PR: t.PR}
		if t.Duration > 0 {
			j.End = t.StartedAt.Add(t.Duration)
		}
		out = append(out, j)
	}
	return out
}

func isRunning(j IssueJob) bool { return j.Status == "running" && j.End.IsZero() }

// defaultJobSel is the row selected on open: the running job (the last, if
// several), else the newest.
func defaultJobSel(jobs []IssueJob) int {
	for i := len(jobs) - 1; i >= 0; i-- {
		if isRunning(jobs[i]) {
			return i
		}
	}
	return max(len(jobs)-1, 0)
}

// jobSel is the selected job row. -1 means no key moved it yet, so the default
// applies; it follows the list as it loads.
func (m Model) jobSel() int {
	jobs := detailJobList(m)
	if m.detailJob < 0 {
		return defaultJobSel(jobs)
	}
	return min(m.detailJob, max(len(jobs)-1, 0))
}

// detailBody is the description of issue n from the open set or closed cache.
func detailBody(s snapshot.Snapshot, n int) string {
	if oi := findOpen(s, n); oi != nil {
		return oi.Body
	}
	if c, ok := s.ClosedIssue(n); ok {
		return c.Body
	}
	return ""
}

// detailPR is the pull request number of issue n: the open issue's PR, the
// closed cache's, the newest job's, then the merged PR of the finish record.
func (m Model) detailPR(n int) int {
	if oi := findOpen(m.snap, n); oi != nil && oi.PR > 0 {
		return oi.PR
	}
	cl, hasClosed := m.snap.ClosedIssue(n)
	if hasClosed && cl.PR > 0 {
		return cl.PR
	}
	pr := 0
	for _, j := range detailJobList(m) {
		if j.PR > 0 {
			pr = j.PR
		}
	}
	if pr == 0 {
		for i := range m.snap.Finished {
			if m.snap.Finished[i].Issue == n {
				pr = m.snap.Finished[i].MergedPR
			}
		}
	}
	return pr
}

// withRelated appends the Related panel, when it has lines, and the rest.
func withRelated(ps []panel, rel panel, rest ...panel) []panel {
	if len(rel.lines) > 0 {
		ps = append(ps, rel)
	}
	return append(ps, rest...)
}

// hasLinked reports whether rows holds anything but the PR, which the Facts
// panel already shows.
func hasLinked(rows []RelatedRow) bool {
	for _, r := range rows {
		if !r.PR {
			return true
		}
	}
	return false
}

// queueText is the merge queue position of the issue's PR, from fixed
// strings and a number only; empty when the PR is not queued.
func queueText(oi *snapshot.OpenIssue) string {
	switch {
	case oi == nil || oi.QueuePos < 1:
		return ""
	case oi.QueuePos == 1:
		return " · merge queue #1 (head)"
	}
	return fmt.Sprintf(" · merge queue #%d", oi.QueuePos)
}
