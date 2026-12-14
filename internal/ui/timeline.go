package ui

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/keymap"
	"os"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// Layouts of the Timeline view, picked by terminal width.
const (
	layNarrow = iota
	layStack
	layWide
)

func tlLayout(w int) int {
	switch {
	case w >= 140:
		return layWide
	case w >= 100:
		return layStack
	}
	return layNarrow
}

// tlGlyphs are the marks the view draws; some are ambiguous width, so a
// non-UTF-8 locale gets ASCII ones.
type tlGlyphs struct {
	diamond, dot, ran, proj, queue, now, axis, reset, arrow, sep, to, ell string
}

func tlGlyphSet(utf8 bool) tlGlyphs {
	if utf8 {
		return tlGlyphs{"◆", "●", "█", "▒", "░", "│", "─", "▼", "→", "·", "→", "…"}
	}
	return tlGlyphs{"*", "o", "#", "=", ":", "|", "-", "v", ">", "-", "->", "..."}
}

// isUTF8 reports whether the locale (LC_ALL, LC_CTYPE, then LANG) is UTF-8.
func isUTF8(get func(string) string) bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := strings.ToLower(get(k)); v != "" {
			return strings.Contains(v, "utf-8") || strings.Contains(v, "utf8")
		}
	}
	return false
}

func (m Model) glyphSet() tlGlyphs {
	get := m.env
	if get == nil {
		get = os.Getenv
	}
	return tlGlyphSet(isUTF8(get))
}

// tlItem is one row of the Not-workable list.
type tlItem struct {
	num                   int
	title, code, why, clr string
	mark, word            string
	style                 lipgloss.Style
}

func tlMarkFor(code string) (string, string, lipgloss.Style) {
	c := strings.ToLower(code)
	switch {
	case strings.Contains(c, "approv"):
		return "?", "approval", yellowStyle
	case strings.Contains(c, "human"), strings.Contains(c, "fail"), strings.Contains(c, "untrusted"):
		return "!", "blocked", redStyle
	}
	return "~", "waiting", blueStyle
}

// tlItems are the open issues with a blocking reason, then the needs-you
// items that are not already among them.
func tlItems(s snapshot.Snapshot) []tlItem {
	var out []tlItem
	seen := map[int]bool{}
	for _, o := range s.Open {
		if o.Block == nil {
			continue
		}
		mk, wd, st := tlMarkFor(o.Block.Code)
		seen[o.Number] = true
		out = append(out, tlItem{num: o.Number, title: o.Title, code: o.Block.Code, why: o.Block.Text, clr: o.Block.Clear, mark: mk, word: wd, style: st})
	}
	for _, n := range s.NeedsYou {
		if n.Issue > 0 && seen[n.Issue] {
			continue
		}
		mk, wd, st := tlMarkFor(n.Code)
		out = append(out, tlItem{num: n.Issue, title: n.Title, code: n.Code, why: n.Text, clr: n.Clear, mark: mk, word: wd, style: st})
	}
	return out
}

func (m *Model) tlMove(d int) {
	n := len(tlItems(m.snap))
	m.tlSel += d
	if m.tlSel > n-1 {
		m.tlSel = n - 1
	}
	if m.tlSel < 0 {
		m.tlSel = 0
	}
}

func tlSection(t string, w int) string { return headStyle.Render(Trunc(t, w)) }

// tlCols is a row of bar cells.
type tlCols []string

func newCols(n int, fill string) tlCols {
	c := make(tlCols, max(n, 1))
	for i := range c {
		c[i] = fill
	}
	return c
}

func (c tlCols) set(i int, s string) {
	if i >= 0 && i < len(c) {
		c[i] = s
	}
}

func (c tlCols) String() string { return strings.Join(c, "") }

// colAt maps offset d inside [0,total) to a column of a bw-wide bar, clamped.
func colAt(d, total time.Duration, bw int) int {
	if total <= 0 || bw <= 0 {
		return 0
	}
	c := int(int64(d) * int64(bw) / int64(total))
	return min(max(c, 0), bw-1)
}

// tlRow is label, bar and right text in a w-wide row.
func tlRow(label string, lw int, bar string, right string, w int) string {
	return fit(fit(label, lw)+" "+bar+" "+right, w)
}

func tlBarW(w, lw, rw int) int { return max(w-lw-rw-2, 4) }

