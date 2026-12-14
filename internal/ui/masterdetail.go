package ui

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/keymap"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// View 3, master-detail: a grouped issue list on the left, a tabbed detail
// of the selected issue on the right. Layout by width: >=140 wide, 100..139 a
// two-column stack, below 100 narrow.

const (
	wideFrom  = 140
	stackFrom = 100
)

// Groups of the issue list, in display order.
const (
	grpBlocked = iota
	grpApprove
	grpWaiting
	grpDone
)

var groupTitles = [...]string{"NEEDS YOU · blocked", "NEEDS YOU · approve to start  (a)", "WAITING · nothing for you to do", "DONE"}

var detailTabs = [...]string{"Why", "Plan", "Jobs", "Log", "Labels"}

// mdRow is one selectable row of the list.
type mdRow struct {
	Group  int
	Mark   string // "!" "?" "~" "●" "+"
	Number int
	Reason string
	Title  string
}

var (
	redStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	yellowStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	blueStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))
	greenStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
)

func markStyle(mark string) lipgloss.Style {
	switch mark {
	case "!":
		return redStyle
	case "?":
		return yellowStyle
	case "~":
		return blueStyle
	case "●", "*":
		return greenStyle
	}
	return dimStyle
}

// asciiFromEnv reports whether the locale is not UTF-8. It reads LC_ALL,
// LC_CTYPE and LANG in POSIX order.
func asciiFromEnv() bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := os.Getenv(k); v != "" {
			v = strings.ToUpper(v)
			return !(strings.Contains(v, "UTF-8") || strings.Contains(v, "UTF8"))
		}
	}
	return true
}

// glyphs is the drawing set: Unicode or an ASCII fallback.
type glyphs struct {
	run, ptr, full, empty, dash, dot, free string
	heavy, double, light                   [6]string // h, v, tl, tr, bl, br
}

func mdGlyphs(ascii bool) glyphs {
	if ascii {
		a := [6]string{"-", "|", "+", "+", "+", "+"}
		d := [6]string{"=", "|", "+", "+", "+", "+"}
		return glyphs{"*", ">", "#", ".", "-", "|", "o", a, d, a}
	}
	return glyphs{"●", "▸", "▰", "▱", "╌", "·", "○",
		[6]string{"━", "┃", "┏", "┓", "┗", "┛"},
		[6]string{"═", "║", "╔", "╗", "╚", "╝"},
		[6]string{"─", "│", "┌", "┐", "└", "┘"}}
}

// groupRows builds the selectable rows in group order. An issue appears once.
func groupRows(s snapshot.Snapshot, g glyphs) []mdRow {
	var rows []mdRow
	seen := map[int]bool{}
	titles := map[int]string{}
	for _, o := range s.Open {
		titles[o.Number] = o.Title
	}
	for _, r := range s.Running {
		if r.Issue > 0 && titles[r.Issue] == "" {
			titles[r.Issue] = r.Title
		}
	}
	running := map[int]bool{}
	for _, r := range s.Running {
		running[r.Issue] = true
	}
	add := func(grp int, mark string, n int, reason, title string) {
		if n <= 0 || seen[n] {
			return
		}
		seen[n] = true
		rows = append(rows, mdRow{grp, mark, n, reason, title})
	}
	for _, q := range s.Queue {
		add(grpApprove, "?", q.Issue, "not approved", q.Title)
	}
	for _, o := range s.Open {
		switch {
		case running[o.Number]:
			add(grpWaiting, g.run, o.Number, "running", o.Title)
		case o.Block != nil && o.Block.Code == snapshot.BlockWaiting:
			add(grpWaiting, "~", o.Number, o.Block.Text, o.Title)
		case o.Block != nil:
			add(grpBlocked, "!", o.Number, o.Block.Code, o.Title)
		default:
			add(grpWaiting, "~", o.Number, "waiting", o.Title)
		}
	}
	for _, x := range s.Issues {
		switch {
		case running[x.Issue] || strings.HasSuffix(x.State, " running"):
			add(grpWaiting, g.run, x.Issue, "running", titles[x.Issue])
		default:
			reason := "done"
			if strings.HasSuffix(x.State, " failed") {
				reason = "failed"
			}
			add(grpDone, "+", x.Issue, reason, titles[x.Issue])
		}
	}
	sort.SliceStable(rows, func(i, k int) bool { return rows[i].Group < rows[k].Group })
	return rows
}

