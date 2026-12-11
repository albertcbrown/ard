package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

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

// frameTop is the two header rows shared by every view.
func frameTop(m Model, w int) []string {
	s := m.snap
	brand, ver := brandRows(m, w)
	v := m.view
	if v < 1 || v > 5 {
		v = 3
	}
	name := viewNames[v-1]
	if v == 2 {
		name += " · " + m.filter.String()
	}
	mk := func(name string) string {
		l := fmt.Sprintf("%s  %s  [%d %s]", titleStyle.Render("ard serve"), Clean(m.Repo), v, name)
		if s.Config.HostUntrusted {
			l += "  " + dimStyle.Render("host") // a standing setting, not a task; never blinks
		}
		return l
	}
	l1 := mk(name)
	if v == 2 && (m.search != "" || m.searching) {
		full := mk(name + fmt.Sprintf(" · /%s %d", Clean(m.search), cardTotal(m.stageCols())))
		if ansi.StringWidth(full)+ansi.StringWidth(brand)+2 <= w {
			l1 = full // the search part is cut first when the row is too narrow
		}
	}
	today := fmt.Sprintf("today $%.2f", s.Spend.RepoUSD)
	if s.Spend.RepoCap > 0 {
		today += fmt.Sprintf("/$%.2f", s.Spend.RepoCap)
	}
	l2 := fmt.Sprintf("%s  %s  %s", healthWord(s), s.TakenAt.UTC().Format("2006-01-02 15:04:05Z"), today)
	var lim []string
	for _, x := range s.Limits.Windows {
		lim = append(lim, fmt.Sprintf("%s %.0f%%", Clean(x.Window), x.Utilization*100))
	}
	if len(lim) > 0 {
		l2 += "  limits " + strings.Join(lim, " ")
	}
	return []string{joinEnds(l1, brand, w), joinEnds(l2, ver, w)}
}

const defaultFooter = "1-5 views  tab  ? help  c config  j/k select  o open  a approve  p pause  +/- slots  r redraw  q quit"

func (m Model) footer() string {
	if m.scPage {
		footer := "esc back  ↑/↓ run  enter log  ? help  q quit"
		if m.scLog {
			footer = "esc back  pgup/pgdn scroll  ? help  q quit"
		}
		if m.confirmQuit {
			footer = "quit? y/n"
		}
		return footer
	}
	if m.jobPage {
		footer := "esc back  ↑/↓ file  enter view  ? help  q quit"
		if m.jobView {
			footer = "esc back  pgup/pgdn scroll  ? help  q quit"
		}
		if m.confirmQuit {
			footer = "quit? y/n"
		}
		return footer
	}
	if m.detail {
		footer := "esc back  ↑/↓ job  pgup/pgdn text  j/k blocked  o open  c config  ? help  q quit"
		if m.hold != nil {
			footer = "esc back  ↑/↓ job  pgup/pgdn text  j/k blocked  o open  h needs-human  H hold  c config  ? help  q quit"
		}
		if m.confirmHold != nil {
			footer = "y confirm  any other key cancels"
		}
		if m.confirmQuit {
			footer = "quit? y/n"
		}
		return footer
	}
	footer := defaultFooter
	if m.view == 2 {
		footer = strings.Replace(footer, "o open", "f/F filter  / search  o open", 1)
		if m.searching {
			footer = "type to search  enter keep  esc clear  backspace delete"
		}
	}
	if m.hold != nil && !m.searching {
		footer = strings.Replace(footer, "a approve", "a approve  h needs-human  H hold", 1)
	}
	if m.view == 1 {
		open := "enter open"
		if m.focus == boxLimits {
			open = "enter: nothing here"
		}
		if m.focus == boxTick {
			open = "enter: nothing here"
			scanner := false
			if items := tickItems(m.snap); len(items) > 0 {
				scanner = items[m.boxSelClamped(boxTick)].Scanner
			}
			switch {
			case scanner && m.scanners != nil && m.runNow != nil:
				open = "enter open  n run now"
			case scanner && m.scanners != nil:
				open = "enter open"
			case m.runNow != nil:
				open = "n run now"
			}
		}
		footer = strings.Replace(footer, "j/k select", "left/right box  j/k select  "+open, 1)
	}
	if m.view == 3 {
		footer = "1-5 views  tab  ? help  c config  j/k move  enter detail  [ ] tabs  o open  a approve  p pause  r redraw  q quit"
		if m.hold != nil {
			footer = strings.Replace(footer, "a approve", "a approve  h needs-human  H hold", 1)
		}
	}
	if m.toast != "" {
		footer = Clean(m.toast)
	}
	if m.status != "" {
		footer = m.status
	}
	if m.confirmUnpause {
		footer = "unpause? y/enter"
	}
	if m.confirmQuit {
		footer = "quit? y/n"
	}
	if m.view == 2 && strings.HasPrefix(footer, "1-5 views  tab  ? help  c config  j/k select") {
		footer = "1-5 views  tab  ? help  c config  ←/→ stage  j/k card  enter detail  a approve  o open  p pause  r redraw  q quit"
		if m.hold != nil {
			footer = strings.Replace(footer, "a approve", "a approve  h needs-human  H hold", 1)
		}
	}
	if m.confirmHold != nil {
		footer = "y confirm  any other key cancels"
	}
	if m.confirmRunNow != nil {
		footer = "y run now  any other key cancels"
	}
	if m.confirmApprove != nil {
		footer = "y approve  any other key cancels"
	}
	return Clean(footer)
}