// tlAxis writes labels at the given offsets under a bar.
func tlAxis(lw int, bw int, total, base time.Duration, step time.Duration, names []string) string {
	buf := []rune(strings.Repeat(" ", bw))
	end := -1
	for i, nm := range names {
		c := colAt(base+time.Duration(i)*step, total, bw)
		if c <= end {
			continue
		}
		r := []rune(nm)
		if c+len(r) > bw {
			c = bw - len(r)
			if c <= end || c < 0 {
				continue
			}
		}
		copy(buf[c:], r)
		end = c + len(r)
	}
	return strings.Repeat(" ", lw+1) + string(buf)
}

func tlTicks(m Model, w, lay int, g tlGlyphs) []string {
	s := m.snap
	span := 10 * time.Minute
	title := "Next ticks " + g.sep + " now " + g.to + " +10 min   W: wake all now"
	if lay == layNarrow {
		span, title = 5*time.Minute, "Next ticks "+g.sep+" now "+g.to+" +5 min"
	}
	out := []string{tlSection(title, w)}
	paused := map[string]bool{}
	for _, p := range s.Pause {
		paused[p.Loop] = true
	}
	const lw, rw = 10, 18
	bw := tlBarW(w, lw, rw)
	limit := [3]int{3, 5, 8}[lay]
	for i, t := range s.Ticks {
		if i == limit {
			out = append(out, fit(dimStyle.Render(fmt.Sprintf(g.ell+" %d more loops", len(s.Ticks)-i)), w))
			break
		}
		cols := newCols(bw, g.axis)
		cd := countdown(t, t.Active, paused[t.Loop], s.TakenAt)
		if !t.Active && !paused[t.Loop] && !t.NextAt.IsZero() {
			d := t.NextAt.Sub(s.TakenAt)
			c := colAt(d, span, bw)
			if d >= span {
				c = bw - 1
			}
			cols.set(c, g.diamond)
		}
		right := "next " + cd
		out = append(out, tlRow(Clean(t.Loop), lw, cols.String(), right, w))
	}
	if len(s.Ticks) == 0 {
		out = append(out, dimStyle.Render("no loops"))
	}
	var hk []string
	if n := len(s.Queue); n > 0 {
		hk = append(hk, fmt.Sprintf("approvals %d queued", n))
	}
	if s.Spend.Today.Any {
		hk = append(hk, fmt.Sprintf("spend today $%.2f", s.Spend.Today.USD))
	}
	if len(hk) > 0 {
		out = append(out, fit(dimStyle.Render("housekeeping: "+strings.Join(hk, " "+g.sep+" ")), w))
	}
	return out
}

func tlGantt(m Model, w, lay int, g tlGlyphs) []string {
	s := m.snap
	before, after := 5*time.Minute, 15*time.Minute
	if lay == layNarrow {
		before, after = 3*time.Minute, 9*time.Minute
	}
	total := before + after
	lw, rw := [3]int{12, 16, 18}[lay], 8
	bw := tlBarW(w, lw, rw)
	nowC := colAt(before, total, bw)
	pods := min(max(s.Pool.Max, len(s.Running)), 16)
	shown := min(pods, [3]int{3, 5, 8}[lay])
	out := []string{tlSection(runningHeading(s.Pool)+" "+g.sep+" pods", w)}

	type podRow struct {
		label, right string
		cols         tlCols
	}
	rows := make([]podRow, pods)
	for i := range rows {
		rows[i] = podRow{label: fmt.Sprintf("%d free", i+1), right: "-", cols: newCols(bw, " ")}
	}
	for i, r := range s.Running {
		if i >= pods {
			break
		}
		ref := "scan"
		if r.Issue > 0 {
			ref = fmt.Sprintf("#%d", r.Issue)
		}
		p := &rows[i]
		p.label = fmt.Sprintf("%d %s %s", i+1, ref, Clean(r.Role))
		p.right = dur(r.Elapsed)
		el := max(r.Elapsed, 0)
		for c := colAt(before-el, total, bw); c < nowC; c++ {
			p.cols.set(c, greenStyle.Render(g.ran))
		}
		if r.ETA.Known && r.ETA.At.After(s.TakenAt) {
			end := colAt(before+r.ETA.At.Sub(s.TakenAt), total, bw)
			for c := nowC + 1; c <= end; c++ {
				p.cols.set(c, dimStyle.Render(g.proj))
			}
		}
	}
	next := len(s.Running)
	for _, q := range s.Queued {
		for k := 0; k < q.Count && next < pods; k++ {
			p := &rows[next]
			next++
			p.label = fmt.Sprintf("%d %s", next, Clean(q.Role))
			p.right = "queued"
			start := time.Duration(0)
			if q.NextTick.After(s.TakenAt) {
				start = q.NextTick.Sub(s.TakenAt)
			}
			end := start
			switch {
			case q.ETA.Known && q.ETA.At.After(s.TakenAt):
				end = q.ETA.At.Sub(s.TakenAt)
			case q.MedianOK:
				end = start + q.Median
			}
			from := max(colAt(before+start, total, bw), nowC+1)
			for c := from; c <= max(colAt(before+end, total, bw), from); c++ {
				p.cols.set(c, dimStyle.Render(g.queue))
			}
		}
	}
	for i := 0; i < shown; i++ {
		rows[i].cols.set(nowC, g.now)
		out = append(out, tlRow(Clean(rows[i].label), lw, rows[i].cols.String(), rows[i].right, w))
	}
	if pods > shown {
		out = append(out, fit(dimStyle.Render(fmt.Sprintf(g.ell+" %d more pods", pods-shown)), w))
	}
	names := []string{"-5m", "now", "+5m", "+10m", "+15m"}
	if lay == layNarrow {
		names = []string{"-3m", "now", "+3m", "+6m", "+9m"}
	}
	step := 5 * time.Minute
	if lay == layNarrow {
		step = 3 * time.Minute
	}
	out = append(out, fit(dimStyle.Render(tlAxis(lw, bw, total, 0, step, names)), w))
	out = append(out, fit(dimStyle.Render(fmt.Sprintf("%s %s ran  %s projected  %s queued  %s now", strings.Repeat(" ", lw), g.ran, g.proj, g.queue, g.now)), w))
	return out
}

