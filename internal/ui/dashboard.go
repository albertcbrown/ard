package ui

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/keymap"
	"slices"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// Widths at which the dashboard changes layout.
const (
	dashWideWidth  = 140
	dashStackWidth = 100
)

// dashGlyphs is the drawing set of the dashboard.
type dashGlyphs struct {
	run, free, cur, bfill, bempty string
	tl, tr, bl, br, h, v          string // light box
	htl, htr, hbl, hbr, hh, hv    string // heavy box
}

func glyphSet(ascii bool) dashGlyphs {
	if ascii {
		return dashGlyphs{"*", "o", ">", "=", "-", "+", "+", "+", "+", "-", "|", "+", "+", "+", "+", "=", "|"}
	}
	return dashGlyphs{"●", "○", "▸", "█", "░", "┌", "┐", "└", "┘", "─", "│", "┏", "┓", "┗", "┛", "━", "┃"}
}

type markKind int

const (
	kRunning markKind = iota
	kBlocked
	kNeeds
	kWait
	kDone
	kIdle
)

// dashRow is one row of the Issues panel.
type dashRow struct {
	Issue  int
	Kind   markKind
	Reason string
	Title  string
	Block  *snapshot.BlockReason
	Open   snapshot.OpenIssue
}

// markFor is the glyph and style of a kind. The glyph differs per kind, so
// colour is never the only signal.
func markFor(k markKind, g dashGlyphs) (string, lipgloss.Style) {
	switch k {
	case kRunning:
		return g.run, greenStyle
	case kBlocked:
		return "!", redStyle
	case kNeeds:
		return "?", yellowStyle
	case kWait:
		return "~", blueStyle
	}
	if k == kIdle {
		return "-", dimStyle
	}
	return "+", dimStyle
}

// idleReason is the furthest-along stage label of an idle issue, without its
// prefix, and whether that label's state is done. "idle" when there is none.
func idleReason(o snapshot.OpenIssue) (string, bool) {
	rank := func(p labels.Parsed) int {
		st := 0
		switch p.State {
		case labels.StateRunning, labels.StateChanges:
			st = 1
		case labels.StateDone:
			st = 2
		}
		sg := 0
		switch p.Stage {
		case labels.StageWorker:
			sg = 1
		case labels.StageReview:
			sg = 2
		}
		r := (sg*3 + st) * 2
		// Between worker stages the issue has one role's :done and a request
		// for the next role. A request with no :done or :running of its own
		// outranks another worker's :done, so the row shows the waiting worker.
		if p.Stage == labels.StageWorker && p.State == labels.StateRequest &&
			!slices.Contains(o.Labels, labels.Done(labels.StageWorker, p.Role)) &&
			!slices.Contains(o.Labels, labels.Running(labels.StageWorker, p.Role)) {
			r = (sg*3+2)*2 + 1
		}
		return r
	}
	best, bestRank, found := labels.Parsed{}, -1, false
	for _, l := range o.Labels {
		p, ok := labels.Parse(l)
		if !ok || p.Kind != labels.KindRole {
			continue
		}
		if r := rank(p); r > bestRank {
			best, bestRank, found = p, r, true
		}
	}
	if !found {
		return "idle", false
	}
	return strings.TrimPrefix(best.Name, labels.Prefix), best.State == labels.StateDone
}

func kindOf(o snapshot.OpenIssue, running map[int]bool) markKind {
	switch {
	case running[o.Number]:
		return kRunning
	case o.Block == nil:
		if _, done := idleReason(o); done {
			return kDone
		}
		return kIdle
	}
	switch o.Block.Code {
	case snapshot.BlockNotApproved, snapshot.BlockAwaiting, snapshot.BlockNeedsApproval:
		return kNeeds
	case snapshot.BlockWaiting, snapshot.BlockChecksPending, snapshot.BlockReviewsStale, snapshot.BlockReviewsPending:
		return kWait
	}
	return kBlocked
}

