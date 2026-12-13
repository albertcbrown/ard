package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// Calm view (view 5) breakpoints.
const (
	calmWide   = 140
	calmMedium = 100
)

// asciiGlyphs maps the ambiguous-width glyphs the calm view draws to ASCII.
var asciiGlyphs = strings.NewReplacer(
	"●", "*", "○", "o", "╭", "+", "╮", "+", "╰", "+", "╯", "+",
	"│", "|", "─", "-", "▲", "^", "→", ">", "·", ".",
)

// calmMark is the status mark of a needs item: colour plus a character.
func calmMark(code string) string {
	switch code {
	case "approval", "needs-approval":
		return yellowStyle.Render("?")
	}
	return redStyle.Render("!")
}

func calmRef(n int) string {
	if n <= 0 {
		return "host"
	}
	return fmt.Sprintf("#%d", n)
}

// calmItems are the items the view walks with j/k. The snapshot's NeedsYou
// is ordered by code, not age, so the oldest block is taken to be the lowest
// issue number (an issue's number grows with its age); standing warnings
// (issue 0) come last.
func calmItems(s snapshot.Snapshot) []snapshot.NeedsItem {
	items := append([]snapshot.NeedsItem(nil), s.NeedsYou...)
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i].Issue, items[j].Issue
		if (a == 0) != (b == 0) {
			return b == 0
		}
		return a < b
	})
	return items
}

// oldestBlock returns the first calm item.
func oldestBlock(s snapshot.Snapshot) (snapshot.NeedsItem, bool) {
	it := calmItems(s)
	if len(it) == 0 {
		return snapshot.NeedsItem{}, false
	}
	return it[0], true
}

// calmStatus is the status sentence: heading, reason and timers.
func calmStatus(s snapshot.Snapshot) (head, why, timers string) {
	if len(s.Running) > 0 {
		head = greenStyle.Render("●") + fmt.Sprintf(" ard is working on %d job(s)", len(s.Running))
	} else {
		head = "○ ard is idle"
	}
	why = Clean(s.Idle.Text)
	if len(s.Running) > 0 && why == "" {
		why = "Jobs are running; nothing else needs you right now."
	}
	if why == "" && len(s.NeedsYou) == 0 {
		why = "Nothing needs you."
	}
	var parts []string
	paused := map[string]bool{}
	for _, p := range s.Pause {
		paused[p.Loop] = true
	}
	for _, t := range s.Ticks {
		parts = append(parts, Clean(t.Loop)+" "+countdown(t, t.Active, paused[t.Loop], s.TakenAt))
	}
	timers = strings.Join(parts, " · ")
	return head, why, timers
}

// calmSelected clamps the selection to the items.
func (m Model) calmSelected(n int) int {
	if m.calmSel < 0 || n == 0 {
		return 0
	}
	if m.calmSel >= n {
		return n - 1
	}
	return m.calmSel
}

// calmCard draws the bordered Do next card, w cells wide.
func calmCard(m Model, it snapshot.NeedsItem, w int, compact bool) []string {
	in := w - 4
	if in < 1 {
		in = 1
	}
	title := "─ Do next "
	top := "╭" + title + strings.Repeat("─", max(w-2-ansi.StringWidth(title), 0)) + "╮"
	row := func(s string) string { return "│ " + fit(s, in) + " │" }
	rows := []string{top}
	head := calmMark(it.Code) + " " + calmRef(it.Issue)
	if t := Clean(it.Title); t != "" {
		head += "  " + t
	}
	rows = append(rows, row(head))
	kc := func(name string) string { return m.keyLabel(keymap.ScreenCalm, name) }
	hint := kc("open") + ": full reason   " + kc("open_browser") + ": open"
	if it.Code == "approval" || it.Code == "needs-approval" {
		hint += "   " + kc("approve") + ": approve"
	}
	switch {
	case m.calmOpen:
		for _, l := range strings.Split(ansi.Wrap(Clean(it.Text), in-2, ""), "\n") {
			rows = append(rows, row("  "+l))
		}
		for _, l := range strings.Split(ansi.Wrap("→ "+Clean(it.Clear), in-2, ""), "\n") {
			rows = append(rows, row("  "+l))
		}
		if o := openIssue(m.snap, it.Issue); o != nil && o.Closeout.JobID != "" {
			c := o.Closeout
			rows = append(rows, row(fmt.Sprintf("  last close-out: %s %s %s", Clean(c.Phase), Clean(c.Status), Clean(c.Reason))))
		}
		hint = kc("back") + ": collapse   " + kc("open_browser") + ": open"
	case compact:
		rows = append(rows, row("  → "+Clean(it.Clear)))
	default:
		rows = append(rows, row("  "+Clean(it.Text)), row("  → "+Clean(it.Clear)))
	}
	rows = append(rows, row("    "+hint))
	return append(rows, "╰"+strings.Repeat("─", max(w-2, 0))+"╯")
}