// rows are the selectable rows of the active view: grouped in view 3, one
// per issue of the day otherwise.
func (m Model) rows() []mdRow {
	if m.view == 3 {
		return groupRows(m.snap, mdGlyphs(m.ascii))
	}
	nums := m.issueNumbers()
	out := make([]mdRow, 0, len(nums))
	for _, n := range nums {
		out = append(out, mdRow{Number: n})
	}
	return out
}

// sel is the issue number of the selected row, 0 when there is none.
func (m Model) sel() int {
	r := m.rows()
	if m.selected < 0 || m.selected >= len(r) {
		return 0
	}
	return r[m.selected].Number
}

// box draws a w x h panel with a title and a right-hand label in its top edge.
func box(set [6]string, title, right string, lines []string, w, h int) []string {
	if w < 4 || h < 2 {
		out := make([]string, max(h, 0))
		for i := range out {
			out[i] = fit("", w)
		}
		return out
	}
	inner := w - 2
	left := set[0] + " " + Trunc(title, max(inner-3, 0)) + " "
	rt := ""
	if right != "" {
		rt = " " + Trunc(right, max(inner/2, 0)) + " " + set[0]
	}
	fill := inner - ansi.StringWidth(left) - ansi.StringWidth(rt)
	if fill < 0 {
		rt, fill = "", inner-ansi.StringWidth(left)
	}
	top := set[2] + fit(left+strings.Repeat(set[0], max(fill, 0))+rt, inner) + set[3]
	out := []string{top}
	for i := 0; i < h-2; i++ {
		l := ""
		if i < len(lines) {
			l = lines[i]
		}
		out = append(out, set[1]+fit(l, inner)+set[1])
	}
	return append(out, set[4]+strings.Repeat(set[0], inner)+set[5])
}

func joinCols(a, b []string) []string {
	n := max(len(a), len(b))
	out := make([]string, n)
	for i := range out {
		if i < len(a) {
			out[i] = a[i]
		}
		if i < len(b) {
			out[i] += b[i]
		}
	}
	return out
}

