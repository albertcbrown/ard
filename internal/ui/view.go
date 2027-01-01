package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

const (
	minWidth, minHeight     = 20, 8
	largeWidth, largeHeight = 100, 40
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true)
	headStyle  = lipgloss.NewStyle().Bold(true).Underline(true)
	selStyle   = lipgloss.NewStyle().Reverse(true)
	warnStyle  = lipgloss.NewStyle().Bold(true)
	dimStyle   = lipgloss.NewStyle().Faint(true)
)

func dur(d time.Duration) string {
	d = d.Round(time.Second)
	if d < 0 {
		d = 0
	}
	if d >= time.Hour {
		return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

func usd(p *float64) string {
	if p == nil {
		return "-"
	}
	return fmt.Sprintf("$%.2f", *p)
}

// runningHeading is the Running section title: used/max of the slot pool.
func runningHeading(p snapshot.PoolView) string {
	if p.Max <= 0 {
		return "Running -/-"
	}
	h := fmt.Sprintf("Running %d/%d", p.Used, p.Max)
	if p.Override {
		h += fmt.Sprintf(" (config %d)", p.ConfigMax)
	}
	if p.Used > p.Max {
		h += " draining"
	}
	return h
}

// fit makes line exactly w cells wide: line breaks and control bytes are
// removed, SGR styling is kept, the rest is cut with an ellipsis and padded.
func fit(line string, w int) string {
	if w <= 0 {
		return ""
	}
	line = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			return ' '
		case r == 0x1b:
			return r
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || isBidi(r) || r == utf8.RuneError:
			return -1
		}
		return r
	}, line)
	line = ansi.Truncate(line, w, "…")
	if n := ansi.StringWidth(line); n < w {
		line += strings.Repeat(" ", w-n)
	}
	return line
}

// joinEnds puts right at the right edge of a w-wide row, when it fits.
func joinEnds(left, right string, w int) string {
	gap := w - ansi.StringWidth(left) - ansi.StringWidth(right)
	if right == "" || gap < 1 {
		return left
	}
	return left + strings.Repeat(" ", gap) + right
}

func healthWord(s snapshot.Snapshot) string {
	switch {
	case len(s.Pause) > 0:
		return "paused"
	case len(s.Limits.Blocks) > 0:
		return "limited"
	}
	return "ok"
}

// brandRows are the Ard brand and the version under it; hidden below 80 columns.
func brandRows(m Model, w int) (string, string) {
	if w < 80 {
		return "", ""
	}
	ver := ""
	if m.version != "" {
		ver = dimStyle.Render("v" + strings.TrimPrefix(Clean(m.version), "v"))
	}
	return titleStyle.Render("Ard"), ver
}

// frameTop is the two header rows shared by every view (see header.go).
func frameTop(m Model, w int) []string {
	rights, level := asOfRights(m, w)
	return []string{header1(m, w), header2(m, w, rights, level)}
}

func (m Model) defaultFooter() string {
	return m.expandRow(keymap.ScreenAgents, "1-6 views  {next_view}  {help} help  {config} config  {move_down}/{move_up} select  {open_browser} open  {approve} approve  {pause} pause  {slot_up}/{slot_down} slots  {redraw} redraw  {quit} quit")
}

// yn renders the [y/N] of a prompt with the effective confirm key.
func (m Model) yn(s string) string {
	return strings.ReplaceAll(s, "[y/N]", "["+m.keyLabel(keymap.ScreenGlobal, "confirm")+"/N]")
}

// gk expands key tokens of a global-scope text.
func (m Model) gk(t string) string { return m.expandRow(keymap.ScreenGlobal, t) }

