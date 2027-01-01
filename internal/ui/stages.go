package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// Stage columns of view 2 (Agents).
const (
	stYou = iota
	stIntake
	stWork
	stReview
	stMerge
	stDone
	stageCount
)

var stageNames = [stageCount]string{"Waiting on you", "Intake", "Work", "Review", "Merge · CI", "Done · 24h"}
var stageShort = [stageCount]string{"You", "Intake", "Work", "Review", "Merge·CI", "24h"}

// Marks: ! blocked, ? needs approval, ~ waiting, ● running, + done.
type stageCard struct {
	Issue, PR int
	Mark      rune // '!', '?', '~', '●', '+'
	State     string
	Title     string
	Worker    string   // the role on the issue now, with its stage only when that is not the column's; "" when unknown
	Cost      *float64 // the issue's total spend, or the running job's live cost
	Why       string   // shown by enter
	Done      bool     // a Done card: shows "-" when there is no PR
	Scanner   string   // the scanner a Scanners card belongs to; "" otherwise
}

type stageCol struct {
	Name      string
	Countdown string
	Cards     []stageCard
	// Intake only: the first Split cards are the Scanners section, the rest
	// the Triage section, each with its own countdown.
	Split           int
	ScanCountdown   string
	TriageCountdown string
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

// isScanStage reports whether a stage name belongs to the Scanners section of
// Intake (every other intake stage is Triage).
func isScanStage(stage string) bool { return strings.Contains(stage, "scan") }

// stageLabel is the stage name a column stands for ("" for columns that hold
// no single stage).
func stageLabel(col int) string {
	switch col {
	case stIntake:
		return "triage"
	case stWork:
		return "worker"
	case stReview:
		return "review"
	case stMerge:
		return "merge"
	}
	return ""
}

// cardRole is the role shown on a card in column col: the bare role when the
// stage is the column's own, else stage:role.
func cardRole(stage, role string, col int) string {
	if stage == "" || role == "" || stage == stageLabel(col) {
		return role
	}
	return stage + ":" + role
}

// ordinal is 1st, 2nd, 3rd, 4th, 11th, 21st.
func ordinal(n int) string {
	suf := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suf = "st"
		case 2:
			suf = "nd"
		case 3:
			suf = "rd"
		}
	}
	return strconv.Itoa(n) + suf
}

// waitedShort is a coarse wait: 45s, 5m, 3h, 2d.
func waitedShort(d time.Duration) string {
	d = max(d, 0)
	switch {
	case d < time.Minute:
		return strconv.Itoa(int(d/time.Second)) + "s"
	case d < time.Hour:
		return strconv.Itoa(int(d/time.Minute)) + "m"
	case d < 24*time.Hour:
		return strconv.Itoa(int(d/time.Hour)) + "h"
	}
	return strconv.Itoa(int(d/(24*time.Hour))) + "d"
}

// queuedStageOf is the column a queued slot card is placed in.
func queuedStageOf(class string) int {
	if strings.Contains(class, "review") {
		return stReview
	}
	return stWork
}