// dashRows are the issues the dashboard shows: running first, then blocked,
// needs approval, waiting and done; stable by issue number inside a group.
func dashRows(s snapshot.Snapshot) []dashRow {
	running := map[int]bool{}
	for _, r := range s.Running {
		if r.Issue > 0 {
			running[r.Issue] = true
		}
	}
	rows := make([]dashRow, 0, len(s.Open))
	for _, o := range s.Open {
		if !labels.HasArd(o.Labels) { // the Issues box shows only ard issues
			continue
		}
		r := dashRow{Issue: o.Number, Kind: kindOf(o, running), Title: o.Title, Block: o.Block, Open: o}
		switch {
		case r.Kind == kRunning:
			r.Reason = "running"
		case o.Block != nil:
			r.Reason = o.Block.Code
			if o.Block.Code == snapshot.BlockWaiting {
				r.Reason = o.Block.Text // "waiting #741,#745"
			}
		default:
			r.Reason, _ = idleReason(o)
		}
		rows = append(rows, r)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Kind < rows[j].Kind })
	return rows
}

// issueNumbers are the issue numbers the selection indexes: the dashboard
// rows on view 1, the snapshot's issues of today elsewhere.
func (m Model) issueNumbers() []int {
	var out []int
	if m.view == 1 {
		for _, r := range dashRows(m.snap) {
			out = append(out, r.Issue)
		}
		return out
	}
	for _, x := range m.snap.Issues {
		out = append(out, x.Issue)
	}
	return out
}

// box draws a bordered panel of exactly w x h cells.
func dashBox(g dashGlyphs, title, right string, rows []string, w, h int, heavy bool) []string {
	out := make([]string, h)
	if w < 4 || h < 2 {
		for i := range out {
			out[i] = strings.Repeat(" ", max(w, 0))
		}
		return out
	}
	tl, tr, bl, br, hz, vt := g.tl, g.tr, g.bl, g.br, g.h, g.v
	if heavy {
		tl, tr, bl, br, hz, vt = g.htl, g.htr, g.hbl, g.hbr, g.hh, g.hv
	}
	head := hz + " " + Clean(title) + " "
	tail := ""
	if right != "" {
		tail = " " + Clean(right) + " " + hz
	}
	inner := w - 2
	if ansi.StringWidth(head)+ansi.StringWidth(tail) > inner {
		tail = ""
	}
	fill := inner - ansi.StringWidth(head) - ansi.StringWidth(tail)
	top := tl + ansi.Truncate(head+strings.Repeat(hz, max(fill, 0))+tail, inner, "…") + tr
	out[0] = fit(top, w)
	for i := 1; i < h-1; i++ {
		line := ""
		if i-1 < len(rows) {
			line = rows[i-1]
		}
		out[i] = vt + fit(line, w-2) + vt
	}
	out[h-1] = fit(bl+strings.Repeat(hz, inner)+br, w)
	return out
}

// hjoin joins equal-height columns side by side.
func hjoin(cols ...[]string) []string {
	if len(cols) == 0 {
		return nil
	}
	out := make([]string, len(cols[0]))
	for _, c := range cols {
		for i := range out {
			if i < len(c) {
				out[i] += c[i]
			}
		}
	}
	return out
}

// splitHeights gives h rows to the panels by weight; a panel below 3 rows
// gets 0 and is dropped. The last panel takes what is left.
func splitHeights(h int, weights []int) []int {
	total := 0
	for _, w := range weights {
		total += w
	}
	out := make([]int, len(weights))
	left := h
	for i := range weights {
		n := left
		if i < len(weights)-1 {
			n = h * weights[i] / total
		}
		n = min(n, left)
		if n < 3 {
			continue
		}
		out[i] = n
		left -= n
	}
	return out
}