func openIssue(s snapshot.Snapshot, n int) *snapshot.OpenIssue {
	for i := range s.Open {
		if s.Open[i].Number == n {
			return &s.Open[i]
		}
	}
	return nil
}

// calmOthers are the "waiting on others" rows.
func calmOthers(s snapshot.Snapshot, now time.Time) []string {
	var out []string
	for _, h := range s.PRHolds {
		out = append(out, blueStyle.Render("~")+fmt.Sprintf(" PR #%d  %s: %s", h.PR, Clean(h.Loop), Clean(h.Reason)))
	}
	for _, q := range s.Queued {
		l := blueStyle.Render("~") + fmt.Sprintf(" %s:%s  %d waiting for a slot", Clean(q.Class), Clean(q.Role), q.Count)
		if q.ETA.Known {
			l += "  ETA " + etaRemaining(q.ETA, now)
		}
		out = append(out, l)
	}
	for _, p := range s.Paused {
		what := Clean(p.Kind)
		if p.Family != "" {
			what += " " + Clean(p.Family)
		}
		if p.Role != "" {
			what += " " + Clean(p.Role)
		}
		out = append(out, blueStyle.Render("~")+" "+what+"  resumes "+tz().Short(p.At))
	}
	return out
}

func calmSlots(p snapshot.PoolView) string {
	n := min(max(p.Max, 0), 16)
	var b []string
	for i := 0; i < n; i++ {
		if i < p.Used {
			b = append(b, greenStyle.Render("●"))
		} else {
			b = append(b, "○")
		}
	}
	return strings.Join(b, " ")
}

func calmCost(s snapshot.Snapshot) string {
	c := fmt.Sprintf("$%.2f", s.Spend.Session.USD)
	if !s.Spend.Session.Any {
		c = "-"
	}
	if s.Spend.Session.Unpriced > 0 {
		c += fmt.Sprintf(" (%d unpriced)", s.Spend.Session.Unpriced)
	}
	return c
}

// calmSideBySide joins two columns; the left is padded to lw cells.
func calmSideBySide(l, r []string, lw int) []string {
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
		out[i] = fit(a, lw-2) + "  " + b
	}
	return out
}

