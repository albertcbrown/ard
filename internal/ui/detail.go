package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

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
}

// closeDetail leaves the detail and restores the view and the selection.
func (m *Model) closeDetail() {
	m.detail = false
	m.view, m.selected = m.back.view, m.back.selected
	if m.view == 1 {
		m.popDash()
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
			return
		}
	}
	if d > 0 {
		m.detailIssue = ns[0]
	} else {
		m.detailIssue = ns[len(ns)-1]
	}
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
func thenLine(s snapshot.Snapshot) string {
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
			eta = "~" + q.ETA.At.UTC().Format("15:04Z")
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

	blocked := blockedIssues(s)
	pos := ""
	for i, b := range blocked {
		if b == n {
			pos = fmt.Sprintf("  (%d of %d)", i+1, len(blocked))
		}
	}
	l1 := joinEnds(titleStyle.Render(Trunc(fmt.Sprintf("ard › %s › #%d  %s", m.Repo, n, title), w-4)),
		dimStyle.Render("esc back  j/k next/prev blocked issue"+pos), w)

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
	case block != nil:
		status = warnStyle.Render("! BLOCKED") + "  " + Clean(block.Code) + " · " + s.TakenAt.UTC().Format("15:04:05Z")
	case oi != nil:
		status = "open · not blocked · " + s.TakenAt.UTC().Format("15:04:05Z")
	}
	head := []string{l1, status}

	if oi == nil && queued == nil {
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
		steps = append(steps, "", Trunc(thenLine(s), inner(cw)))
	} else {
		steps = []string{"Nothing for you to do here."}
	}

	// Labels.
	var labs []string
	if oi != nil {
		for _, l := range oi.Labels {
			labs = append(labs, Trunc(l, inner(rw)))
		}
	}
	if len(labs) == 0 {
		labs = []string{dimStyle.Render("no labels known")}
	}

	// Timeline and jobs.
	var tl, jobs []string
	if oi != nil {
		for _, t := range oi.Timeline {
			l := fmt.Sprintf("%s attempt %d %s", jobName(t), t.Attempt, t.Status)
			if t.Cause != "" {
				l += ": " + t.Cause
			}
			if t.RetryOf != "" {
				l += " (retry)"
			}
			if t.CostUSD != nil {
				l += "  " + usd(t.CostUSD)
			}
			tl = append(tl, wrapText(l, inner(rw), "")...)
		}
		if len(oi.Timeline) > 0 {
			jobs = append(jobs, fmt.Sprintf("%-22s %-8s %s", "job", "result", "cost"))
		}
		for _, t := range oi.Timeline {
			jobs = append(jobs, fmt.Sprintf("%-22s %-8s %s", Trunc(fmt.Sprintf("%s #%d", jobName(t), t.Attempt), 22), Trunc(t.Status, 8), usd(t.CostUSD)))
		}
	}
	if len(tl) == 0 {
		tl = []string{dimStyle.Render("no jobs recorded")}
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
	pTl := panel{"Timeline", "", g.light, tl}
	pJobs := panel{"Jobs & cost", right, g.light, jobs}
	pLinks := panel{"Links", "", g.light, links}

	var body []string
	if wide {
		left := pack([]panel{pWhy, pSaid, pDo, pLinks}, cw, bodyH)
		rgt := pack([]panel{pLab, pTl, pJobs}, rw, bodyH)
		body = joinCols(left, rgt)
	} else {
		body = pack([]panel{pWhy, pDo, pSaid, pLab, pTl, pJobs, pLinks}, w, bodyH)
	}
	return append(head, body...)
}