// vsplit gives h rows to the panels by weight; a panel below 3 rows is dropped.
func vsplit(w, h int, weights []int, draw []func(h int) []string) []string {
	var out []string
	for i, n := range splitHeights(h, weights) {
		if n > 0 {
			out = append(out, draw[i](n)...)
		}
	}
	for len(out) < h {
		out = append(out, strings.Repeat(" ", w))
	}
	return out
}

func dashBar(frac float64, w int, full, empty string) string {
	if w <= 0 {
		return ""
	}
	frac = max(0, min(1, frac))
	n := int(frac*float64(w) + 0.5)
	return strings.Repeat(full, n) + strings.Repeat(empty, w-n)
}

func tickText(t snapshot.TickView, paused bool, now time.Time) string {
	switch {
	case t.Active && t.Overrun > 0:
		return yellowStyle.Render("overrun")
	case t.Active:
		return "running"
	case paused:
		return "paused"
	case t.NextAt.IsZero():
		return "now"
	case !t.NextAt.After(now):
		return yellowStyle.Render("due")
	}
	return remaining(t.NextAt.Sub(now))
}

// everyShort is a loop's tick interval as a short duration: 5m, 24h.
func everyShort(t snapshot.TickView) string {
	if t.End.IsZero() || t.NextAt.IsZero() || !t.NextAt.After(t.End) {
		return ""
	}
	d := t.NextAt.Sub(t.End)
	if d < time.Minute {
		return "<1m"
	}
	return durText(d)
}

func costOf(s snapshot.Snapshot, n int) string {
	for _, x := range s.Issues {
		if x.Issue == n {
			return usd(x.CostUSD)
		}
	}
	return "-"
}

func (m Model) clampSel(n int) int {
	if n <= 0 {
		return 0
	}
	return max(0, min(m.selected, n-1))
}

func issuesRows(m Model, g dashGlyphs, rows []dashRow, w, h int) []string {
	var out []string
	sel := m.clampSel(len(rows))
	if len(rows) == 0 {
		if !m.snap.IssuesLoaded {
			return []string{loadingRow(m)}
		}
		return []string{dimStyle.Render("no open issues")}
	}
	start := 0
	if sel >= h {
		start = sel - h + 1
	}
	for i := start; i < len(rows) && len(out) < h; i++ {
		r := rows[i]
		glyph, st := markFor(r.Kind, g)
		cur := " "
		if i == sel {
			cur = g.cur
		}
		ref := fmt.Sprintf("#%d", r.Issue)
		line := fmt.Sprintf("%s %s %-5s %-14s %s", cur, st.Render(glyph), ref, Trunc(r.Reason, 14), Trunc(r.Title, 400))
		if w >= 50 {
			line = joinEnds(ansi.Truncate(line, w-8, "…"), costOf(m.snap, r.Issue), w)
		}
		if i == sel {
			line = selStyle.Render(ansi.Strip(line))
		}
		out = append(out, line)
	}
	return out
}

// detailRows are the why / you do / cost block of the selected issue.
func detailRows(m Model, rows []dashRow, full bool) []string {
	if len(rows) == 0 {
		return []string{dimStyle.Render("nothing selected")}
	}
	r := rows[m.clampSel(len(rows))]
	out := []string{"state    " + Trunc(r.Reason, 60)}
	if r.Block != nil && r.Kind != kRunning {
		out = append(out, "why      "+Trunc(r.Block.Text, 400), "you do   "+Trunc(r.Block.Clear, 400))
	} else if r.Kind == kRunning {
		out = append(out, "why      a job is running on it")
	} else {
		out = append(out, "why      nothing blocks it")
	}
	out = append(out, "cost     "+costOf(m.snap, r.Issue)+" lifetime")
	if full {
		for _, e := range r.Open.Timeline {
			out = append(out, fmt.Sprintf("job      %s:%s %s %s", Trunc(e.Stage, 12), Trunc(e.Role, 20), Trunc(e.Status, 12), usd(e.CostUSD)))
		}
		if r.Open.Closeout.Phase != "" {
			out = append(out, "closeout "+Trunc(r.Open.Closeout.Phase+" "+r.Open.Closeout.Status+" "+r.Open.Closeout.Reason, 80))
		}
	}
	return out
}

