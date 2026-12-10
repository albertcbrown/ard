package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/albertcbrown/ard/internal/controller"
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

// Render draws the model into a string of height lines, each at most width
// cells wide. It is pure: the clock comes from the snapshot. Every string that
// came from outside the process goes through Clean or Trunc.
func Render(m Model) string {
	w, h := m.width, m.height
	if w < minWidth || h < minHeight {
		return "terminal too small"
	}
	s := m.snap
	var lines []string
	add := func(l string) { lines = append(lines, Trunc(l, w)) }
	section := func(t string) { lines = append(lines, headStyle.Render(Trunc(t, w))) }

	add(titleStyle.Render("ard serve") + "  " + Clean(m.Repo))
	hdr := fmt.Sprintf("%s  pool %d/%d  spend $%.2f", s.TakenAt.UTC().Format("2006-01-02 15:04:05Z"), s.Pool.Used, s.Pool.Max, s.Spend.RepoUSD)
	if s.Pool.Override {
		hdr = strings.Replace(hdr, fmt.Sprintf("pool %d/%d", s.Pool.Used, s.Pool.Max), fmt.Sprintf("pool %d/%d max_pods %d (config %d)", s.Pool.Used, s.Pool.Max, s.Pool.Max, s.Pool.ConfigMax), 1)
	}
	if s.Pool.Used > s.Pool.Max {
		hdr += "  draining"
	}
	for _, p := range s.Pause {
		if p.Reason == controller.ReasonPauseFile {
			hdr += "  PAUSED (file)"
			break
		}
	}
	if s.Spend.RepoCap > 0 {
		hdr += fmt.Sprintf(" of $%.2f", s.Spend.RepoCap)
	}
	add(hdr)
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

	section(fmt.Sprintf("Running (%d)", len(s.Running)))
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
	if w >= largeWidth && h >= largeHeight {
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

	if w >= largeWidth && h >= largeHeight {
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

	if m.help {
		lines = append(lines, headStyle.Render("Help"),
			"?  toggle help", "j/k, arrows  select issue", "o  open selected issue in the browser", "a  approve the selected issue (asks first)", "p  pause (pause file) / unpause (asks first)", "+ / -  raise / lower max_pods (1..min(2x config,16)); lowering drains, never kills",
			"dry-run: the pause file and slot override still apply locally; they are local controls, not GitHub effects",
			"q  quit (asks first)", "ctrl+c  stop now", headStyle.Render("Blocking reasons"))
		for _, g := range snapshot.Glossary {
			lines = append(lines, Trunc(g.Code+": "+g.Text+" -> "+g.Clear, w))
		}
	}

	room := h - len(lines) - len(tail) - 2 // issues heading and footer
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

	footer := "? help  j/k select  o open  a approve  p pause  +/- slots  q quit"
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
	if q := m.confirmApprove; q != nil {
		lines = []string{
			titleStyle.Render("Approve issue #" + fmt.Sprint(q.Issue)),
			Trunc("title: "+Clean(q.Title), w),
			Trunc("worker: "+Clean(q.Role), w),
			Trunc("plan: "+Clean(q.PlanURL), w),
			"",
			warnStyle.Render("Approve? [y/N]"),
		}
		footer = "y approve  any other key cancels"
	}
	if len(lines) > h-1 {
		lines = lines[:h-1]
	}
	for len(lines) < h-1 {
		lines = append(lines, "")
	}
	lines = append(lines, dimStyle.Render(Trunc(footer, w)))
	return strings.Join(lines, "\n")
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