// renderCalm is view 5. It is pure and reads only m.snap.
func renderCalm(m Model, w, bodyH int) []string {
	s := m.snap
	items := calmItems(s)
	sel := m.calmSelected(len(items))
	head, why, timers := calmStatus(s)
	var rows []string
	add := func(l ...string) { rows = append(rows, l...) }
	narrow := w < calmMedium
	indent := 2
	switch {
	case w >= calmWide:
		indent = 30
	case narrow:
		indent = 1
	}
	pad := strings.Repeat(" ", indent)
	body := func(ls []string) []string {
		out := make([]string, len(ls))
		for i, l := range ls {
			out[i] = pad + l
		}
		return out
	}
	cardW := w - 2*indent
	section := func(t string) { add(pad + headStyle.Render(t)) }

	// Status sentence.
	add("")
	add(pad + head)
	if narrow {
		add(pad + "   " + dimStyle.Render(Trunc(fmt.Sprintf("%d wait on you · %s", len(items), timers), w-indent-3)))
	} else {
		add(pad + "   " + why)
		add(pad + "   " + dimStyle.Render(timers))
	}
	add("")

	// Do next card.
	var rest []snapshot.NeedsItem
	if len(items) > 0 {
		add(body(calmCard(m, items[sel], cardW, narrow))...)
		for i, it := range items {
			if i != sel {
				rest = append(rest, it)
			}
		}
		add("")
	}

	// Waiting on you.
	var you []string
	if narrow {
		groups := map[string][]snapshot.NeedsItem{}
		var order []string
		for _, it := range rest {
			if _, ok := groups[it.Code]; !ok {
				order = append(order, it.Code)
			}
			groups[it.Code] = append(groups[it.Code], it)
		}
		for _, c := range order {
			g := groups[c]
			var refs []string
			for _, it := range g {
				refs = append(refs, calmRef(it.Issue))
			}
			you = append(you, calmMark(c)+" "+strings.Join(refs, " ")+"  "+Clean(g[0].Text))
		}
	} else {
		for _, it := range rest {
			you = append(you, fmt.Sprintf("%s %-6s %s   → %s", calmMark(it.Code), calmRef(it.Issue), Trunc(it.Title+": "+it.Text, 60), Clean(it.Clear)))
		}
	}
	others := calmOthers(s, m.clock())
	switch {
	case w >= calmMedium && w < calmWide && (len(you) > 0 || len(others) > 0):
		lw := (w - 2*indent) / 2
		l := append([]string{headStyle.Render("Also waiting on you")}, you...)
		r := append([]string{headStyle.Render("Waiting on others")}, others...)
		add(body(calmSideBySide(l, r, lw))...)
		add("")
	case narrow:
		add(body(append(you, others...))...)
		if len(you)+len(others) > 0 {
			add("")
		}
	default:
		if len(you) > 0 {
			section("Also waiting on you")
			add(body(you)...)
			add("")
		}
		if len(others) > 0 {
			section("Waiting on others")
			add(body(others)...)
			add("")
		}
	}

	// Running.
	run := runningHeading(s.Pool) + "   " + calmSlots(s.Pool)
	add(pad + run)
	if narrow {
		if len(s.Running) == 0 {
			add(pad + dimStyle.Render("nothing running"))
		}
	} else if len(s.Running) == 0 {
		add(pad + "  " + dimStyle.Render("nothing running, nothing queued, nothing paused"))
	}
	for _, r := range s.Running {
		ref := "scan"
		if r.Issue > 0 {
			ref = fmt.Sprintf("#%d", r.Issue)
		}
		add(pad + "  " + greenStyle.Render("●") + fmt.Sprintf(" %s %s:%s %s", ref, Clean(r.Stage), Clean(r.Role), dur(r.Elapsed)))
	}
	add("")

	// Ticks and cost: one line each.
	if narrow {
		add(pad + "next: " + timers)
		add(pad + "session " + calmCost(s))
	} else {
		section("Next ticks")
		add(pad + "  " + timers)
		section("This session")
		add(pad + "  " + calmCost(s))
	}
	if !narrow {
		add("")
		add(pad + dimStyle.Render("Quiet: the full detail is in the other views (1-4)."))
	}
	if asciiOn(m) {
		for i, r := range rows {
			rows[i] = asciiGlyphs.Replace(r)
		}
	}
	return rows
}

func asciiOn(m Model) bool { return m.ascii }

// calmFooter is the footer of view 5: its top keys and "? all keys", at most
// 5 keys and 80 cells.
func (m Model) calmFooter() string {
	kl := func(name string) string { return m.keyLabel(keymap.ScreenCalm, name) }
	parts := []string{kl("move_down") + "/" + kl("move_up") + " select", kl("open") + " details", kl("open_browser") + " open"}
	if m.hold != nil {
		parts = append(parts, kl("needs_human")+" human", kl("hold")+" hold")
	}
	if m.approve != nil {
		parts = append(parts, kl("approve")+" approve")
	}
	if len(parts) < 5 {
		parts = append(parts, kl("pause")+" pause")
	}
	parts = parts[:min(len(parts), 5)]
	return strings.Join(append(parts, kl("help")+" all keys"), "  ")
}