func (m Model) footer() string {
	if m.starterDlg != nil {
		return m.starterFooter()
	}
	if m.ctlLog {
		if m.confirmQuit {
			return m.gk("quit? {confirm}/n")
		}
		return m.gk("{back} back") + "  " + m.keyLabel(keymap.ScreenLog, "scroll_page_up") + "/" + m.keyLabel(keymap.ScreenLog, "scroll_page_down") + " scroll  " +
			m.keyLabel(keymap.ScreenLog, "autoscroll") + " autoscroll  " + m.keyLabel(keymap.ScreenLog, "full_screen") + " full" + m.gk("  ? all keys  {quit} quit")
	}
	if m.scPage {
		footer := m.pageHint(keymap.ScreenScanner, "esc back  ↑/↓ run  enter log", "run", "log", false) + m.gk("  ? all keys  {quit} quit")
		if m.scLog {
			footer = m.pageHint(keymap.ScreenScanner, "esc back  pgup/pgdn scroll  s autoscroll  f full", "", "", true) + m.gk("  ? all keys  {quit} quit")
		}
		if m.confirmQuit {
			footer = m.gk("quit? {confirm}/n")
		}
		return footer
	}
	if m.jobPage {
		footer := m.pageHint(keymap.ScreenJob, "esc back  ↑/↓ file  enter view", "file", "view", false) + m.gk("  ? all keys  {quit} quit")
		if m.jobView {
			footer = m.pageHint(keymap.ScreenJob, "esc back  pgup/pgdn scroll  s autoscroll  f full", "", "", true) + m.gk("  ? all keys  {quit} quit")
			if m.jobIsLog() {
				footer = m.pageHint(keymap.ScreenJob, "esc back  pgup/pgdn scroll  s autoscroll  f full", "", "", true) +
					m.expandRow(keymap.ScreenJob, "  {raw_log} view  {toggle_prompt} prompt") + m.gk("  ? all keys  {quit} quit")
			}
		}
		if m.confirmQuit {
			footer = m.gk("quit? {confirm}/n")
		}
		return footer
	}
	if m.detail {
		footer := m.expandRow(keymap.ScreenIssueDetail, "esc back  {panel_left}/{panel_right} panel  ↑/↓ row  {open} open  {open_browser}/{open_pr} browser  ? all keys")
		if m.hold != nil {
			footer = m.expandRow(keymap.ScreenIssueDetail, "esc back  {panel_left}/{panel_right} panel  ↑/↓ row  {open} open  {hold} hold  {open_browser}/{open_pr} browser  ? all keys")
		}
		if m.detailFocus == focusDesc {
			footer = m.expandRow(keymap.ScreenIssueDetail, "esc back  {panel_left}/{panel_right} panel  ↑/↓ scroll  {scroll_top}/{scroll_bottom}  enter full page  ? all keys")
		}
		if m.descFull {
			footer = m.expandRow(keymap.ScreenIssueDetail, "esc back  ↑/↓ scroll  {page_up}/{page_down} page  {scroll_top}/{scroll_bottom} top/bottom  {open_browser} browser  ? all keys")
		}
		if m.confirmHold != nil {
			footer = m.gk("{confirm} confirm  any other key cancels")
		}
		if m.confirmQuit {
			footer = m.gk("quit? {confirm}/n")
		}
		return footer
	}
	footer := m.defaultFooter()
	if m.hold != nil {
		footer = strings.Replace(footer, m.gk("{approve} approve"), m.gk("{approve} approve  {needs_human} needs-human  {hold} hold  {retry} retry"), 1)
	}
	if m.view == 1 {
		footer = m.dashFooter()
	}
	if m.view == 3 {
		footer = m.mdFooter()
	}
	if m.view == 4 {
		footer = m.timelineFooter()
	}
	if m.view == 5 {
		footer = m.calmFooter()
	}
	if m.view == 6 {
		footer = m.ilFooter()
	}
	if m.toast != "" {
		footer = Clean(m.toast)
	}
	if m.status != "" {
		footer = m.status
	}
	if m.confirmUnpause {
		footer = m.gk("unpause? {confirm}/enter")
	}
	if m.confirmQuit {
		footer = m.gk("quit? {confirm}/n")
	}
	if m.view == 2 && strings.HasPrefix(footer, m.expandRow(keymap.ScreenAgents, "1-6 views  {next_view}  {help} help  {config} config  {move_down}/{move_up} select")) {
		footer = m.stagesFooter()
	}
	if m.confirmHold != nil {
		footer = m.gk("{confirm} confirm  any other key cancels")
	}
	if m.confirmRunNow != nil {
		footer = m.gk("{confirm} run now  any other key cancels")
	}
	if m.confirmApprove != nil {
		footer = m.gk("{confirm} approve  any other key cancels")
	}
	if fl := m.footerFilter(max(m.width/2, 10)); fl != "" && m.toast == "" && m.status == "" && !m.confirmQuit {
		footer = fl + "  " + Clean(footer) // the filter first: the hints give way
		if m.width > 0 {
			footer = Trunc(footer, m.width)
		}
	}
	return Clean(footer)
}