// Render draws the model into exactly height rows, each exactly width cells
// wide, joined by \n. It is pure: the clock comes from the snapshot. It
// draws nothing before the first WindowSizeMsg. Every string that came from
// outside the process goes through Clean or Trunc, and fit is the last step.
func Render(m Model) string {
	w, h := m.width, m.height
	if !m.sized || w <= 0 || h <= 0 {
		return ""
	}
	var rows []string
	switch {
	case w < minWidth || h < minHeight:
		rows = []string{"terminal too small"}
	case m.cfgScreen:
		rows = renderConfig(m)
	case m.help:
		rows = renderHelp(m)
	case m.scPage:
		bodyH := h - 3
		rows = renderScannerPage(m, bodyH)
		if len(rows) > bodyH+2 {
			rows = rows[:bodyH+2]
		}
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
	case m.jobPage:
		bodyH := h - 3
		rows = renderJobPage(m, bodyH)
		if len(rows) > bodyH+2 {
			rows = rows[:bodyH+2]
		}
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, dimStyle.Render(m.footer()))
	case m.detail:
		bodyH := h - 3
		rows = renderDetail(m, bodyH)
		if p := m.confirmHold; p != nil && len(rows) > 0 {
			rows[0] = holdPromptLine(p, w)
		}
		if len(rows) > bodyH+2 {
			rows = rows[:bodyH+2]
		}
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, dimStyle.Render(m.footer()))
	default:
		rows = frameTop(m, w)
		bodyH := h - 3
		var body []string
		if m.view == 1 && m.confirmApprove == nil && m.confirmHold == nil {
			body = renderDashboard(m, bodyH)
		} else if m.view == 2 && m.confirmApprove == nil && m.confirmHold == nil {
			body = renderStages(m, bodyH)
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
		if p := m.confirmRunNow; p != nil && len(body) > 0 {
			body[0] = runNowPromptLine(p, w)
		}
		rows = append(rows, body...)
		for len(rows) < h-1 {
			rows = append(rows, "")
		}
		rows = append(rows, dimStyle.Render(m.footer()))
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

var helpText = []string{
	"Keys act on the selected issue. Anything that changes GitHub asks first.",
	"",
	"Navigate",
	"  j/k  down/up      move selection (1: box; 5: Do next)",
	"  enter             open the issue detail (view 1: the focused box's pick; 5: expand)",
	"  [ / ]             view 3: previous / next detail tab (Why, Plan, Jobs, Log, Labels)",
	"  esc               close help; back to the list; collapse the card (detail: up/down job, enter job page, pgup/pgdn text)",
	"  scanner page      view 1 Next tick: enter on a scanner row; up/down run, enter its log (finished: redacted copy only)",
	"  job page          up/down file, enter view the file (read-only), esc back; the log is the committed redacted copy only",
	"",
	"View 2 (Pods): filter and search",
	"  f / F             next / previous filter: ard, workable, open, all (the header shows it)",
	"                    ard: open issues with an ard: label; workable: ard can pick these up (labels only, not a promise)",
	"                    open, all: open issues ard has seen (the full list and closed issues come with #745)",
	"  /                 search by number prefix or title as you type; enter keeps it, esc clears it; other keys only type",
	"",
	"Views",
	"  1-5  tab/shift+tab   switch to view 1-5 / next or previous view",
	"",
	"Act on the selected issue",
	"  a                 approve: add ard:approved (asks y/N)",
	"  h                 needs-human: toggle ard:needs-human (asks y/N)",
	"  H                 hold: toggle ard:hold (asks y/N)",
	"  o                 open the issue in the browser",
	"  n                 view 1, Next tick box: wake the selected loop now; on a scanner row, run it now (asks y/N)",
	"",
	"Controller",
	"  c                 config screen: how this serve is set up (j/k scroll; esc/c close)",
	"  p                 pause / unpause (pause file, asks before unpausing)",
	"  + / -             raise / lower max_pods (1..min(2x config,16)); lowering drains, never kills",
	"  r  ctrl+l         wipe and redraw the whole screen",
	"  q                 quit (asks)",
	"  ctrl+c            stop now",
	"",
	"dry-run: the pause file and slot override still apply locally; they are local controls, not GitHub effects.",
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
	text0 := append(append([]string{}, helpText...), "", "Blocking reasons")
	for _, g := range snapshot.Glossary {
		text0 = append(text0, g.Code+": "+g.Text+" -> "+g.Clear)
	}
	rows := []string{top}
	for i := 0; i < h-2; i++ {
		text := ""
		if i < len(text0) {
			text = text0[i]
		}
		inner := w - 4
		switch {
		case i == 0:
			text = joinEnds(text, brand, inner)
		case i == 1:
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
		add(warnStyle.Render("limit") + fmt.Sprintf(" %s until %s", fam, b.Until.UTC().Format("15:04Z")))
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
		add(fmt.Sprintf("%s %3.0f%% %s resets %s", Clean(x.Window), x.Utilization*100, Clean(x.Status), x.ResetsAt.UTC().Format("15:04Z")))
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
			tail = append(tail, Trunc(fmt.Sprintf("%s %s %s %s", e.Time.UTC().Format("15:04:05"), e.Level, Clean(e.Msg), Clean(e.Attrs)), w))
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
		if !s.OpenAsOf.IsZero() {
			head += ", as of " + s.OpenAsOf.UTC().Format("15:04:05Z")
		}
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
		lines = []string{holdPromptLine(p, w)}
	}
	if q := m.confirmApprove; q != nil {
		lines = []string{
			titleStyle.Render("Approve issue #" + fmt.Sprint(q.Issue)),
			Trunc("title: "+Clean(q.Title), w),
			Trunc("worker: "+Clean(q.Role), w),
			Trunc("plan: "+Clean(q.PlanURL), w),
			"",
			warnStyle.Render("Approve? [y/N]"),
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
		parts = append(parts, "next scan "+i.NextScan.UTC().Format("15:04Z"))
	}
	if !i.NextTriage.IsZero() {
		parts = append(parts, "next triage "+i.NextTriage.UTC().Format("15:04Z"))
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
func holdPromptLine(p *holdPrompt, w int) string {
	text := fmt.Sprintf("Hold #%d (add ard:needs-human)? [y/N]", p.Issue)
	if p.Release {
		text = fmt.Sprintf("Release #%d (remove ard:needs-human from the issue and its PR)? [y/N]", p.Issue)
	}
	if p.Label == labels.Hold {
		text = fmt.Sprintf("Hold #%d (add ard:hold; ard stops working on it)? [y/N]", p.Issue)
		if p.Release {
			text = fmt.Sprintf("Release hold on #%d (remove ard:hold)? [y/N]", p.Issue)
		}
	}
	return warnStyle.Render(Trunc(text, w))
}