func bar(frac float64, n int, g glyphs) string {
	if n <= 0 {
		return ""
	}
	if frac < 0 || frac != frac {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	k := int(frac*float64(n) + 0.5)
	return strings.Repeat(g.full, k) + strings.Repeat(g.empty, n-k)
}

func sep(g glyphs, n int) string { return dimStyle.Render(strings.Repeat(g.dash, max(n, 0))) }

// listLines draws the rows (with group headings when headings is set) and
// scrolls so the selected row shows in h lines.
func listLines(m Model, rows []mdRow, g glyphs, headings bool, h int) []string {
	var lines []string
	selLine := 0
	last := -1
	for i, r := range rows {
		if headings && r.Group != last {
			if last >= 0 {
				lines = append(lines, "")
			}
			lines = append(lines, " "+dimStyle.Render(groupTitles[r.Group]))
			last = r.Group
		}
		ptr := "  "
		if i == m.selected {
			ptr = g.ptr + " "
			selLine = len(lines)
		}
		l := fmt.Sprintf(" %s%s #%-4d %-13s %s", ptr, markStyle(r.Mark).Render(r.Mark), r.Number, Trunc(r.Reason, 13), Trunc(r.Title, 200))
		if i == m.selected {
			l = selStyle.Render(ansi.Strip(l))
		}
		lines = append(lines, l)
	}
	if len(rows) == 0 {
		if !m.snap.IssuesLoaded {
			lines = append(lines, " "+loadingRow(m))
		} else {
			lines = append(lines, " "+dimStyle.Render("no issues"))
		}
	}
	if headings {
		lines = append(lines, "", " "+legend(g))
	}
	if h > 0 && len(lines) > h {
		start := max(selLine-h/2, 0)
		start = min(start, len(lines)-h)
		lines = lines[start : start+h]
	}
	return lines
}

func legend(g glyphs) string {
	return dimStyle.Render("! blocked  ? needs approval  ~ waiting  " + g.run + " running  + done")
}

// runningLines is the Running used/max panel body: jobs and countdown bars.
func runningLines(m Model, g glyphs, w int) []string {
	s := m.snap
	var lines []string
	if len(s.Running) == 0 {
		queued := 0
		for _, x := range s.Pool.Waiting {
			queued += x.Count
		}
		lines = append(lines, fmt.Sprintf(" nothing running %s %d queued %s %d paused", g.dot, queued, g.dot, len(s.Pause)+len(s.Paused)))
	}
	for _, r := range s.Running {
		ref := "scan"
		if r.Issue > 0 {
			ref = fmt.Sprintf("#%d", r.Issue)
		}
		lines = append(lines, fmt.Sprintf(" %-6s %s:%s %s %s", ref, Clean(r.Stage), Clean(r.Role), dur(r.Elapsed), usd(r.LiveCostUSD)))
	}
	lines = append(lines, sep(g, w-2))
	paused := map[string]bool{}
	for _, p := range s.Pause {
		paused[p.Loop] = true
	}
	bw := min(max(w-2-22, 0), 40)
	for _, t := range s.Ticks {
		cd := strings.TrimPrefix(countdown(t, t.Active, paused[t.Loop], s.TakenAt), "in ")
		lines = append(lines, fmt.Sprintf(" %-10s %-8s %s", Trunc(t.Loop, 10), cd, bar(tickFrac(t, s), bw, g)))
	}
	return lines
}

// tickFrac is how far a loop is through its wait; 0 when times are unknown.
func tickFrac(t snapshot.TickView, s snapshot.Snapshot) float64 {
	if t.End.IsZero() || t.NextAt.IsZero() || !t.NextAt.After(t.End) {
		return 0
	}
	return float64(s.TakenAt.Sub(t.End)) / float64(t.NextAt.Sub(t.End))
}

func runningTitle(m Model, g glyphs) string {
	p := m.snap.Pool
	t := runningHeading(p)
	if p.Max > 0 && p.Max <= 16 {
		var dots []string
		for i := 0; i < p.Max; i++ {
			if i < p.Used {
				dots = append(dots, g.run)
			} else {
				dots = append(dots, g.free)
			}
		}
		t += "  " + strings.Join(dots, " ")
	}
	return t
}

func findOpen(s snapshot.Snapshot, n int) *snapshot.OpenIssue {
	for i := range s.Open {
		if s.Open[i].Number == n {
			return &s.Open[i]
		}
	}
	return nil
}

func findView(s snapshot.Snapshot, n int) *snapshot.IssueView {
	for i := range s.Issues {
		if s.Issues[i].Issue == n {
			return &s.Issues[i]
		}
	}
	return nil
}

// wrapped puts label before the first line of text and indents the rest.
func wrapped(label, text string, w int) []string {
	const lw = 10
	text = Clean(text)
	var out []string
	for i, l := range strings.Split(ansi.Wrap(text, max(w-lw-1, 8), ""), "\n") {
		if i == 0 {
			out = append(out, fmt.Sprintf(" %-*s%s", lw, label, l))
		} else {
			out = append(out, strings.Repeat(" ", lw+1)+l)
		}
	}
	return out
}

func tabBar(m Model) string {
	var parts []string
	for i, t := range detailTabs {
		if i == m.tab {
			parts = append(parts, titleStyle.Render("[ "+t+" ]"))
		} else {
			parts = append(parts, " "+t+" ")
		}
	}
	return " " + strings.Join(parts, " ")
}

func rowWord(r mdRow) string {
	switch r.Group {
	case grpBlocked:
		return "BLOCKED"
	case grpApprove:
		return "NEEDS APPROVAL"
	case grpDone:
		return "DONE"
	}
	if r.Reason == "running" {
		return "RUNNING"
	}
	return "WAITING"
}

func eventMatches(e snapshot.Event, n int) bool {
	re := regexp.MustCompile(fmt.Sprintf(`(#|issue=|issue_number=)%d($|[^0-9])`, n))
	return re.MatchString(e.Msg + " " + e.Attrs)
}

// detailLines is the body of the detail panel for the selected row.
func detailLines(m Model, r mdRow, g glyphs, w, h int) []string {
	s := m.snap
	o := findOpen(s, r.Number)
	iv := findView(s, r.Number)
	lines := []string{tabBar(m), " " + sep(g, w-4)}
	switch detailTabs[m.tab] {
	case "Why":
		head := " " + markStyle(r.Mark).Render(rowWord(r))
		if o != nil && o.Block != nil {
			head += "   " + Clean(o.Block.Code)
		} else {
			head += "   " + Clean(r.Reason)
		}
		lines = append(lines, head, "")
		switch {
		case o != nil && o.Block != nil:
			lines = append(lines, wrapped("Why", o.Block.Text, w)...)
			lines = append(lines, "")
			lines = append(lines, wrapped("You do", "1. "+o.Block.Clear, w)...)
		case r.Group == grpApprove:
			lines = append(lines, wrapped("Why", "Triage finished and the plan waits for ard:approved.", w)...)
			lines = append(lines, "")
			lines = append(lines, wrapped("You do", "1. Read the plan (Plan tab), then press a to approve.", w)...)
		default:
			lines = append(lines, wrapped("Why", "Nothing for you to do on this issue.", w)...)
		}
		lines = append(lines, "")
		lines = append(lines, wrapped("ETA", etaText(s, r.Number, m.clock()), w)...)
		if o != nil && len(o.Timeline) > 0 {
			var parts []string
			for _, t := range o.Timeline {
				parts = append(parts, Clean(t.Stage+":"+t.Role+" "+t.Status))
			}
			lines = append(lines, wrapped("Timeline", strings.Join(parts, " "+g.dash+" "), w)...)
		}
		lines = append(lines, wrapped("Cost", costText(iv), w)...)
	case "Plan":
		url := ""
		for _, q := range s.Queue {
			if q.Issue == r.Number {
				url = q.PlanURL
			}
		}
		if url == "" {
			lines = append(lines, " "+dimStyle.Render("no plan link in the snapshot for this issue"))
		} else {
			lines = append(lines, wrapped("Plan", url, w)...)
		}
	case "Jobs":
		if o == nil || len(o.Timeline) == 0 {
			lines = append(lines, " "+dimStyle.Render("no jobs recorded"))
			if iv != nil {
				lines = append(lines, wrapped("Today", costText(iv), w)...)
			}
			break
		}
		lines = append(lines, fmt.Sprintf(" %-22s %-9s %-4s %s", "job", "result", "try", "cost"))
		for _, t := range o.Timeline {
			lines = append(lines, fmt.Sprintf(" %-22s %-9s %-4d %s", Trunc(t.Stage+":"+t.Role, 22), Trunc(t.Status, 9), t.Attempt, usd(t.CostUSD)))
		}
	case "Log":
		if m.agentLog != nil {
			if m.logKey == logKeyOf(r.Number, jobIDOf(m, r.Number)) {
				lines = append(lines, m.logTabLines(w, h)...)
				break
			}
			if _, ok := m.logJob(r.Number); ok {
				lines = append(lines, " "+dimStyle.Render("loading agent log…"))
				break
			}
		}
		n := 0
		for _, e := range s.Events {
			if eventMatches(e, r.Number) {
				lines = append(lines, " "+Trunc(fmt.Sprintf("%s %s %s", tz().ShortSec(e.Time), e.Msg, e.Attrs), w-3))
				n++
			}
		}
		if n == 0 {
			lines = append(lines, " "+dimStyle.Render("no events mention this issue"))
		}
	case "Labels":
		if o == nil || len(o.Labels) == 0 {
			lines = append(lines, " "+dimStyle.Render("no labels known"))
		}
		if o != nil {
			for _, l := range o.Labels {
				lines = append(lines, " "+Trunc(l, w-3))
			}
		}
	}
	return lines
}

func etaText(s snapshot.Snapshot, n int, now time.Time) string {
	for _, r := range s.Running {
		if r.Issue == n {
			if r.ETA.Known {
				if !r.ETA.PastMedianAt.IsZero() {
					return "running, " + etaRemaining(r.ETA, now)
				}
				return "running, ends in " + etaRemaining(r.ETA, now)
			}
			return "running, estimate unknown"
		}
	}
	return "-"
}

func costText(iv *snapshot.IssueView) string {
	if iv == nil {
		return "-"
	}
	c := fmt.Sprintf("%s over %d jobs", usd(iv.CostUSD), iv.Jobs)
	if iv.Period != "" {
		c += " (" + iv.Period + ")"
	}
	return c
}

func jobIDOf(m Model, n int) string {
	j, _ := m.logJob(n)
	return j.JobID
}

func hints(m Model, r mdRow, ok bool) string {
	h := m.expandRow(keymap.ScreenMasterDetail, "{move_down}/{move_up} move  {open} detail  {prev_tab}/{next_tab} tab")
	if m.agentLog != nil && detailTabs[m.tab] == "Log" {
		h += m.expandRow(keymap.ScreenMasterDetail, "  {raw_log} view  ↑/↓ {page_up}/{page_down} scroll  {autoscroll} autoscroll  {full_screen} full  {filter} filter")
	}
	if ok && r.Group == grpApprove && m.approve != nil {
		h += m.expandRow(keymap.ScreenMasterDetail, "  {approve} approve")
	}
	if m.open != nil {
		h += m.expandRow(keymap.ScreenMasterDetail, "  {open_browser} open")
	}
	return h
}

// mdLayout is the one source of truth for view 3's geometry; renderMasterDetail
// draws it and logWidthRows sizes the Log tab from it.
type mdLayout struct {
	full, wide, stack bool
	listW, topH       int
	detailW, detailH  int // detailH is 0 when the narrow layout has no detail box
}

func mdLayoutFor(w, bodyH int, full bool) mdLayout {
	switch {
	case full:
		return mdLayout{full: true, detailW: w, detailH: bodyH}
	case w >= wideFrom:
		return mdLayout{wide: true, listW: 62, detailW: w - 62, detailH: bodyH}
	case w >= stackFrom:
		topH := max(bodyH*2/5, 6)
		return mdLayout{stack: true, listW: w / 2, topH: topH, detailW: w, detailH: bodyH - topH}
	}
	return mdLayout{}
}

// renderMasterDetail draws view 3 into bodyH rows of width w.
func renderMasterDetail(m Model, w, bodyH int) []string {
	g := mdGlyphs(m.ascii)
	rows := m.rows()
	var cur mdRow
	ok := m.selected >= 0 && m.selected < len(rows)
	if ok {
		cur = rows[m.selected]
	}
	detail := func(dw, dh int) []string {
		title, right := "Detail", ""
		var body []string
		if ok {
			title = fmt.Sprintf("#%d  %s", cur.Number, cur.Title)
			body = detailLines(m, cur, g, dw, max(dh-2-2-1, 1))
			if room := dh - 2; room > len(body)+1 {
				body = append(padTo(body, room-1), " "+dimStyle.Render(hints(m, cur, ok)))
			}
		} else {
			body = []string{" " + dimStyle.Render("select an issue")}
		}
		if m.open != nil && ok {
			right = "o: open on GitHub"
		}
		return box(g.double, title, right, body, dw, dh)
	}
	runBox := func(rw, rh int) []string {
		return box(g.light, runningTitle(m, g), "Next tick", runningLines(m, g, rw), rw, rh)
	}
	n := len(m.rows())
	lay := mdLayoutFor(w, bodyH, m.fullLog())
	switch {
	case lay.full:
		return detail(lay.detailW, lay.detailH)
	case lay.wide:
		lw := lay.listW
		runH := min(len(m.snap.Ticks)+len(m.snap.Running)+5, bodyH/2)
		runH = max(runH, 4)
		list := box(g.heavy, fmt.Sprintf("Issues %s %d open", g.dot, len(m.snap.Open)), "", listLines(m, rows, g, true, bodyH-runH-2), lw, bodyH-runH)
		left := append(list, runBox(lw, runH)...)
		return joinCols(left, detail(lay.detailW, lay.detailH))
	case lay.stack:
		topH := lay.topH
		lw := lay.listW
		list := box(g.heavy, fmt.Sprintf("Issues %s %d", g.dot, n), "", listLines(m, rows, g, true, topH-2), lw, topH)
		top := joinCols(list, runBox(w-lw, topH))
		return append(top, detail(lay.detailW, lay.detailH)...)
	}
	tickH := 6
	if bodyH < 16 {
		tickH = 0
	}
	listH := bodyH - tickH
	body := padTo(listLines(m, rows, g, false, listH-2-4), listH-2-4)
	body = append(body, sep(g, w-2))
	body = append(body, narrowSummary(m, cur, ok, g)...)
	out := box(g.heavy, fmt.Sprintf("Issues %d", n), "enter: details", body, w, listH)
	if tickH > 0 {
		lines := runningLines(m, g, w)
		lines = lines[len(lines)-len(m.snap.Ticks):]
		out = append(out, box(g.light, "Next tick", "", lines, w, tickH)...)
	}
	return out
}

func padTo(l []string, n int) []string {
	for len(l) < n {
		l = append(l, "")
	}
	return l
}

// narrowSummary is the three-line summary of the selected issue.
func narrowSummary(m Model, r mdRow, ok bool, g glyphs) []string {
	if !ok {
		return []string{" " + dimStyle.Render("no issue selected"), "", ""}
	}
	s := m.snap
	o := findOpen(s, r.Number)
	why := r.Reason
	do := m.expandRow(keymap.ScreenMasterDetail, "{open} for full detail")
	if o != nil && o.Block != nil {
		why = o.Block.Text
		do = o.Block.Clear
	}
	return []string{
		" " + Trunc(fmt.Sprintf("#%d %s", r.Number, why), 200),
		" " + Trunc("do: "+do, 200),
		" " + Trunc("cost "+costText(findView(s, r.Number))+" "+g.dot+" "+hints(m, r, ok), 200),
	}
}

// mdFooter is the footer of view 3: its top keys and "? all keys", at most 80
// cells. When too long it drops H hold, then h human, then a approve.
func (m Model) mdFooter() string {
	build := func(hold, human, approve bool) string {
		kf := func(t string) string { return m.expandRow(keymap.ScreenMasterDetail, t) }
		parts := []string{kf("{move_down}/{move_up} move"), kf("{open} detail"), kf("{prev_tab} {next_tab} tabs")}
		if m.open != nil {
			parts = append(parts, kf("{open_browser} open"))
		}
		if approve && m.approve != nil {
			parts = append(parts, kf("{approve} approve"))
		}
		if m.hold != nil {
			if human {
				parts = append(parts, kf("{needs_human} human"))
			}
			if hold {
				parts = append(parts, kf("{hold} hold"))
			}
		}
		if m.agentLog != nil && detailTabs[m.tab] == "Log" {
			parts = append(parts, kf("{raw_log} view"))
		}
		return strings.Join(append(parts, "? all keys"), "  ")
	}
	for _, f := range [][3]bool{{true, true, true}, {false, true, true}, {false, false, true}, {false, false, false}} {
		if s := build(f[0], f[1], f[2]); ansi.StringWidth(s) <= 80 {
			return s
		}
	}
	return build(false, false, false)
}