// buildStages sorts the snapshot into the six stage columns.
func buildStages(s snapshot.Snapshot, _ time.Time) [stageCount]stageCol {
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
	cols[stIntake].ScanCountdown = pick("", "scanners")
	cols[stIntake].TriageCountdown = pick("", "triage")
	cols[stWork].Countdown = pick("", "workers")
	cols[stReview].Countdown = pick("", "reviewers")
	cols[stMerge].Countdown = pick("", "merger")
	cols[stDone].Countdown = pick("", "costs")
	cols[stYou].Countdown = "a approve · enter open"

	titles := map[int]string{}
	for _, o := range s.Open {
		titles[o.Number] = o.Title
	}

	// lastRole is the role of each open issue's latest job.
	lastRole := map[int]string{}
	for _, o := range s.Open {
		if n := len(o.Timeline); n > 0 {
			lastRole[o.Number] = o.Timeline[n-1].Role
		}
	}
	costOfIssue := map[int]*float64{}
	for _, x := range s.Issues {
		costOfIssue[x.Issue] = x.CostUSD
	}
	cost := func(issue int, live *float64) *float64 {
		if p := costOfIssue[issue]; p != nil {
			return p
		}
		return live
	}

	var scanCards, triageCards []stageCard
	hasCard := map[int]bool{}
	for _, r := range s.Running {
		c := stageCard{Issue: r.Issue, PR: r.PR, Mark: '●', State: "running", Title: r.Title,
			Cost: cost(r.Issue, r.LiveCostUSD)}
		if c.Title == "" {
			c.Title = titles[r.Issue]
		}
		c.Why = "running " + remaining(r.Elapsed) + " of timeout " + remaining(r.Timeout)
		i := stageOf(r.Stage)
		c.Worker = cardRole(r.Stage, r.Role, i)
		if r.Issue > 0 {
			hasCard[r.Issue] = true
		}
		if i == stIntake {
			if isScanStage(r.Stage) {
				c.Worker, c.Scanner = r.Role, r.Role
				scanCards = append(scanCards, c)
			} else {
				triageCards = append(triageCards, c)
			}
			continue
		}
		cols[i].Cards = append(cols[i].Cards, c)
	}
	pending := map[int]int{} // pending slot cards per column, for the rank
	for _, w := range s.Pool.Waiting {
		i := queuedStageOf(w.Class)
		if w.Class == "triage" {
			i = stIntake
		}
		for _, it := range w.Items {
			c := stageCard{Issue: it.Issue, PR: it.PR, Mark: '~', Worker: cardRole(w.Class, w.Role, i), Cost: cost(it.Issue, nil),
				Title: titles[it.Issue]}
			state := "pending"
			switch w.Reason {
			case snapshot.ReasonSlot:
				pending[i]++
				state += " " + ordinal(pending[i])
				c.Why = "ready, waiting for a free slot"
			case snapshot.ReasonLimited:
				state += " · limit"
				c.Why = "ready, held back by a usage limit"
			case snapshot.ReasonBudget:
				state += " · budget"
				c.Why = "ready, held back by the budget"
			default:
				state += " · " + w.Reason
				c.Why = "ready, held back: " + w.Reason
			}
			if !it.Since.IsZero() {
				wt := waitedShort(s.TakenAt.Sub(it.Since))
				c.Why += "; waited " + wt
				c.Title = strings.TrimSuffix("waited "+wt+" · "+c.Title, " · ")
			}
			c.State = state
			if it.Issue > 0 {
				hasCard[it.Issue] = true
			}
			if i == stIntake {
				triageCards = append(triageCards, c)
				continue
			}
			cols[i].Cards = append(cols[i].Cards, c)
		}
		if w.More > 0 {
			c := stageCard{Mark: '~', State: fmt.Sprintf("+%d more", w.More), Worker: cardRole(w.Class, w.Role, i),
				Why: "more items are waiting than are listed"}
			if i == stIntake {
				triageCards = append(triageCards, c)
				continue
			}
			cols[i].Cards = append(cols[i].Cards, c)
		}
	}
	inQueue := map[int]bool{}
	for _, q := range s.Queue {
		inQueue[q.Issue] = true
		cols[stYou].Cards = append(cols[stYou].Cards, stageCard{Issue: q.Issue, Mark: '?', State: "not approved", Title: q.Title,
			Worker: q.Role, Cost: cost(q.Issue, nil), Why: "plan ready; a approves; plan: " + q.PlanURL})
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
			Worker: lastRole[n.Issue], Cost: cost(n.Issue, nil), Why: n.Text + " -> " + n.Clear})
	}
	for _, h := range s.PRHolds {
		state, why := h.Reason, h.Reason
		if h.Block != nil {
			state, why = h.Block.Code, h.Block.Text+" -> "+h.Block.Clear
		}
		c := stageCard{Issue: h.Issue, PR: h.PR, Mark: '~', State: state, Title: "held by " + h.Loop, Why: why}
		if h.Issue > 0 {
			c.Worker = cardRole("merge", lastRole[h.Issue], stMerge)
			c.Cost = cost(h.Issue, nil)
			c.Title = h.Title
			if t := titles[h.Issue]; t != "" {
				c.Title = t
			}
		}
		cols[stMerge].Cards = append(cols[stMerge].Cards, c)
	}
	// A triage-waiting issue is an Intake card, never Waiting on you.
	for _, o := range s.Open {
		if !labels.TriageWaiting(o.Labels) || hasCard[o.Number] {
			continue
		}
		var ns []string
		for _, b := range o.Blockers {
			if b.State != "closed" {
				ns = append(ns, b.Name)
			}
		}
		c := stageCard{Issue: o.Number, Mark: '~', State: "waiting", Title: o.Title, Worker: lastRole[o.Number],
			Cost: cost(o.Number, nil), Why: "waiting " + strings.Join(ns, ",") + " -> triage re-runs when they close"}
		hasCard[o.Number] = true
		triageCards = append(triageCards, c)
	}
	for _, o := range s.Open {
		if labels.TriageWaiting(o.Labels) {
			continue
		}
		if o.Block != nil && !inQueue[o.Number] && o.Block.Code != "not-approved" && o.Block.Code != "awaiting-approval" {
			dup := false
			for _, c := range cols[stYou].Cards {
				dup = dup || c.Issue == o.Number
			}
			if dup {
				continue
			}
			cols[stYou].Cards = append(cols[stYou].Cards, stageCard{Issue: o.Number, Mark: '!', State: o.Block.Code, Title: o.Title,
				Worker: lastRole[o.Number], Cost: cost(o.Number, nil), Why: o.Block.Text + " -> " + o.Block.Clear})
		}
	}
	// Issues still waiting for triage: ard:pending and no claim (a running
	// label), not already a card, and not waiting on the owner.
	for _, o := range s.Open {
		if hasCard[o.Number] || !hasLabel(o.Labels, labels.Pending) || claimed(o.Labels) {
			continue
		}
		dup := false
		for _, c := range cols[stYou].Cards {
			dup = dup || c.Issue == o.Number
		}
		if dup {
			continue
		}
		c := stageCard{Issue: o.Number, Mark: '~', State: "pending", Title: o.Title, Worker: "-",
			Cost: cost(o.Number, nil), Why: "ready for triage, not yet claimed"}
		if name := scannerOf(o.Labels); name != "" {
			c.Worker, c.Scanner = name, name
			scanCards = append(scanCards, c)
			continue
		}
		triageCards = append(triageCards, c)
	}
	cols[stIntake].Cards = append(scanCards, triageCards...)
	cols[stIntake].Split = len(scanCards)
	for _, x := range s.Finished {
		cols[stDone].Cards = append(cols[stDone].Cards, stageCard{Issue: x.Issue, PR: x.MergedPR, Done: true, Mark: '+', State: "done",
			Title: x.Title, Cost: x.CostUSD, Why: strings.Join(finishedFacts(x, s.TakenAt), " · ")})
	}
	return cols
}

