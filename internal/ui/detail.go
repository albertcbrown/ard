package ui

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/keymap"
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
	m.back.view, m.back.selected = m.view, m.selected
	m.detail, m.detailIssue = true, n
	m.detailScroll, m.detailJob = 0, 0
}

// closeDetail leaves the detail and restores the view and the selection.
func (m *Model) closeDetail() {
	m.detail = false
	m.detailJobs, m.detailJobsFor, m.detailJobsErr = nil, 0, ""
	m.view, m.selected = m.back.view, m.back.selected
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
			m.detailScroll, m.detailJob = 0, 0
			return
		}
	}
	if d > 0 {
		m.detailIssue = ns[0]
	} else {
		m.detailIssue = ns[len(ns)-1]
	}
	m.detailScroll, m.detailJob = 0, 0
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
	hint := m.expandRow(keymap.ScreenIssueDetail, "esc back  ↑/↓ job  {page_up}/dn text  {next_blocked}/{prev_blocked} next blocked") + pos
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
	head := []string{l1, withMeters(m, status, w)}

	if oi == nil && queued == nil {
		for _, x := range s.Finished {
			if x.Issue != n {
				continue
			}
			body := []string{"", "  Finished: closed as completed", ""}
			for _, f := range finishedFacts(x, s.TakenAt) {
				body = append(body, "  "+Clean(f))
			}
			body = append(body, "", "  Press esc to go back.")
			return append(head, padTo(body, bodyH)...)
		}
		body := []string{"", "  #" + fmt.Sprint(n) + " is no longer open. Press esc to go back."}
		return append(head, padTo(body, bodyH)...)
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

	// Labels.
	var labs []string
	if oi != nil {
		var cl []string
		for _, l := range sortLabels(oi.Labels) {
			cl = append(cl, Clean(l))
		}
		labs = wrapText(strings.Join(cl, "  "), descWidth(w), "")
	}
	if len(labs) == 0 {
		labs = []string{dimStyle.Render("no labels known")}
	}

	// Description and jobs.
	descH := panelRows(bodyH)
	desc := descLines(oi, descWidth(w), m.detailScroll, descH)
	var jobs []string
	if oi != nil && len(oi.Timeline) > 0 {
		jobs = jobRows(oi.Timeline, m.detailJob, descWidth(w), descH, g.ptr)
	} else {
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
	jobs = append(jobs, fmt.Sprintf("lifetime %s · this session (all issues) %s", life, session))

	// Links.
	var links []string
	if queued != nil && queued.PlanURL != "" {
		links = append(links, Trunc("plan  "+queued.PlanURL, inner(cw)))
	}
	links = append(links, Trunc("issue "+IssueURL(m.Repo, n)+"   (o opens it)", inner(cw)))

	said := ardSaid(oi, inner(cw))
	if len(said) == 0 {
		said = []string{dimStyle.Render("no close-out recorded")}
	}

	pWhy := panel{"Why ard stopped", "", g.heavy, why}
	pSaid := panel{"What ard said", "", g.light, said}
	pDo := panel{"What you should do", "", g.double, steps}
	pLab := panel{"Labels", "", g.light, labs}
	pDesc := panel{"Description", "", g.light, desc}
	pJobs := panel{"Jobs & cost", right, g.light, jobs}
	pLinks := panel{"Links", "", g.light, links}

	var body []string
	if wide {
		left := pack([]panel{pWhy, pSaid, pDo, pLinks}, cw, bodyH)
		rgt := pack([]panel{pLab, pDesc, pJobs}, rw, bodyH)
		body = joinCols(left, rgt)
	} else {
		body = pack([]panel{pWhy, pDo, pLinks, pLab, pJobs, pDesc, pSaid}, w, bodyH)
	}
	return append(head, body...)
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

// descAll is the cleaned, wrapped description of oi.
func descAll(oi *snapshot.OpenIssue, w int) []string {
	if oi == nil {
		return nil
	}
	return wrapText(oi.Body, w, "")
}

// descLines is a window of h lines of the description from scroll, with
// markers for the lines above and below.
func descLines(oi *snapshot.OpenIssue, w, scroll, h int) []string {
	all := descAll(oi, w)
	if len(all) == 0 {
		return []string{dimStyle.Render("no description")}
	}
	scroll = min(max(scroll, 0), max(len(all)-h, 0))
	end := min(scroll+h, len(all))
	out := append([]string{}, all[scroll:end]...)
	if scroll > 0 || end < len(all) {
		out = append(out, dimStyle.Render(fmt.Sprintf("↑ %d more / ↓ %d more", scroll, len(all)-end)))
	}
	return out
}

// jobRows is the job table, newest first, with the selected row marked and at
// most rows rows of jobs shown around it.
func jobRows(tl []snapshot.TimelineEntry, sel, w, rows int, mark string) []string {
	n := len(tl)
	sel = min(max(sel, 0), n-1)
	start := min(max(sel-rows+1, 0), max(n-rows, 0))
	out := []string{fmt.Sprintf("  %-15s %-7s %-5s %-6s %s", "stage:role", "status", "start", "took", "cost")}
	for k := start; k < min(start+rows, n); k++ {
		t := tl[n-1-k] // newest first
		d := "-"
		if t.Duration > 0 {
			d = dur(t.Duration)
		}
		at := "-"
		if !t.StartedAt.IsZero() {
			at = tz().Short(t.StartedAt)
		}
		pre := "  "
		if k == sel {
			pre = mark + " "
		}
		out = append(out, Trunc(fmt.Sprintf("%s%-15s %-7s %-5s %-6s %s", pre, Trunc(Clean(jobName(t)), 15), Trunc(Clean(t.Status), 7), at, d, usd(t.CostUSD)), w))
	}
	if n > rows {
		out = append(out, dimStyle.Render(fmt.Sprintf("%d jobs", n)))
	}
	return out
}

// detailJobMove moves the job selection by d, clamped to the issue's jobs.
func (m *Model) detailJobMove(d int) {
	n := 0
	if oi := findOpen(m.snap, m.detailIssue); oi != nil {
		n = len(oi.Timeline)
	}
	m.detailJob = min(max(m.detailJob+d, 0), max(n-1, 0))
}

// detailScrollBy scrolls the description by d lines, clamped.
func (m *Model) detailScrollBy(d int) {
	n := len(descAll(findOpen(m.snap, m.detailIssue), descWidth(m.width)))
	h := panelRows(m.height - 3)
	m.detailScroll = min(max(m.detailScroll+d, 0), max(n-h, 0))
}

// panelRows is how many description or job rows the page shows for a body of
// bodyH rows.
func panelRows(bodyH int) int { return min(max(bodyH/3, 3), 12) }
