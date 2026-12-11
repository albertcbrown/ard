package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// Stage columns of view 2 (Issues).
const (
	stIntake = iota
	stYou
	stWork
	stReview
	stMerge
	stDone
	stageCount
)

var stageNames = [stageCount]string{"Intake · triage", "Waiting on you", "Work", "Review", "Merge · CI", "Done · today"}
var stageShort = [stageCount]string{"Triage", "You", "Work", "Review", "Merge·CI", "Done"}

// Marks: ! blocked, ? needs approval, ~ waiting, ● running, + done.
type stageCard struct {
	Issue, PR int
	Mark      rune // '!', '?', '~', '●', '+'
	State     string
	Title     string
	Role      string
	Elapsed   time.Duration
	ETA       string // "" when none
	Cost      *float64
	Progress  float64 // 0..1, negative when unknown or not running
	Why       string  // shown by enter
}

type stageCol struct {
	Name      string
	Countdown string
	Cards     []stageCard
}

var stageMarkStyle = map[rune]lipgloss.Style{
	'!': lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
	'?': lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
	'~': lipgloss.NewStyle().Foreground(lipgloss.Color("4")),
	'●': lipgloss.NewStyle().Foreground(lipgloss.Color("2")),
	'+': dimStyle,
}

func stageOf(stage string) int {
	switch {
	case strings.Contains(stage, "triage"), strings.Contains(stage, "scan"):
		return stIntake
	case strings.Contains(stage, "review"):
		return stReview
	case strings.Contains(stage, "merge"):
		return stMerge
	}
	return stWork
}

func etaAt(e snapshot.ETA, ok bool, now time.Time) string {
	if !ok || !e.Known {
		return "ETA ?"
	}
	return "ETA " + etaRemaining(e, now)
}

// buildStages sorts the snapshot into the six stage columns.
func buildStages(s snapshot.Snapshot, now time.Time) [stageCount]stageCol {
	var cols [stageCount]stageCol
	for i := range cols {
		cols[i].Name = stageNames[i]
		cols[i].Countdown = "-"
	}
	paused := map[string]bool{}
	for _, p := range s.Pause {
		paused[p.Loop] = true
	}
	cd := map[string]string{}
	for _, t := range s.Ticks {
		cd[t.Loop] = countdown(t, t.Active, paused[t.Loop], s.TakenAt)
	}
	pick := func(label string, loops ...string) string {
		var parts []string
		for _, l := range loops {
			if c, ok := cd[l]; ok {
				parts = append(parts, l+" "+c)
			}
		}
		if len(parts) == 0 {
			return "-"
		}
		return strings.Join(parts, " · ")
	}
	cols[stIntake].Countdown = pick("", "triage", "scanners")
	cols[stWork].Countdown = pick("", "workers")
	cols[stReview].Countdown = pick("", "reviewers")
	cols[stMerge].Countdown = pick("", "merger")
	cols[stDone].Countdown = pick("", "costs")
	cols[stYou].Countdown = "a approve · enter open"

	titles := map[int]string{}
	for _, o := range s.Open {
		titles[o.Number] = o.Title
	}

	for _, r := range s.Running {
		c := stageCard{Issue: r.Issue, PR: r.PR, Mark: '●', State: "running", Title: r.Title, Role: r.Stage + ":" + r.Role,
			Elapsed: r.Elapsed, Cost: r.LiveCostUSD, Progress: -1, ETA: etaAt(r.ETA, r.MedianOK, now)}
		if c.Title == "" {
			c.Title = titles[r.Issue]
		}
		if r.MedianOK && r.MedianDur > 0 {
			c.Progress = min(1, float64(r.Elapsed)/float64(r.MedianDur))
		}
		c.Why = "running " + dur(r.Elapsed) + " of timeout " + dur(r.Timeout)
		i := stageOf(r.Stage)
		cols[i].Cards = append(cols[i].Cards, c)
	}
	for _, q := range s.Queued {
		i := stWork
		if strings.Contains(q.Class, "review") {
			i = stReview
		}
		cols[i].Cards = append(cols[i].Cards, stageCard{Mark: '~', State: fmt.Sprintf("queued x%d", q.Count), Title: q.Class + " waiting for a slot",
			Role: q.Class + ":" + q.Role, ETA: etaAt(q.ETA, q.MedianOK, now), Progress: -1, Why: "ready, waiting for a free slot"})
	}
	inQueue := map[int]bool{}
	for _, q := range s.Queue {
		inQueue[q.Issue] = true
		cols[stYou].Cards = append(cols[stYou].Cards, stageCard{Issue: q.Issue, Mark: '?', State: "not approved", Title: q.Title,
			Role: q.Role, Progress: -1, Why: "plan ready; a approves; plan: " + q.PlanURL})
	}
	for _, n := range s.NeedsYou {
		if n.Code == "approval" && inQueue[n.Issue] {
			continue
		}
		mark := '!'
		if n.Code == "needs-approval" || n.Code == "approval" {
			mark = '?'
		}
		cols[stYou].Cards = append(cols[stYou].Cards, stageCard{Issue: n.Issue, Mark: mark, State: n.Code, Title: n.Title,
			Progress: -1, Why: n.Text + " -> " + n.Clear})
	}
	for _, h := range s.PRHolds {
		state, why := h.Reason, h.Reason
		if h.Block != nil {
			state, why = h.Block.Code, h.Block.Text+" -> "+h.Block.Clear
		}
		cols[stMerge].Cards = append(cols[stMerge].Cards, stageCard{PR: h.PR, Mark: '~', State: state, Title: "held by " + h.Loop,
			Progress: -1, Why: why})
	}
	for _, o := range s.Open {
		if o.Block != nil && !inQueue[o.Number] && o.Block.Code != "not-approved" && o.Block.Code != "awaiting-approval" {
			dup := false
			for _, c := range cols[stYou].Cards {
				dup = dup || c.Issue == o.Number
			}
			if dup {
				continue
			}
			cols[stYou].Cards = append(cols[stYou].Cards, stageCard{Issue: o.Number, Mark: '!', State: o.Block.Code, Title: o.Title,
				Progress: -1, Why: o.Block.Text + " -> " + o.Block.Clear})
		}
	}
	for _, x := range s.Issues {
		if strings.HasSuffix(x.State, " done") {
			cols[stDone].Cards = append(cols[stDone].Cards, stageCard{Issue: x.Issue, Mark: '+', State: "done", Title: titles[x.Issue],
				Role: strings.TrimSuffix(x.State, " done"), Cost: x.CostUSD, Progress: -1, Why: fmt.Sprintf("%d jobs, last %s", x.Jobs, x.State)})
		}
	}
	return cols
}