// scannerBottomRow is the scanner page's last row: the run-now prompt, else
// a toast or status, else blank.
func scannerBottomRow(m Model, w int) string {
	switch {
	case m.confirmQuit:
		return dimStyle.Render(Trunc(m.footer(), w))
	case m.confirmRunNow != nil:
		return runNowPromptLine(m, m.confirmRunNow, w)
	case m.status != "":
		return dimStyle.Render(Trunc(Clean(m.status), w))
	case m.toast != "":
		return dimStyle.Render(Trunc(Clean(m.toast), w))
	}
	return dimStyle.Render(m.withOpHint("", w))
}

// footerRow is the screen's footer with the operator hint at the right.
func (m Model) footerRow(w int) string {
	return dimStyle.Render(m.withOpHint(m.footer(), w))
}

// Render draws the model into exactly height rows, each exactly width cells
// wide, joined by \n. It is pure: the clock comes from the snapshot. It
// draws nothing before the first WindowSizeMsg. Every string that came from
// outside the process goes through Clean or Trunc, and fit is the last step.
func Render(m Model) string {
	t := m.termHeight
	if !m.op.on || !m.sized || m.width <= 0 || t <= 0 {
		return renderScreen(m)
	}
	if m.help {
		m.height = t // help hides the dock
		return renderScreen(m)
	}
	d := dockRows(t, m.width)
	w := m.width
	if m.op.zoom && d > 0 {
		rows := m.opPaneRows(t-1, w)
		rows = append(rows, dimStyle.Render(m.opZoomFooter()))
		for i, r := range rows {
			rows[i] = fit(r, w)
		}
		return strings.Join(rows, "\n")
	}
	screen := renderScreen(m)
	if d == 0 {
		return screen
	}
	rows := m.opPaneRows(d, w)
	for i, r := range rows {
		rows[i] = fit(r, w)
	}
	return screen + "\n" + strings.Join(rows, "\n")
}

// renderScreen draws the current screen in m.height rows.
func renderScreen(m Model) string {
	w, h := m.width, m.height
	if !m.sized || w <= 0 || h <= 0 {
		return ""
	}
	var rows []string
	switch {
	case w < minWidth || h < minHeight:
		rows = []string{"terminal too small"}
	case m.help:
		rows = renderHelp(m)
	case m.starterDlg != nil:
		rows = renderStarterDialog(m)
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows[:min(len(rows), h-1)], m.footerRow(w))
	case m.cfgScreen:
		rows = renderConfig(m)
	case m.ctlLog:
		bodyH := h - 3
		rows = renderCtlLog(m, bodyH)
		if len(rows) > bodyH+2 {
			rows = rows[:bodyH+2]
		}
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, m.footerRow(w))
	case m.scPage:
		bodyH := h - 3
		rows = renderScannerPage(m, bodyH)
		if len(rows) > bodyH+2 {
			rows = rows[:bodyH+2]
		}
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, scannerBottomRow(m, w))
	case m.jobPage:
		bodyH := h - 3
		rows = renderJobPage(m, bodyH)
		if len(rows) > bodyH+2 {
			rows = rows[:bodyH+2]
		}
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, m.footerRow(w))
	case m.detail:
		bodyH := h - 3
		if m.descFull {
			rows = renderDescPage(m, bodyH)
		} else {
			rows = renderDetail(m, bodyH)
		}
		if p := m.confirmHold; p != nil && len(rows) > 0 {
			rows[0] = holdPromptLine(m, p, w)
		}
		if len(rows) > bodyH+2 {
			rows = rows[:bodyH+2]
		}
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, m.footerRow(w))
	default:
		rows = frameTop(m, w)
		bodyH := h - 3
		var body []string
		if m.view == 1 && m.confirmApprove == nil && m.confirmHold == nil {
			notice := starterNotice(m, w)
			if len(notice) > bodyH/3 {
				notice = notice[:bodyH/3]
			}
			body = append(notice, renderDashboard(m, bodyH-len(notice))...)
		} else if m.view == 2 && m.confirmApprove == nil {
			body = renderStages(m, bodyH)
		} else if m.view == 6 && m.confirmApprove == nil {
			body = renderIssueList(m, w, bodyH)
		} else if m.view == 5 && m.confirmApprove == nil && m.confirmHold == nil {
			body = renderCalm(m, w, bodyH)
		} else if m.view == 3 && m.confirmApprove == nil && m.confirmHold == nil {
			body = renderMasterDetail(m, w, bodyH)
		} else {
			body = renderBody(m, bodyH)
		}
		if len(body) > bodyH {
			body = body[:bodyH]
		}
		if p := m.confirmHold; p != nil && (m.view == 2 || m.view == 6) && m.confirmApprove == nil && len(body) > 0 {
			body[0] = holdPromptLine(m, p, w)
		}
		if p := m.confirmRunNow; p != nil && len(body) > 0 {
			body[0] = runNowPromptLine(m, p, w)
		}
		rows = append(rows, body...)
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, m.footerRow(w))
	}
	if len(rows) > h {
		rows = rows[:h]
	}
	for len(rows) < h {
		rows = append(rows, "")
	}
	for i, r := range rows {
		rows[i] = fit(r, w)
	}
	return strings.Join(rows, "\n")
}