// jobLine is one running job. The focused box marks its selected job.
func jobLine(m Model, g dashGlyphs, box dashBoxID, i int, r snapshot.RunningJob) string {
	ref := "scan"
	if r.Issue > 0 {
		ref = fmt.Sprintf("#%d", r.Issue)
	}
	line := fmt.Sprintf("%s %s:%s %s %s", ref, Trunc(r.Stage, 12), Trunc(r.Role, 20), dur(r.Elapsed), usd(r.LiveCostUSD))
	if h := m.snap.Host; h.Present && !h.Hidden {
		// Last column, so a narrow box cuts it before anything else.
		if r.CPUKnown {
			line += fmt.Sprintf(" %.0f%%", r.CPU)
		} else {
			line += " -"
		}
	}
	if m.focus == box && i == m.boxSelClamped(box) {
		return selStyle.Render(ansi.Strip(g.cur + " " + line))
	}
	return line
}

func runningRows(m Model, g dashGlyphs, now time.Time) []string {
	s := m.snap
	var slots []string
	for i := 0; i < s.Pool.Max; i++ {
		if i < s.Pool.Used {
			slots = append(slots, greenStyle.Render(g.run))
		} else {
			slots = append(slots, g.free)
		}
	}
	free := max(s.Pool.Max-s.Pool.Used, 0)
	out := []string{fmt.Sprintf("%s  %d slots free", strings.Join(slots, " "), free)}
	for i, r := range s.Running {
		out = append(out, jobLine(m, g, boxRunning, i, r))
	}
	if len(s.Running) == 0 && s.Idle.Text != "" {
		out = append(out, dimStyle.Render("nothing running: "+Trunc(s.Idle.Text, 80)))
	}
	if len(s.Queued) == 0 {
		out = append(out, "queued  none")
	}
	var eta, overdue time.Time
	unknown := false
	for _, q := range s.Queued {
		out = append(out, fmt.Sprintf("queued  %s:%s x%d", Trunc(q.Class, 12), Trunc(q.Role, 20), q.Count))
		if q.ETA.Known && q.ETA.At.After(eta) {
			eta = q.ETA.At
		} else if !q.ETA.Known {
			unknown = true
		}
	}
	for _, r := range s.Running {
		if r.ETA.Known && r.ETA.At.After(eta) {
			eta = r.ETA.At
		} else if !r.ETA.Known {
			unknown = true
		}
	}
	for _, r := range s.Running {
		// The latest ETA is an overdue job's: show how long it is overdue.
		if p := r.ETA.PastMedianAt; !p.IsZero() && r.ETA.At.Equal(eta) && (overdue.IsZero() || p.Before(overdue)) {
			overdue = p
		}
	}
	switch {
	case len(s.Running) == 0 && len(s.Queued) == 0:
		out = append(out, "ETA all clear  n/a")
	case unknown || eta.IsZero():
		out = append(out, "ETA all clear  ~?")
	default:
		out = append(out, "ETA all clear  "+etaRemaining(snapshot.ETA{At: eta, PastMedianAt: overdue}, now))
	}
	return out
}