func (m *Model) clampStage(cols [stageCount]stageCol) {
	m.stage = max(0, min(m.stage, stageCount-1))
	m.card = max(0, min(m.card, len(cols[m.stage].Cards)-1))
}

// selectCardIssue focuses the card of issue n: the current stage is searched
// first, then every stage. When the issue is gone the stage stays and the
// card index is clamped.
func (m *Model) selectCardIssue(n int) {
	cols := buildStages(m.snap, m.clock())
	m.clampStage(cols)
	order := []int{m.stage}
	for st := 0; st < stageCount; st++ {
		if st != m.stage {
			order = append(order, st)
		}
	}
	for _, st := range order {
		for i, c := range cols[st].Cards {
			if n > 0 && c.Issue == n {
				m.stage, m.card, m.cardWhy = st, i, false
				return
			}
		}
	}
	m.cardWhy = false
	m.clampStage(cols)
}

// cardIssue is the issue number of the focused card in view 2, or 0.
func (m Model) cardIssue() int {
	cols := buildStages(m.snap, m.clock())
	st := max(0, min(m.stage, stageCount-1))
	if m.card >= 0 && m.card < len(cols[st].Cards) {
		return cols[st].Cards[m.card].Issue
	}
	return 0
}

// cardPR is the PR number of the focused card in view 2, or 0.
func (m Model) cardPR() int {
	cols := buildStages(m.snap, m.clock())
	st := max(0, min(m.stage, stageCount-1))
	if m.card >= 0 && m.card < len(cols[st].Cards) {
		return cols[st].Cards[m.card].PR
	}
	return 0
}

// stageLoops maps a stage column to the loop that feeds it.
var stageLoops = map[int]string{stIntake: "triage", stWork: "workers", stReview: "reviewers", stMerge: "merger"}

// stageWake wakes the focused column's loop, like n on the Dashboard.
func (m *Model) stageWake() tea.Cmd {
	if m.runNow == nil {
		return nil
	}
	name, ok := stageLoops[max(0, min(m.stage, stageCount-1))]
	if !ok {
		m.setToast("no loop for this column")
		return nil
	}
	return m.runNowCmd("loop", name)
}