// renderHelp is the full-screen help, bordered like a frame.
func renderHelp(m Model) []string {
	w, h := m.width, m.height
	title := "╔═ Help · ard serve command center "
	closeMsg := " esc or ? to close ═╗"
	fill := w - ansi.StringWidth(title) - ansi.StringWidth(closeMsg)
	top := title + closeMsg
	if fill > 0 {
		top = title + strings.Repeat("═", fill) + closeMsg
	}
	brand, ver := brandRows(m, w)
	text0 := helpLinesFor(m)
	if m.cfgScreen {
		text0 = m.helpLines(viewConfig) // the config page has no blocking reasons
	} else if m.jobPage {
		text0 = m.helpLines(viewJobPage) // nor has the job page
	} else {
		text0 = append(text0, "", "Blocking reasons")
		for _, g := range snapshot.Glossary {
			text0 = append(text0, g.Code+": "+g.Text+" -> "+g.Clear)
		}
	}
	rows := []string{top}
	for i := 0; i < h-2; i++ {
		text := ""
		if i < len(text0) {
			text = text0[i]
		}
		inner := w - 4
		switch i {
		case 0:
			text = joinEnds(text, brand, inner)
		case 1:
			text = joinEnds(text, ver, inner)
		}
		rows = append(rows, "║ "+fit(text, inner)+" ║")
	}
	return append(rows, "╚"+strings.Repeat("═", max(w-2, 0))+"╝")
}