func tickRows(m Model, g dashGlyphs, w, h int) []string {
	s := m.snap
	paused := map[string]bool{}
	for _, p := range s.Pause {
		paused[p.Loop] = true
	}
	now := m.clock()
	sel := -1
	if m.focus == boxTick {
		sel = m.boxSelClamped(boxTick)
	}
	var out []string
	// One warning for the first scanner that has failed repeatedly; it goes
	// when the scanner next succeeds.
	for _, sc := range s.Scanners {
		if sc.Failing >= snapshot.FailingThreshold {
			out = append(out, warnStyle.Render(Trunc(fmt.Sprintf("! scanner %s failing (%d runs)", Clean(sc.Name), sc.Failing), w)))
			break
		}
	}
	// selFirst and selLast are the lines of the selected item.
	selFirst, selLast := 0, 0
	items := tickItems(s)
	var names []string
	for _, it := range items {
		if !it.Scanner {
			names = append(names, it.Loop.Loop)
		}
	}
	sl := newScannerLayout(s.Scanners, w, names...)
	if len(names) > 0 {
		out = append(out, dimStyle.Render(sl.loopCols("loop", "next", "every")))
	}
	for i, it := range items {
		var lines []string
		if it.Scanner {
			if i == 0 || !items[i-1].Scanner {
				out = append(out, dimStyle.Render(sl.cols("", "open", "last", "next", "every")))
			}
			lines = []string{scannerRow(it.Sc, now, sl)}
			if i == len(items)-1 || !items[i+1].Scanner {
				lines = append(lines, "")
			}
		} else {
			t := it.Loop
			lines = []string{sl.loopCols(t.Loop, tickText(t, paused[t.Loop], now), everyShort(t))}
		}
		if i == sel {
			selFirst, selLast = len(out), len(out)+len(lines)-1
			first := ansi.Strip(lines[0])
			// Rows keep their columns: the marker takes the gutter.
			first = strings.TrimPrefix(first, "  ")
			lines[0] = selStyle.Render("> " + first)
		}
		out = append(out, lines...)
	}
	if sel >= 0 && h > 0 && selLast >= h {
		// Scroll so the selected item stays visible.
		start := min(selLast-h+1, selFirst)
		out = out[start:]
	}
	if len(out) == 0 {
		out = append(out, dimStyle.Render("no loop has ticked yet"))
	}
	return out
}