func tlHorizon(m Model, w, lay int, g tlGlyphs) []string {
	s := m.snap
	span := 8 * time.Hour
	lw, rw := [3]int{12, 16, 18}[lay], 18
	bw := tlBarW(w, lw, rw)
	out := []string{tlSection("Horizon "+g.sep+" now "+g.to+" +8h", w)}
	mark := func(at time.Time) (string, string) {
		cols := newCols(bw, g.axis)
		d := at.Sub(s.TakenAt)
		right := "at " + tz().Short(at)
		switch {
		case d >= span:
			cols.set(bw-1, g.arrow)
			right += " " + g.arrow + "8h"
		default:
			cols.set(colAt(d, span, bw), g.reset)
		}
		return cols.String(), right
	}
	for _, x := range s.Limits.Windows {
		bar, right := mark(x.ResetsAt)
		out = append(out, tlRow(fmt.Sprintf("%s %.0f%%", Clean(x.Window), x.Utilization*100), lw, bar, "resets "+right[3:], w))
	}
	if len(s.Limits.Windows) == 0 {
		out = append(out, dimStyle.Render("limits: no readings"))
	}
	if s.Spend.Today.Any || s.Spend.RepoCap > 0 {
		reset := s.DayFrom.Add(24 * time.Hour)
		if s.DayFrom.IsZero() {
			reset = s.TakenAt.Truncate(24 * time.Hour).Add(24 * time.Hour)
		}
		bar, right := mark(reset)
		lbl := fmt.Sprintf("$%.2f", s.Spend.Today.USD)
		if s.Spend.RepoCap > 0 {
			lbl += fmt.Sprintf("/$%.0f", s.Spend.RepoCap)
		}
		out = append(out, tlRow("budget "+lbl, lw, bar, "resets "+right[3:], w))
	}
	if len(s.Paused) == 0 {
		out = append(out, dimStyle.Render("paused work: none"))
	}
	for _, p := range s.Paused {
		bar, right := mark(p.At)
		what := p.Kind
		if p.Family != "" {
			what += " " + Clean(p.Family)
		} else if p.Role != "" {
			what += " " + Clean(p.Role)
		}
		out = append(out, tlRow("paused "+what, lw, bar, "resumes "+right[3:], w))
	}
	out = append(out, fit(dimStyle.Render(tlAxis(lw, bw, span, 0, 2*time.Hour, []string{"now", "+2h", "+4h", "+6h", "+8h"})), w))
	return out
}

func tlJobs(m Model, w int, g tlGlyphs) []string {
	out := []string{}
	for _, r := range m.snap.Running {
		ref := "scan"
		if r.Issue > 0 {
			ref = fmt.Sprintf("#%d", r.Issue)
		}
		if r.PR > 0 {
			ref += fmt.Sprintf(" PR#%d", r.PR)
		}
		out = append(out, fit(greenStyle.Render(g.dot+" running")+fmt.Sprintf(" %s %s:%s %s %s", ref, Clean(r.Stage), Clean(r.Role), dur(r.Elapsed), usd(r.LiveCostUSD)), w))
	}
	if len(out) == 0 {
		out = append(out, dimStyle.Render("no jobs running"))
	}
	return out
}