// renderBody is today's screen body, shared by all five views until their
// own issues land. It may return more rows than bodyH; Render cuts them.
func renderBody(m Model, bodyH int) []string {
	if m.view == 4 {
		return renderTimeline(m, bodyH)
	}
	w, s := m.width, m.snap
	var lines []string
	add := func(l string) { lines = append(lines, Trunc(l, w)) }
	section := func(t string) { lines = append(lines, headStyle.Render(Trunc(t, w))) }

	if m.LogPath != "" {
		add(dimStyle.Render("logs: " + Clean(m.LogPath)))
	}

	section("Needs you")
	need := 0
	for _, p := range s.Pause {
		need++
		add(warnStyle.Render("paused") + fmt.Sprintf(" %s: %s %s", Clean(p.Loop), Clean(string(p.Reason)), Clean(p.Err)))
	}
	for _, c := range s.Spend.CappedNow {
		need++
		add(warnStyle.Render("capped") + fmt.Sprintf(" %v", c))
	}
	for _, b := range s.Limits.Blocks {
		need++
		fam := Clean(b.Family)
		if fam == "" {
			fam = "unknown"
		}
		add(warnStyle.Render("limit") + fmt.Sprintf(" %s until %s", fam, tz().Short(b.Until)))
	}
	for _, e := range s.Errors {
		need++
		add(warnStyle.Render("error") + " " + Clean(e))
	}
	if need == 0 {
		add(dimStyle.Render("nothing"))
	}

	section(fmt.Sprintf("%s (%d jobs)", runningHeading(s.Pool), len(s.Running)))
	for _, r := range s.Running {
		ref := "scan"
		if r.Issue > 0 {
			ref = fmt.Sprintf("#%d", r.Issue)
		}
		if r.PR > 0 {
			ref += fmt.Sprintf(" PR#%d", r.PR)
		}
		t := dur(r.Elapsed) + "/?"
		if r.Timeout > 0 {
			t = dur(r.Elapsed) + "/" + dur(r.Timeout)
		}
		add(fmt.Sprintf("%-6s %s:%s %s %s", ref, Clean(r.Stage), Clean(r.Role), t, usd(r.LiveCostUSD)))
	}

	if len(s.Running) == 0 && s.Idle.Code != "" {
		add(warnStyle.Render("idle") + " " + Clean(s.Idle.Text) + idleTail(s.Idle))
	}
	if len(s.NeedsYou) > 0 {
		section(fmt.Sprintf("Needs you (%d)", len(s.NeedsYou)))
		for i, n := range s.NeedsYou {
			if i == 4 {
				add(dimStyle.Render(fmt.Sprintf("... %d more", len(s.NeedsYou)-i)))
				break
			}
			ref := "host"
			if n.Issue > 0 {
				ref = fmt.Sprintf("#%d", n.Issue)
			}
			add(fmt.Sprintf("%-6s %s: %s", ref, Clean(n.Code), Clean(n.Title+" "+n.Text)) + " -> " + Clean(n.Clear))
		}
	}

	section("Waiting")
	if len(s.Pool.Waiting) == 0 {
		add(dimStyle.Render("nothing"))
	}
	for _, x := range s.Pool.Waiting {
		l := fmt.Sprintf("%s:%s %d %s", Clean(x.Class), Clean(x.Role), x.Count, Clean(x.Reason))
		if x.Oldest > 0 {
			l += " oldest " + dur(x.Oldest)
		}
		add(l)
	}

	section("Limits")
	if len(s.Limits.Windows) == 0 {
		add(dimStyle.Render("no readings"))
	}
	for _, x := range s.Limits.Windows {
		add(fmt.Sprintf("%s %3.0f%% %s resets %s", Clean(x.Window), x.Utilization*100, Clean(x.Status), tz().Short(x.ResetsAt)))
	}

	var tail []string
	if w >= largeWidth && bodyH+3 >= largeHeight {
		tail = append(tail, headStyle.Render("Next tick"))
		paused := map[string]bool{}
		for _, p := range s.Pause {
			paused[p.Loop] = true
		}
		for _, t := range s.Ticks {
			l := fmt.Sprintf("%-10s ticks %d next %s", Clean(t.Loop), t.Count, countdown(t, t.Active, paused[t.Loop], s.TakenAt))
			if t.Err != "" {
				l += " err: " + Clean(t.Err)
			}
			tail = append(tail, Trunc(l, w))
		}
		tail = append(tail, headStyle.Render("Recent events"))
		ev := s.Events
		if len(ev) > 8 {
			ev = ev[len(ev)-8:]
		}
		for _, e := range ev {
			tail = append(tail, Trunc(fmt.Sprintf("%s %s %s %s", tz().ShortSec(e.Time), e.Level, Clean(e.Msg), Clean(e.Attrs)), w))
		}
	}

	if w >= largeWidth && bodyH+3 >= largeHeight {
		blocked := 0
		for _, o := range s.Open {
			if o.Block != nil {
				blocked++
			}
		}
		head := fmt.Sprintf("Open issues (%d, %d blocked", len(s.Open), blocked)
		tail = append(tail, headStyle.Render(head+")"))
		shown := 0
		for _, o := range s.Open {
			if o.Block == nil || shown == 6 {
				continue
			}
			shown++
			tail = append(tail, Trunc(fmt.Sprintf("#%-5d %s: %s -> %s", o.Number, Clean(o.Block.Code), Clean(o.Title), Clean(o.Block.Clear)), w))
		}
	}

	room := bodyH - len(lines) - len(tail) - 1 // issues heading
	if room < 1 {
		room = 1
	}
	pages := (len(s.Issues) + room - 1) / room
	if pages < 1 {
		pages = 1
	}
	page := m.selected / room
	title := "Issues"
	if pages > 1 {
		title = fmt.Sprintf("Issues (page %d/%d)", page+1, pages)
	}
	section(title)
	if len(s.Issues) == 0 {
		lines = append(lines, dimStyle.Render("none today"))
	}
	for i := page * room; i < len(s.Issues) && i < (page+1)*room; i++ {
		x := s.Issues[i]
		l := Trunc(fmt.Sprintf("#%-5d %s  jobs %d  %s", x.Issue, Clean(x.State), x.Jobs, usd(x.CostUSD)), w)
		if i == m.selected {
			l = selStyle.Render(l)
		}
		lines = append(lines, l)
	}
	lines = append(lines, tail...)

	if p := m.confirmHold; p != nil {
		lines = []string{holdPromptLine(m, p, w)}
	}
	if q := m.confirmApprove; q != nil {
		lines = []string{
			titleStyle.Render("Approve issue #" + fmt.Sprint(q.Issue)),
			Trunc("title: "+Clean(q.Title), w),
			Trunc("worker: "+Clean(q.Role), w),
			Trunc("plan: "+Clean(q.PlanURL), w),
			"",
			warnStyle.Render(m.yn("Approve? [y/N]")),
		}
	}
	return lines
}