func eventRows(m Model, n, w int) []string {
	ev := m.snap.Events
	out := make([]string, 0, min(len(ev), max(n, 0)))
	sel := -1
	if m.focus == boxEvents {
		sel = m.boxSelClamped(boxEvents)
	}
	start := 0
	if sel >= n {
		start = sel - n + 1
	}
	for i := start; i < len(ev) && len(out) < n; i++ {
		e := ev[len(ev)-1-i]
		line := fmt.Sprintf("%s  %s %s", tz().ShortSec(e.Time), Trunc(e.Msg, 120), Trunc(e.Attrs, 200))
		if i == sel {
			line = selStyle.Render(ansi.Strip("> " + line))
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		out = append(out, dimStyle.Render("no events yet"))
	}
	return out
}

// renderDashboard is view 1. It returns exactly bodyH rows.
func renderDashboard(m Model, bodyH int) []string {
	w := m.width
	g := glyphSet(m.ascii)
	s := m.snap
	rows := dashRows(s)

	issuesTitle := fmt.Sprintf("Issues · %d open", len(rows))
	runTitle := runningHeading(s.Pool)
	panels := struct{ issues, detail, run, jobs, limits, tick func(w, h int) []string }{}
	panels.issues = func(pw, ph int) []string {
		return dashBox(g, issuesTitle, m.expandRow(keymap.ScreenDashboard, "{move_down}/{move_up}  {open}"), issuesRows(m, g, rows, pw-2, ph-2), pw, ph, m.focus == boxIssues)
	}
	panels.detail = func(pw, ph int) []string {
		title := "Selected"
		if len(rows) > 0 {
			title = fmt.Sprintf("#%d %s", rows[m.clampSel(len(rows))].Issue, Trunc(rows[m.clampSel(len(rows))].Title, 40))
		}
		return dashBox(g, title, m.expandRow(keymap.ScreenDashboard, "{open}: open"), detailRows(m, rows, false), pw, ph, m.focus == boxSelected)
	}
	panels.run = func(pw, ph int) []string {
		return dashBox(g, runTitle, "pool  + / -", runningRows(m, g, m.clock()), pw, ph, m.focus == boxRunning)
	}
	panels.jobs = func(pw, ph int) []string {
		return dashBox(g, "Jobs · this session", fmt.Sprintf("%d jobs", jobsTitleCount(s)), jobsRows(m, pw-2, ph-2), pw, ph, m.focus == boxJobs)
	}
	panels.limits = func(pw, ph int) []string {
		rows, paused := limitRows(m, g, pw-2, ph-2)
		right := ""
		if paused > 0 {
			right = fmt.Sprintf("%d paused", paused)
		}
		return dashBox(g, "Budget & limits", right, rows, pw, ph, m.focus == boxLimits)
	}
	panels.tick = func(pw, ph int) []string {
		return dashBox(g, "Next tick", "", tickRows(m, g, pw-2, ph-2), pw, ph, m.focus == boxTick)
	}

	var out []string
	switch {
	case w < dashStackWidth:
		evH := 2
		if bodyH < 16 {
			evH = 1
		}
		mainH := bodyH - evH
		topH := mainH * 11 / 18
		botH := mainH - topH
		lw := w * 52 / 80
		out = append(out, hjoin(panels.issues(lw, topH), panels.tick(w-lw, topH))...)
		out = append(out, hjoin(panels.run(lw, botH), panels.limits(w-lw, botH))...)
		out = append(out, eventRows(m, evH, w)...)
	case w < dashWideWidth:
		evH := min(max(len(s.Events), 1), 6) + 2
		evH = min(evH, bodyH/3)
		mainH := bodyH - evH
		lw := w * 55 / 100
		rw := w - lw
		dh := mainH * 3 / 10
		left := append(panels.issues(lw, mainH-dh), panels.detail(lw, dh)...)
		right := vsplit(rw, mainH, []int{3, 2, 2, 3}, []func(h int) []string{
			func(h int) []string { return panels.tick(rw, h) },
			func(h int) []string { return panels.run(rw, h) },
			func(h int) []string { return panels.jobs(rw, h) },
			func(h int) []string { return panels.limits(rw, h) },
		})
		out = append(out, hjoin(left, right)...)
		out = append(out, dashBox(g, "Recent events", m.eventsRight(false), eventRows(m, evH-2, w-2), w, evH, m.focus == boxEvents)...)
	default:
		evH := min(max(len(s.Events), 1), 7) + 2
		evH = min(evH, bodyH/3)
		mainH := bodyH - evH
		lw := w * 42 / 100
		mw := w * 27 / 100
		rw := w - lw - mw
		dh := mainH * 28 / 100
		left := append(panels.issues(lw, mainH-dh), panels.detail(lw, dh)...)
		mid := vsplit(mw, mainH, []int{2, 3, 4}, []func(h int) []string{
			func(h int) []string { return panels.run(mw, h) },
			func(h int) []string { return panels.jobs(mw, h) },
			func(h int) []string { return panels.limits(mw, h) },
		})
		out = append(out, hjoin(left, mid, panels.tick(rw, mainH))...)
		out = append(out, dashBox(g, "Recent events", m.eventsRight(true), eventRows(m, evH-2, w-2), w, evH, m.focus == boxEvents)...)
	}
	for len(out) < bodyH {
		out = append(out, "")
	}
	return out[:bodyH]
}

// scannerNameMax caps the scanner name column; longer names are cut.
const scannerNameMax = 16

// The Next tick table's column widths, shared by loop and scanner rows.
const (
	tickGutter = 2 // left gutter; the selection marker "> " goes here
	tickGap    = 2 // spaces before each value column
	tickValW   = 5 // width of a right-aligned value column (last, next, every)
	tickCol    = tickGap + tickValW
)

// scannerLayout is the Next tick table's column plan for one box width.
type scannerLayout struct {
	nameW int  // width of the name column
	open  bool // whether the open column fits
	every bool // whether the every column fits
	w     int  // box width
}

// newScannerLayout fits the columns to w: the longest loop or scanner name
// (capped), then last and next, then open and every when there is room. A
// narrow box drops every first, then open, then shortens the name column.
func newScannerLayout(scs []snapshot.ScannerView, w int, loops ...string) scannerLayout {
	n := 4
	for _, name := range loops {
		n = max(n, len([]rune(Clean(name))))
	}
	for _, sc := range scs {
		n = max(n, len([]rune(scannerLabel(sc))))
	}
	n = min(n, scannerNameMax)
	l := scannerLayout{nameW: n, open: len(scs) > 0, every: true, w: w}
	if tickGutter+n+4*tickCol > w || len(scs) == 0 && tickGutter+n+3*tickCol > w {
		l.every = false
	}
	if tickGutter+n+3*tickCol > w {
		l.open = false
		l.nameW = max(min(n, w-tickGutter-2*tickCol), 4)
	}
	return l
}

// name is the gutter and the name column, padded to the column width.
func (l scannerLayout) name(name string) string {
	nm := Trunc(Clean(name), l.nameW)
	return strings.Repeat(" ", tickGutter) + nm + strings.Repeat(" ", max(l.nameW-ansi.StringWidth(nm), 0))
}

// rightAlign pads v on the left to width n; v may carry ANSI styling.
func rightAlign(v string, n int) string {
	return strings.Repeat(" ", max(n-ansi.StringWidth(v), 0)) + v
}

// withEvery adds the every column when it fits, then cuts the line to the box.
func (l scannerLayout) withEvery(line, every string) string {
	if l.every {
		line += rightAlign(every, tickCol)
	}
	return Trunc(line, l.w)
}

// cols lays out one scanner line: the gutter, the name, then right-aligned
// last, next and every.
func (l scannerLayout) cols(name, open, last, next, every string) string {
	line := l.name(name)
	if l.open {
		line += rightAlign(open, tickCol)
	}
	return l.withEvery(line+rightAlign(last, tickCol)+rightAlign(next, tickCol), every)
}

// loopCols lays out one loop line in the same columns. A loop has no last
// value, so next is right-aligned across the last and next columns: it ends
// where the scanner next column ends and may be wider than one column
// ("59m 59s", "running").
func (l scannerLayout) loopCols(name, next, every string) string {
	line := l.name(name)
	if l.open {
		line += strings.Repeat(" ", tickCol) // loops have no open count
	}
	return l.withEvery(line+rightAlign(next, 2*tickCol), every)
}

// scannerLabel is a scanner's name with its failing marker.
func scannerLabel(sc snapshot.ScannerView) string {
	name := Clean(sc.Name)
	if sc.Failing > 0 {
		name += fmt.Sprintf(" fail×%d", sc.Failing)
	}
	return name
}

// scannerRow is one scanner under the scanners loop: name, open count, last
// run (full or cap while held), next due and its every, in the columns l lays out.
func scannerRow(sc snapshot.ScannerView, now time.Time, l scannerLayout) string {
	last, next := "never", "now"
	if !sc.LastRun.IsZero() {
		last = durText(now.Sub(sc.LastRun))
		if d := sc.NextDue.Sub(now); d > 0 {
			next = durText(d)
		}
	}
	switch sc.LastOutcome {
	case "dropped_backpressure":
		last = warnStyle.Render("full")
	case "dropped_global_cap":
		last = warnStyle.Render("cap")
	}
	open := "-"
	if sc.MaxOpen > 0 {
		open = Trunc(fmt.Sprintf("%d/%d", sc.Open, sc.MaxOpen), tickValW)
	}
	return l.cols(scannerLabel(sc), open, last, next, durText(sc.Every))
}

// durText is a short duration: 45s, 12m, 3h, 2d.
func durText(d time.Duration) string {
	d = max(d, 0)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}