// stagesFooter is the footer of view 2: the top keys, cut to fit 80 cells.
func (m Model) stagesFooter() string {
	parts := []string{"←/→ stage", "j/k move"}
	if m.cardIssue() == 0 {
		parts = append(parts, "enter: nothing to open")
	} else {
		parts = append(parts, "enter open")
	}
	if m.hold != nil {
		parts = append(parts, "h human", "H hold")
	}
	if m.approve != nil {
		parts = append(parts, "a approve")
	}
	// #744 adds "f filter" and "/ search" here.
	parts = append(parts, "? all keys")
	return strings.Join(parts, "  ")
}

// stageKey handles the keys of view 2 that differ from the other views. It
// reports whether it took the key.
func (m *Model) stageKey(key string) bool {
	cols := buildStages(m.snap, m.clock())
	switch key {
	case "left":
		m.stage, m.card, m.cardWhy = max(0, m.stage-1), 0, false
	case "right":
		m.stage, m.card, m.cardWhy = min(stageCount-1, m.stage+1), 0, false
	case "j", "down":
		m.card++
	case "k", "up":
		m.card--
	case "enter":
		if n := m.cardIssue(); n > 0 {
			m.openDetail(n)
		}
		return true
	case "w":
		m.cardWhy = !m.cardWhy
	case "a":
		if n := m.cardIssue(); m.approve != nil && n > 0 {
			found := false
			for _, q := range m.snap.Queue {
				if q.Issue == n {
					q := q
					m.confirmApprove = &q
					m.status = ""
					found = true
				}
			}
			if !found {
				m.setToast(fmt.Sprintf("#%d has no plan waiting for approval", n))
			}
		}
		return true
	case "h":
		m.holdKey(m.cardIssue(), labels.NeedsHuman)
		return true
	case "H":
		m.holdKey(m.cardIssue(), labels.Hold)
		return true
	case "t":
		m.retryKey(m.cardIssue())
		return true
	case "o":
		if m.open == nil {
			return true
		}
		if n := m.cardIssue(); n > 0 {
			m.openURL(n, IssueURL(m.Repo, n))
		} else if pr := m.cardPR(); pr > 0 {
			m.openURL(pr, PRURL(m.Repo, pr))
		}
		return true
	default:
		return false
	}
	m.clampStage(cols)
	return true
}

func (m Model) glyphMark(c rune) string {
	g := string(c)
	if c == '●' {
		g = glyph(m.ascii, "●", "*")
	}
	return stageMarkStyle[c].Render(g)
}

func (m Model) bar(p float64, n int) string {
	if n < 1 {
		return ""
	}
	f := int(p*float64(n) + 0.5)
	return strings.Repeat(glyph(m.ascii, "▰", "#"), f) + strings.Repeat(glyph(m.ascii, "▱", "-"), n-f)
}

func cardRef(c stageCard) string {
	switch {
	case c.Issue > 0:
		return "#" + strconv.Itoa(c.Issue)
	case c.PR > 0:
		return "PR#" + strconv.Itoa(c.PR)
	}
	return "host"
}

// cardLines draws one card in inner width w.
func (m Model) cardLines(c stageCard, w int, sel, detail bool) []string {
	pre := "  "
	if sel {
		pre = "> "
	}
	l := []string{pre + m.glyphMark(c.Mark) + " " + Clean(cardRef(c)) + " " + Clean(c.State)}
	if c.Title != "" {
		l = append(l, "  "+Clean(c.Title))
	}
	if c.Role != "" {
		l = append(l, "  "+Clean(c.Role))
	}
	if c.Progress >= 0 {
		l = append(l, "  "+dur(c.Elapsed)+" "+m.bar(c.Progress, max(4, min(10, w-14))))
	}
	var meta []string
	if c.ETA != "" {
		meta = append(meta, c.ETA)
	}
	if c.Cost != nil {
		meta = append(meta, usd(c.Cost))
	}
	if len(meta) > 0 {
		l = append(l, "  "+strings.Join(meta, "  "))
	}
	if sel && detail && c.Why != "" {
		l = append(l, "  why: "+Clean(c.Why))
	}
	return l
}