// idleTail adds the times that go with an idle reason.
func idleTail(i snapshot.Idle) string {
	if i.Code != snapshot.IdleNothing {
		return ""
	}
	var parts []string
	if !i.NextScan.IsZero() {
		parts = append(parts, "next scan "+tz().Short(i.NextScan))
	}
	if !i.NextTriage.IsZero() {
		parts = append(parts, "next triage "+tz().Short(i.NextTriage))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

// countdown renders when a loop next ticks. now is the snapshot time, so the
// output is stable.
func countdown(t snapshot.TickView, running, paused bool, now time.Time) string {
	switch {
	case running && t.Overrun > 0:
		return "overrun " + t.Overrun.String()
	case running:
		return "running"
	case paused:
		return "paused"
	case t.NextAt.IsZero() || !t.NextAt.After(now):
		return "now"
	}
	d := t.NextAt.Sub(now).Round(time.Second)
	if t.Backoff {
		return fmt.Sprintf("backoff %dm", int(d.Round(time.Minute)/time.Minute))
	}
	return fmt.Sprintf("in %d:%02d", int(d/time.Minute), int(d%time.Minute/time.Second))
}

// holdPromptLine is the styled hold/release confirmation, cut to w cells.
func holdPromptLine(m Model, p *holdPrompt, w int) string {
	// long is the full wording; short drops the explanation so [y/N] stays
	// visible on a narrow terminal.
	long := fmt.Sprintf("#%d needs a person? Adds ard:needs-human; ard stops working on it until you clear it. [y/N]", p.Issue)
	short := fmt.Sprintf("#%d needs a person? Adds ard:needs-human. [y/N]", p.Issue)
	switch {
	case p.Label == labels.ExecutorFailed:
		long = fmt.Sprintf("Retry #%d? ard clears executor-failed and the next worker tick picks it up. [y/N]", p.Issue)
		short = fmt.Sprintf("Retry #%d? [y/N]", p.Issue)
	case p.Label == labels.Hold && p.Release:
		long = fmt.Sprintf("Release hold on #%d? [y/N]", p.Issue)
		short = long
	case p.Label == labels.Hold:
		long = fmt.Sprintf("Hold #%d? Adds ard:hold; ard starts no new work, a running job finishes first. [y/N]", p.Issue)
		short = fmt.Sprintf("Hold #%d? Adds ard:hold. [y/N]", p.Issue)
	case p.Release:
		long = fmt.Sprintf("Clear needs-human on #%d (and its open ard PR)? ard can pick it up again. [y/N]", p.Issue)
		short = fmt.Sprintf("Clear needs-human on #%d? [y/N]", p.Issue)
	}
	text := long
	if ansi.StringWidth(text) > w {
		text = short
	}
	return warnStyle.Render(Trunc(m.yn(text), w))
}