// tlList draws the Not-workable rows around the selection, in at most room
// rows, with the why line under the selected item when open.
func tlList(m Model, w, room int) []string {
	items := tlItems(m.snap)
	if len(items) == 0 {
		return []string{dimStyle.Render("nothing blocked")}
	}
	var rows []string
	selAt := 0
	for i, it := range items {
		ref := "host"
		if it.num > 0 {
			ref = fmt.Sprintf("#%d", it.num)
		}
		mw := it.mark + " " + it.word
		rest := fmt.Sprintf(" %s %s: %s", ref, Clean(it.code), Clean(it.title))
		if i == m.tlSel {
			selAt = len(rows)
			rows = append(rows, fit(selStyle.Render(Trunc(mw+rest, w)), w))
			if m.tlWhy {
				rows = append(rows, fit("  why: "+Clean(it.why)+" -> "+Clean(it.clr), w))
			}
			continue
		}
		rows = append(rows, fit(it.style.Render(mw)+rest, w))
	}
	if room < 1 {
		room = 1
	}
	start := 0
	if len(rows) > room {
		start = min(max(selAt-room/2, 0), len(rows)-room)
	}
	return rows[start:min(start+room, len(rows))]
}

func sideBySide(l, r []string, lw, rw int) []string {
	n := max(len(l), len(r))
	out := make([]string, n)
	for i := range out {
		a, b := "", ""
		if i < len(l) {
			a = l[i]
		}
		if i < len(r) {
			b = r[i]
		}
		out[i] = fit(a, lw) + "  " + fit(b, rw)
	}
	return out
}

// renderTimeline is view 4. It is pure: the clock is the snapshot's.
func renderTimeline(m Model, bodyH int) []string {
	w := m.width
	lay := tlLayout(w)
	g := m.glyphSet()
	lines := tlTicks(m, w, lay, g)
	lines = append(lines, tlGantt(m, w, lay, g)...)
	lines = append(lines, tlHorizon(m, w, lay, g)...)
	room := bodyH - len(lines) - 1
	title := fmt.Sprintf("Not workable (%d)   ! blocked  ? approval  ~ waiting  %s running  + done", len(tlItems(m.snap)), g.dot)
	switch lay {
	case layWide:
		lw := (w - 2) / 2
		rw := w - 2 - lw
		left := append([]string{tlSection(fmt.Sprintf("Jobs (%d)", len(m.snap.Running)), lw)}, tlJobs(m, lw, g)...)
		right := append([]string{tlSection(title, rw)}, tlList(m, rw, room)...)
		lines = append(lines, sideBySide(left, right, lw, rw)...)
	case layStack:
		lines = append(lines, tlSection("Jobs", w))
		lines = append(lines, tlJobs(m, w, g)...)
		lines = append(lines, tlSection(title, w))
		lines = append(lines, tlList(m, w, bodyH-len(lines))...)
	default:
		tail := []string{fit(fmt.Sprintf("you: %d waiting on you", len(m.snap.NeedsYou)), w)}
		if m.snap.Spend.Session.Any {
			tail = append(tail, fit(dimStyle.Render(fmt.Sprintf("session $%.2f", m.snap.Spend.Session.USD)), w))
		}
		lines = append(lines, tlSection(fmt.Sprintf("Not workable (%d)", len(tlItems(m.snap))), w))
		lines = append(lines, tlList(m, w, bodyH-len(lines)-len(tail))...)
		lines = append(lines, tail...)
	}
	return lines
}

// timelineFooter is the footer of view 4: its top keys and "? all keys", at
// most 5 keys and 80 cells.
func (m Model) timelineFooter() string {
	kf := func(t string) string { return m.expandRow(keymap.ScreenTimeline, t) }
	parts := []string{kf("{move_down}/{move_up} move"), kf("{open} why")}
	if m.hold != nil {
		parts = append(parts, kf("{needs_human} human"), kf("{hold} hold"))
	}
	if m.approve != nil {
		parts = append(parts, kf("{approve} approve"))
	}
	if len(parts) < 5 {
		parts = append(parts, "1-6 views")
	}
	return strings.Join(append(parts, "? all keys"), "  ")
}