// boxLines draws a bordered box exactly w x h. The focused box is heavy.
func (m Model) box(title string, lines []string, w, h int, heavy bool) []string {
	if w < 4 || h < 2 {
		return nil
	}
	tl, tr, bl, br, hz, vt := "┌", "┐", "└", "┘", "─", "│"
	switch {
	case m.ascii:
		tl, tr, bl, br, hz, vt = "+", "+", "+", "+", "-", "|"
		if heavy {
			hz, vt = "=", "#"
		}
	case heavy:
		tl, tr, bl, br, hz, vt = "┏", "┓", "┗", "┛", "━", "┃"
	}
	inner := w - 2
	top := tl + hz + " " + Trunc(title, max(0, inner-3)) + " "
	if n := ansi.StringWidth(top); n < w-1 {
		top += strings.Repeat(hz, w-1-n)
	}
	out := []string{fit(top, w-1) + tr}
	for i := 0; i < h-2; i++ {
		s := ""
		if i < len(lines) {
			s = lines[i]
		}
		out = append(out, vt+" "+fit(s, inner-1)+vt)
	}
	return append(out, bl+strings.Repeat(hz, inner)+br)
}

func (m Model) colLines(cols [stageCount]stageCol, i, w int) []string {
	c := cols[i]
	lines := []string{dimStyle.Render(Trunc(c.Countdown, w))}
	if len(c.Cards) == 0 {
		return append(lines, "", dimStyle.Render("nothing"))
	}
	for j, cd := range c.Cards {
		lines = append(lines, m.cardLines(cd, w, i == m.stage && j == m.card, m.cardWhy)...)
		lines = append(lines, "")
	}
	// keep the focused card on screen: skip whole lines from the top of the cards
	return lines
}

func (m Model) colBox(cols [stageCount]stageCol, i, w, h int) []string {
	title := fmt.Sprintf("%s (%d)", stageNames[i], len(cols[i].Cards))
	lines := m.colLines(cols, i, w-2)
	if i == m.stage && h-2 < len(lines) {
		// scroll so the selected card's first line is visible
		first := 0
		for _, l := range lines {
			if strings.HasPrefix(ansi.Strip(l), "> ") {
				break
			}
			first++
		}
		if first < len(lines) && first >= h-2 && h >= 5 {
			lines = append(lines[:1:1], lines[first-(h-4):]...)
		}
	}
	return m.box(title, lines, w, h, i == m.stage)
}

func stageRow(boxes ...[]string) []string {
	var out []string
	for r := 0; len(boxes) > 0 && r < len(boxes[0]); r++ {
		var b strings.Builder
		for _, bx := range boxes {
			b.WriteString(bx[r])
		}
		out = append(out, b.String())
	}
	return out
}

// renderStages draws view 2 (Issues): wide at 140+ columns, two-column stack at 100,
// the stage strip below that.
func renderStages(m Model, bodyH int) []string {
	cols := buildStages(m.snap, m.clock())
	m.clampStage(cols)
	w := m.width
	switch {
	case w >= 140:
		var boxes [][]string
		base, extra := w/stageCount, w%stageCount
		for i := 0; i < stageCount; i++ {
			cw := base
			if i < extra {
				cw++
			}
			boxes = append(boxes, m.colBox(cols, i, cw, bodyH))
		}
		return stageRow(boxes...)
	case w >= 100:
		band := bodyH / 3
		var out []string
		for i := 0; i < stageCount; i += 2 {
			h := band
			if i == 4 {
				h = bodyH - 2*band
			}
			lw := w / 2
			out = append(out, stageRow(m.colBox(cols, i, lw, h), m.colBox(cols, i+1, w-lw, h))...)
		}
		return out
	}
	return m.narrowStages(cols, bodyH)
}

func (m Model) narrowStages(cols [stageCount]stageCol, bodyH int) []string {
	w := m.width
	sep := " " + glyph(m.ascii, "›", ">") + " "
	var strip, under []string
	for i := 0; i < stageCount; i++ {
		s := fmt.Sprintf("%s %d", stageShort[i], len(cols[i].Cards))
		if i == m.stage {
			s = "[ " + s + " ]"
		}
		strip = append(strip, s)
	}
	line := strings.Join(strip, sep)
	under = append(under, " "+Trunc(line, w-1), dimStyle.Render(" ←/→ switch stage"))
	return append(under, m.colBox(cols, m.stage, w, max(bodyH-len(under), 2))...)
}
