package ui

import (
	"strconv"
	"strings"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// dashBoxID names a box of the dashboard. The zero value is Issues, the box
// that has the focus when the dashboard opens.
type dashBoxID int

// The boxes in reading order.
const (
	boxIssues dashBoxID = iota
	boxSelected
	boxRunning
	boxJobs
	boxLimits
	boxTick
	boxEvents
	boxCount
)

// dashNavEntry is what esc restores after a drill-in from the dashboard.
type dashNavEntry struct {
	focus    dashBoxID
	boxSel   [boxCount]int
	selected int
}

// dashOrder is the reading-order list of the boxes the layout draws at the
// model's size. It mirrors the branches of renderDashboard.
func dashOrder(m Model) []dashBoxID {
	w, bodyH := m.width, m.height-3
	var out []dashBoxID
	add := func(ok bool, b dashBoxID) {
		if ok {
			out = append(out, b)
		}
	}
	switch {
	case w < dashStackWidth:
		// Issues, Running, Budget and Next tick; Selected, Jobs and the events
		// box are not drawn (only an event strip).
		return []dashBoxID{boxIssues, boxRunning, boxLimits, boxTick}
	case w < dashWideWidth:
		evH := min(min(max(len(m.snap.Events), 1), 6)+2, bodyH/3)
		mainH := bodyH - evH
		dh := mainH * 3 / 10
		h := splitHeights(mainH, []int{3, 2, 2, 3}) // tick, run, jobs, limits
		add(mainH-dh >= 2, boxIssues)
		add(dh >= 2, boxSelected)
		add(h[1] > 0, boxRunning)
		add(h[2] > 0, boxJobs)
		add(h[3] > 0, boxLimits)
		add(h[0] > 0, boxTick)
		add(evH >= 2, boxEvents)
	default:
		evH := min(min(max(len(m.snap.Events), 1), 7)+2, bodyH/3)
		mainH := bodyH - evH
		dh := mainH * 28 / 100
		h := splitHeights(mainH, []int{2, 3, 4}) // run, jobs, limits
		add(mainH-dh >= 2, boxIssues)
		add(dh >= 2, boxSelected)
		add(h[0] > 0, boxRunning)
		add(h[1] > 0, boxJobs)
		add(h[2] > 0, boxLimits)
		add(mainH >= 2, boxTick)
		add(evH >= 2, boxEvents)
	}
	return out
}

// moveFocus moves the focus d boxes through the drawn boxes, wrapping.
func (m *Model) moveFocus(d int) {
	order := dashOrder(*m)
	if len(order) == 0 {
		return
	}
	at := -1
	for i, b := range order {
		if b == m.focus {
			at = i
		}
	}
	if at < 0 { // resized: the box is no longer drawn
		m.focus = order[0]
		return
	}
	m.focus = order[(at+d+len(order))%len(order)]
}

// boxLen is the number of selectable rows of a box.
func (m Model) boxLen(b dashBoxID) int {
	switch b {
	case boxRunning:
		return len(m.snap.Running)
	case boxEvents:
		return len(m.snap.Events)
	case boxTick:
		return len(tickItems(m.snap))
	}
	return 0
}

// boxSelClamped is the selected row of box b, kept inside its rows.
func (m Model) boxSelClamped(b dashBoxID) int {
	return max(0, min(m.boxSel[b], m.boxLen(b)-1))
}

// clampBoxSel keeps every per-box selection inside the current snapshot.
func (m *Model) clampBoxSel() {
	for b := dashBoxID(0); b < boxCount; b++ {
		m.boxSel[b] = m.boxSelClamped(b)
	}
}

// dashMove moves the selection inside the focused box.
func (m *Model) dashMove(d int) {
	switch m.focus {
	case boxIssues, boxSelected:
		m.move(d)
	case boxRunning, boxEvents, boxTick:
		m.boxSel[m.focus] = max(0, min(m.boxSel[m.focus]+d, m.boxLen(m.focus)-1))
	}
}

// eventIssue is the issue number an event names in its "issue=N" attribute,
// 0 when there is none. Only digits are accepted.
func eventIssue(e snapshot.Event) int {
	for _, f := range strings.Fields(e.Attrs) {
		v, ok := strings.CutPrefix(f, "issue=")
		if !ok || v == "" || len(v) > 9 {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return 0
		}
		return n
	}
	return 0
}

// dashEnter drills into the selection of the focused box.
func (m *Model) dashEnter() {
	n := 0
	switch m.focus {
	case boxIssues, boxSelected:
		n = m.sel()
	case boxRunning:
		// Interim: the job's issue opens in the issue drill-in until the job
		// detail page (part 3 of #718) replaces it.
		if i := m.boxSelClamped(m.focus); i < len(m.snap.Running) {
			n = m.snap.Running[i].Issue
		}
		if n == 0 {
			if len(m.snap.Running) > 0 {
				m.setToast("no issue for this job")
			}
			return
		}
	case boxJobs:
		return // role rows have nothing to open
	case boxEvents:
		if i := m.boxSelClamped(boxEvents); i < len(m.snap.Events) {
			n = eventIssue(m.snap.Events[len(m.snap.Events)-1-i])
		}
		if n == 0 {
			m.setToast("no issue in this event")
			return
		}
	default:
		m.setToast("nothing to open here")
		return
	}
	if n <= 0 {
		return
	}
	m.dashNav = append(m.dashNav, dashNavEntry{m.focus, m.boxSel, m.selected})
	m.openDetail(n)
}

// popDash restores the focus and selections saved by the last drill-in.
func (m *Model) popDash() {
	if len(m.dashNav) == 0 {
		return
	}
	e := m.dashNav[len(m.dashNav)-1]
	m.dashNav = m.dashNav[:len(m.dashNav)-1]
	m.focus, m.boxSel, m.selected = e.focus, e.boxSel, e.selected
	m.clampBoxSel()
}

// dashKey handles the view 1 keys; it reports whether it used the key.
func (m *Model) dashKey(key string) bool {
	switch m.act(keymap.ScreenDashboard, key) {
	case "move_left":
		m.moveFocus(-1)
	case "move_right":
		m.moveFocus(1)
	case "move_down":
		m.dashMove(1)
	case "move_up":
		m.dashMove(-1)
	case "open":
		m.dashEnter()
	case "back":
		m.popDash()
	default:
		return false
	}
	return true
}

// dashFooter is the footer of view 1: its top keys (at most five) and
// "? all keys", about 60 cells at most.
func (m Model) dashFooter() string {
	d := keymap.ScreenDashboard
	kl := func(name string) string { return m.keyLabel(d, name) }
	enter := kl("open")
	keys := []string{kl("move_left") + "/" + kl("move_right") + " box", kl("move_down") + "/" + kl("move_up") + " move"}
	runNow := false
	switch m.focus {
	case boxLimits:
		keys = append(keys, kl("budget_down")+"/"+kl("budget_up")+" cap")
	case boxJobs:
		keys = append(keys, enter+": nothing here")
	case boxTick:
		scanner := false
		if items := tickItems(m.snap); len(items) > 0 {
			scanner = items[m.boxSelClamped(boxTick)].Scanner
		}
		runNow = m.runNow != nil
		if scanner && m.scanners != nil {
			keys = append(keys, enter+" open")
		} else {
			keys = append(keys, enter+": nothing here")
		}
	default:
		keys = append(keys, enter+" open")
	}
	if runNow {
		keys = append(keys, kl("run_now")+" run now")
	}
	if m.starter != nil && m.snap.Starter.Drifted > 0 && !m.snap.Starter.BinaryOlder {
		keys = append(keys, kl("starter_update")+" starter update")
	}
	if m.hold != nil {
		keys = append(keys, kl("needs_human")+" human")
	}
	if m.approve != nil {
		keys = append(keys, kl("approve")+" approve")
	}
	// #744 and #780 add "f filter" and "/ search" here.
	keys = keys[:min(len(keys), 5)]
	return strings.Join(append(keys, kl("help")+" all keys"), "  ")
}