func hasLabel(ls []string, name string) bool {
	for _, l := range ls {
		if strings.EqualFold(l, name) {
			return true
		}
	}
	return false
}

// claimed reports whether a role's running label is on the issue.
func claimed(ls []string) bool {
	for _, l := range ls {
		if p, ok := labels.Parse(l); ok && p.Kind == labels.KindRole && p.State == labels.StateRunning {
			return true
		}
	}
	return false
}

// scannerOf is the name of the scanner that filed the issue, or "".
func scannerOf(ls []string) string {
	for _, l := range ls {
		if p, ok := labels.Parse(l); ok && p.Kind == labels.KindScanner {
			return p.Role
		}
	}
	return ""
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

// stageLoops maps a stage column to the loop that feeds it. Intake is split
// by section in stageWake: Scanners wakes `scanners`, Triage `triage`.
var stageLoops = map[int]string{stIntake: "triage", stWork: "workers", stReview: "reviewers", stMerge: "merger"}

// stageWake handles n in view 2: it wakes the focused column's loop, like n on
// the Dashboard. In Intake's Scanners box it asks to run the selected
// scanner now, or wakes the scanners loop when the card names no scanner.
func (m *Model) stageWake() tea.Cmd {
	if m.runNow == nil {
		return nil
	}
	st := max(0, min(m.stage, stageCount-1))
	if st == stIntake {
		c := buildStages(m.snap, m.clock())[stIntake]
		if m.card >= 0 && m.card < c.Split {
			if name := c.Cards[m.card].Scanner; name != "" {
				m.confirmRunNow = &runNowPrompt{Name: name}
				m.status = ""
				return nil
			}
			return m.runNowCmd("loop", scannersLoop)
		}
	}
	name, ok := stageLoops[st]
	if !ok {
		m.setToast("no loop for this column")
		return nil
	}
	return m.runNowCmd("loop", name)
}

// stagesFooter is the footer of view 2: the top keys, cut to fit 80 cells.
func (m Model) stagesFooter() string {
	k := func(name string) string {
		l := m.keyLabel(keymap.ScreenAgents, name)
		switch l {
		case "left":
			return "←"
		case "right":
			return "→"
		}
		return l
	}
	parts := []string{k("move_left") + "/" + k("move_right") + " stage", k("move_down") + "/" + k("move_up") + " move"}
	if m.cardIssue() == 0 {
		parts = append(parts, k("open")+": nothing to open")
	} else {
		parts = append(parts, k("open")+" open")
	}
	if m.hold != nil {
		parts = append(parts, k("needs_human")+" human", k("hold")+" hold")
	}
	if m.approve != nil {
		parts = append(parts, k("approve")+" approve")
	}
	parts = append(parts, k("reload")+" reload", k("help")+" help")
	return strings.Join(parts, "  ")
}

// stageKey handles the keys of view 2 that differ from the other views. It
// reports whether it took the key.
func (m *Model) stageKey(key string) bool {
	cols := buildStages(m.snap, m.clock())
	switch m.act(keymap.ScreenAgents, key) {
	case "move_left":
		m.stage, m.card, m.cardWhy = max(0, m.stage-1), 0, false
	case "move_right":
		m.stage, m.card, m.cardWhy = min(stageCount-1, m.stage+1), 0, false
	case "move_down":
		m.card++
	case "move_up":
		m.card--
	case "open":
		if n := m.cardIssue(); n > 0 {
			m.openDetail(n)
		}
		return true
	case "why":
		m.cardWhy = !m.cardWhy
	case "approve":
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
	case "needs_human":
		m.holdKey(m.cardIssue(), labels.NeedsHuman)
		return true
	case "hold":
		m.holdKey(m.cardIssue(), labels.Hold)
		return true
	case "retry":
		m.retryKey(m.cardIssue())
		return true
	case "open_browser":
		if m.open == nil {
			return true
		}
		if pr := m.cardPR(); pr > 0 {
			m.openURL(pr, PRURL(m.Repo, pr))
		} else if n := m.cardIssue(); n > 0 {
			m.openURL(n, IssueURL(m.Repo, n))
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

func cardRef(c stageCard) string {
	switch {
	case c.Issue > 0:
		return "#" + strconv.Itoa(c.Issue)
	case c.PR > 0:
		return "PR#" + strconv.Itoa(c.PR)
	}
	if strings.HasPrefix(c.State, "+") {
		return "queue"
	}
	return "host"
}

// Caps of the card's meta fields, in cells.
const (
	capRef    = 8
	capWorker = 12
	capStatus = 16
	capCost   = 7
	capPR     = 8
	minTitle  = 10
	cardPre   = 4 // cursor, mark and a space
	fieldGap  = 2
)

// fieldWidths are a column's own widths for the card's meta fields.
type fieldWidths struct{ ref, pr, worker, status, cost int }

func cardCells(c stageCard) (ref, pr, worker, status, cost string) {
	ref = Trunc(cardRef(c), capRef)
	if c.Issue > 0 && c.PR > 0 {
		pr = Trunc("PR#"+strconv.Itoa(c.PR), capPR)
	} else if c.Done {
		pr = "-"
	}
	worker = Trunc(c.Worker, capWorker)
	if worker == "" {
		worker = "-"
	}
	return ref, pr, worker, Trunc(c.State, capStatus), Trunc(usd(c.Cost), capCost)
}

// colWidths is the widest value of each meta field among the cards.
func colWidths(cards []stageCard) fieldWidths {
	var fw fieldWidths
	for _, c := range cards {
		ref, pr, worker, status, cost := cardCells(c)
		fw.ref = max(fw.ref, ansi.StringWidth(ref))
		fw.pr = max(fw.pr, ansi.StringWidth(pr))
		fw.worker = max(fw.worker, ansi.StringWidth(worker))
		fw.status = max(fw.status, ansi.StringWidth(status))
		fw.cost = max(fw.cost, ansi.StringWidth(cost))
	}
	return fw
}

func padRight(s string, w int) string {
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

func padLeft(s string, w int) string {
	return strings.Repeat(" ", max(0, w-ansi.StringWidth(s))) + s
}

// cardRows lays one card out in 1 to 4 rows for content width W; mark is the
// rendered mark glyph. The 1-row band is the only one that never wraps the
// title onto its own line.
func cardRows(c stageCard, mark string, fw fieldWidths, W int, sel bool) []string {
	pre := "  "
	if sel {
		pre = "> "
	}
	pre += mark + " "
	ind := strings.Repeat(" ", cardPre)
	ref, pr, worker, status, cost := cardCells(c)
	title := Clean(c.Title)
	gap := strings.Repeat(" ", fieldGap)
	prW := 0 // width of the PR cell with its gap
	if fw.pr > 0 {
		prW = fw.pr + fieldGap
	}
	refPR := func() string {
		if prW == 0 {
			return padRight(ref, fw.ref)
		}
		return padRight(ref, fw.ref) + gap + padRight(pr, fw.pr)
	}
	meta := cardPre + fw.ref + prW + fieldGap + fw.worker + fieldGap + fw.status + fieldGap + fw.cost
	line1 := func() string {
		return pre + refPR() + gap + padRight(worker, fw.worker) + gap + padRight(status, fw.status) + gap + padLeft(cost, fw.cost)
	}
	switch {
	case W >= meta+fieldGap+minTitle:
		l := line1()
		if title != "" {
			l += gap + Trunc(title, W-meta-fieldGap)
		}
		return []string{l}
	case W >= meta:
		rows := []string{line1()}
		if title != "" {
			rows = append(rows, ind+Trunc(title, W-cardPre))
		}
		return rows
	case W >= cardPre+fw.ref+prW+fieldGap+fw.status+fieldGap+fw.cost:
		rows := []string{joinEnds(pre+refPR()+gap+status, cost, W), ind + Trunc(worker, W-cardPre)}
		if title != "" {
			rows = append(rows, ind+Trunc(title, W-cardPre))
		}
		return rows
	}
	head := pre + ref
	if pr != "" {
		head += " " + pr
	}
	rows := []string{head, ind + Trunc(worker, W-cardPre), ind + Trunc(cost, W-cardPre)}
	if room := W - cardPre - ansi.StringWidth(strings.TrimPrefix(head, pre)) - fieldGap; room > 0 {
		rows[0] += gap + Trunc(status, room)
	}
	if title != "" {
		rows = append(rows, ind+Trunc(title, W-cardPre))
	}
	return rows
}

// cardLines draws one card in content width W.
func (m Model) cardLines(c stageCard, fw fieldWidths, W int, sel, detail bool) []string {
	l := cardRows(c, m.glyphMark(c.Mark), fw, W, sel)
	if sel && len(l) == 1 {
		l[0] = selStyle.Render(ansi.Strip(l[0]))
	}
	if sel && detail && c.Why != "" {
		l = append(l, "  "+Trunc("why: "+c.Why, W-2))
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

// sectionLines draws a section's countdown and cards. sel is the selected
// card (-1 for none); empty is the text of an empty section.
func (m Model) sectionLines(cards []stageCard, countdown string, sel, w, h int, empty string) []string {
	lines := []string{dimStyle.Render(Trunc(countdown, w))}
	if len(cards) == 0 && !m.snap.IssuesLoaded {
		empty = "loading" + glyph(m.ascii, "…", "...")
	}
	if len(cards) == 0 {
		if h-2 < 3 {
			return []string{dimStyle.Render(empty)}
		}
		return append(lines, "", dimStyle.Render(empty))
	}
	fw := colWidths(cards)
	for j, cd := range cards {
		rows := m.cardLines(cd, fw, w-1, j == sel, m.cardWhy)
		lines = append(lines, rows...)
		if len(rows) > 1 { // 1-row cards form a dense list
			lines = append(lines, "")
		}
	}
	return lines
}

// scrollTo keeps the selected card on screen in a box of height h.
func scrollTo(lines []string, h int) []string {
	if h-2 >= len(lines) {
		return lines
	}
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
	return lines
}

func (m Model) sectionBox(title string, cards []stageCard, countdown string, sel, w, h int, heavy bool, empty string) []string {
	lines := m.sectionLines(cards, countdown, sel, w-2, h, empty)
	if sel >= 0 {
		lines = scrollTo(lines, h)
	}
	if title != stageNames[stWork] && title != stageNames[stReview] {
		return m.box(fmt.Sprintf("%s (%d)", title, len(cards)), lines, w, h, heavy)
	}
	return m.box(sectionTitle(title, cards), lines, w, h, heavy)
}

// sectionTitle is `Name (N)`, or `Name (R running · P pending)` when cards
// are pending.
func sectionTitle(name string, cards []stageCard) string {
	running, pending := 0, 0
	for _, c := range cards {
		switch {
		case c.Mark == '●':
			running++
		case c.Mark == '~' && strings.HasPrefix(c.State, "pending"):
			pending++
		}
	}
	if pending == 0 {
		return fmt.Sprintf("%s (%d)", name, len(cards))
	}
	return fmt.Sprintf("%s (%d running · %d pending)", name, running, pending)
}

// intakeHeights divides an Intake column of height h between the Scanners
// box (top) and the Triage box (bottom): at least 3 rows each, an empty
// section collapses to 3, the rest goes in proportion to the card counts.
func intakeHeights(h, nScan, nTriage int) (top, bottom int) {
	const minH = 3
	if h < 2*minH {
		return (h + 1) / 2, h / 2
	}
	switch {
	case nScan == 0 && nTriage == 0:
		return (h + 1) / 2, h / 2
	case nScan == 0:
		return minH, h - minH
	case nTriage == 0:
		return h - minH, minH
	}
	rest := h - 2*minH
	total := nScan + nTriage
	extra := (rest*nTriage + total/2) / total // Triage's share, rounded
	return h - minH - extra, minH + extra
}

// intakeSel splits the selected card of the Intake column into a Scanners
// index and a Triage index (-1 for none).
func (m Model) intakeSel(c stageCol) (scan, triage int) {
	scan, triage = -1, -1
	if m.stage != stIntake {
		return
	}
	if m.card < c.Split {
		return m.card, -1
	}
	return -1, m.card - c.Split
}

func (m Model) scanBox(c stageCol, w, h int) []string {
	scan, _ := m.intakeSel(c)
	heavy := m.stage == stIntake && m.card < c.Split
	return m.sectionBox("Scanners", c.Cards[:c.Split], c.ScanCountdown, scan, w, h, heavy, "none")
}

func (m Model) triageBox(c stageCol, w, h int) []string {
	_, tri := m.intakeSel(c)
	heavy := m.stage == stIntake && m.card >= c.Split
	return m.sectionBox("Triage", c.Cards[c.Split:], c.TriageCountdown, tri, w, h, heavy, "none")
}

func (m Model) colBox(cols [stageCount]stageCol, i, w, h int) []string {
	c := cols[i]
	if i == stIntake {
		top, bottom := intakeHeights(h, c.Split, len(c.Cards)-c.Split)
		return append(m.scanBox(c, w, top), m.triageBox(c, w, bottom)...)
	}
	sel := -1
	if i == m.stage {
		sel = m.card
	}
	countdown := c.Countdown
	if i == stYou {
		countdown = m.expandRow(keymap.ScreenAgents, "{approve} approve · {open} open")
	}
	return m.sectionBox(stageNames[i], c.Cards, countdown, sel, w, h, i == m.stage, "nothing")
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

// renderStages draws view 2 (Agents): wide at 140+ columns, two-column stack at 100,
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
	ic := cols[stIntake]
	scanFocus := m.stage == stIntake && m.card < ic.Split
	var strip, under []string
	add := func(name string, n int, focus bool) {
		s := fmt.Sprintf("%s %d", name, n)
		if focus {
			s = "[ " + s + " ]"
		}
		strip = append(strip, s)
	}
	for i := 0; i < stageCount; i++ {
		if i == stIntake {
			add("Scan", ic.Split, scanFocus)
			add("Triage", len(ic.Cards)-ic.Split, m.stage == stIntake && !scanFocus)
			continue
		}
		add(stageShort[i], len(cols[i].Cards), i == m.stage)
	}
	line := strings.Join(strip, sep)
	under = append(under, " "+Trunc(line, w-1), dimStyle.Render(" ←/→ switch stage"))
	h := max(bodyH-len(under), 2)
	if m.stage == stIntake {
		if scanFocus {
			return append(under, m.scanBox(ic, w, h)...)
		}
		return append(under, m.triageBox(ic, w, h)...)
	}
	return append(under, m.colBox(cols, m.stage, w, h)...)
}

// stageOrder ranks the job stages in the breakdown; others follow alphabetically.
var stageOrder = map[string]int{"intake": 0, "triage": 0, "worker": 1, "review": 2, "merge": 3}

// jobBreakdown is `9 jobs: 2 triage, 3 worker, 4 review`.
func jobBreakdown(x snapshot.FinishedView) string {
	if x.Jobs == 0 {
		return "no jobs"
	}
	names := make([]string, 0, len(x.StageJobs))
	for n := range x.StageJobs {
		names = append(names, n)
	}
	rank := func(n string) int {
		if r, ok := stageOrder[n]; ok {
			return r
		}
		return 4
	}
	sort.Slice(names, func(i, j int) bool {
		if ri, rj := rank(names[i]), rank(names[j]); ri != rj {
			return ri < rj
		}
		return names[i] < names[j]
	})
	parts := make([]string, 0, len(names))
	for _, n := range names {
		parts = append(parts, fmt.Sprintf("%d %s", x.StageJobs[n], Clean(n)))
	}
	unit := "jobs"
	if x.Jobs == 1 {
		unit = "job"
	}
	return fmt.Sprintf("%d %s: %s", x.Jobs, unit, strings.Join(parts, ", "))
}

// finishedFacts are the facts of a finished issue, one string each: time to
// complete (when known), when it closed, total cost, jobs and the PR.
func finishedFacts(x snapshot.FinishedView, now time.Time) []string {
	var out []string
	if !x.FirstJobAt.IsZero() && !x.ClosedAt.Before(x.FirstJobAt) {
		out = append(out, "took "+remaining(x.ClosedAt.Sub(x.FirstJobAt)))
	}
	out = append(out, "closed "+remaining(now.Sub(x.ClosedAt))+" ago", "total "+usd(x.CostUSD), jobBreakdown(x))
	if x.MergedPR > 0 {
		out = append(out, "PR#"+strconv.Itoa(x.MergedPR))
	} else {
		out = append(out, "no PR")
	}
	return out
}
