package ui

import (
	"fmt"
	"os/exec"
	"runtime"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// IssueURL is the browser URL of issue n; it is built from the integer only.
func IssueURL(repo string, n int) string {
	return fmt.Sprintf("https://github.com/%s/issues/%d", repo, n)
}

// OpenBrowser opens url with the platform opener, no shell, errors ignored.
func OpenBrowser(url string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	cmd := exec.Command(name, url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// PRURL is the browser URL of pull request n; it is built from the integer only.
func PRURL(repo string, n int) string {
	return fmt.Sprintf("https://github.com/%s/pull/%d", repo, n)
}

// openURL opens url in the browser and tells the user how it went.
func (m *Model) openURL(n int, url string) {
	if err := m.open(url); err != nil {
		m.setToast("could not open the browser: " + Clean(url))
		return
	}
	m.setToast(fmt.Sprintf("opened #%d in the browser", n))
}

// viewScreen is the keymap screen of the current view.
func (m Model) viewScreen() keymap.Screen {
	switch m.view {
	case 1:
		return keymap.ScreenDashboard
	case 2:
		return keymap.ScreenAgents
	case 3:
		return keymap.ScreenMasterDetail
	case 4:
		return keymap.ScreenTimeline
	case 5:
		return keymap.ScreenCalm
	case 6:
		return keymap.ScreenIssueList
	}
	return keymap.ScreenGlobal
}

// act is the action key triggers on screen s, or "" when it is unbound.
func (m Model) act(s keymap.Screen, key string) string {
	a, _ := m.km().Resolve(s, key)
	return a
}

// viewActions maps the view actions to their view numbers.
var viewActions = map[string]int{
	"view_dashboard": 1, "view_agents": 2, "view_master_detail": 3,
	"view_timeline": 4, "view_calm": 5, "view_issue_list": 6,
}

func (m Model) handleKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	key := k.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.op.on && m.op.focus {
		return m.operatorKey(k), nil // the operator input takes every key
	}
	if m.view == 6 && (m.il.searching || m.il.bar) && !m.cfgScreen && !m.help && !m.detail && !m.jobPage && !m.scPage &&
		!m.confirmQuit && m.confirmHold == nil && m.confirmApprove == nil && m.confirmRunNow == nil && !m.confirmUnpause {
		m.issueListKey(k) // search and the filter bar swallow every key: q and digits are text
		return m, nil
	}
	if m.logFilter.typing {
		if m.logShowing() {
			m.logFilter.key(k) // the filter input takes every key: q and digits are text
			return m, nil
		}
		m.logFilter.typing = false
	}
	if m.act(keymap.ScreenGlobal, key) == "redraw" {
		return m, tea.ClearScreen // redraw only: confirms and selection stay
	}
	if m.starterDlg != nil && !m.help {
		return m.starterDialogKey(key) // also over the config screen
	}
	if m.confirmQuit && !m.help && m.cfgScreen { // answered before the config screen's own keys
		if m.act(keymap.ScreenGlobal, key) == "confirm" {
			return m, tea.Quit
		}
		m.confirmQuit = false
		return m, nil
	}
	if nm, ok := m.operatorGlobalKey(key); ok {
		return nm, nil
	}
	if m.cfgScreen {
		ga := m.act(keymap.ScreenGlobal, key)
		if m.help { // help drawn over the config screen
			if ga == "help" || ga == "back" {
				m.help = false
			}
			return m, nil
		}
		switch ca := m.act(keymap.ScreenConfig, key); ca {
		case "help":
			m.help = true
		case "starter_update":
			return m, m.starterKey()
		case "config", "back":
			m.cfgScreen, m.cfgTop = false, 0
		case "move_down":
			m.cfgTop = min(m.cfgTop+1, m.cfgMaxTop())
		case "move_up":
			m.cfgTop = max(m.cfgTop-1, 0)
		}
		return m, nil // every other key is inert here
	}
	if m.help {
		if a := m.act(keymap.ScreenGlobal, key); a == "help" || a == "back" {
			m.help = false
		}
		return m, nil
	}
	// A y/N prompt: confirm accepts; enter and every other key cancel.
	confirmed := m.act(keymap.ScreenGlobal, key) == "confirm"
	if m.confirmQuit {
		if confirmed {
			return m, tea.Quit
		}
		m.confirmQuit = false
		return m, nil
	}
	if m.confirmUnpause {
		m.confirmUnpause = false
		if confirmed {
			if err := m.ctl.Unpause(); err != nil {
				m.setToast("unpause failed: " + err.Error())
			} else {
				m.setToast("unpaused")
			}
		}
		return m, nil
	}
	if it := m.confirmApprove; it != nil {
		m.confirmApprove = nil
		if !confirmed || m.approve == nil {
			return m, nil // default No: every other key cancels
		}
		n, role, run := it.Issue, it.Role, m.approve
		m.status = fmt.Sprintf("approving #%d...", n)
		return m, func() tea.Msg {
			line, err := run(n)
			return approveDoneMsg{n: n, role: role, line: line, err: err}
		}
	}
	if p := m.confirmRunNow; p != nil {
		m.confirmRunNow = nil
		if !confirmed || m.runNow == nil {
			return m, nil // default No: every other key cancels
		}
		if m.scPage {
			return m, m.runNowScannerCmd(p.Name, m.scannerBusy())
		}
		return m, m.runNowCmd("scanner", p.Name)
	}
	if it := m.confirmHold; it != nil {
		m.confirmHold = nil
		if !confirmed || m.hold == nil {
			return m, nil // default No: every other key cancels
		}
		n, label, release, run := it.Issue, it.Label, it.Release, m.hold
		m.status = fmt.Sprintf("updating #%d...", n)
		return m, func() tea.Msg {
			line, err := run(n, label, release)
			return holdDoneMsg{n: n, label: label, release: release, line: line, err: err}
		}
	}
	if m.ctlLog {
		return m.ctlLogKey(key)
	}
	if m.jobPage {
		return m.jobKey(key)
	}
	if m.scPage {
		return m.scannerKey(key)
	}
	if m.detail {
		m.fixFocus()
		if m.descFull {
			return m.descPageKey(key)
		}
		a := m.act(keymap.ScreenIssueDetail, key)
		switch a {
		case "needs_human":
			m.holdKey(m.detailIssue, labels.NeedsHuman)
		case "hold":
			m.holdKey(m.detailIssue, labels.Hold)
		case "retry":
			m.retryKey(m.detailIssue)
		case "back":
			m.closeDetail()
		case "approve":
			m.approveKey(m.detailIssue)
		case "open_browser":
			if m.open != nil {
				m.openURL(m.detailIssue, IssueURL(m.Repo, m.detailIssue))
			}
		case "open_pr":
			if m.open != nil {
				if pr := m.detailPR(m.detailIssue); pr > 0 {
					m.openURL(pr, PRURL(m.Repo, pr))
				} else {
					m.setToast(fmt.Sprintf("#%d has no pull request", m.detailIssue))
				}
			}
		case "next_blocked":
			m.nextBlocked(1)
		case "prev_blocked":
			m.nextBlocked(-1)
		case "panel_left":
			m.focusStep(-1)
		case "panel_right":
			m.focusStep(1)
		case "move_down":
			switch m.detailFocus {
			case focusRelated:
				m.relatedMove(1)
			case focusDesc:
				m.detailScrollBy(1)
			default:
				m.detailJobMove(1)
			}
		case "move_up":
			switch m.detailFocus {
			case focusRelated:
				m.relatedMove(-1)
			case focusDesc:
				m.detailScrollBy(-1)
			default:
				m.detailJobMove(-1)
			}
		case "page_down", "page_up":
			d := 5
			if m.detailFocus == focusDesc {
				d = max(m.descWin()-1, 1)
			}
			if a == "page_up" {
				d = -d
			}
			m.detailScrollBy(d)
		case "scroll_top", "scroll_bottom":
			if m.detailFocus == focusDesc {
				m.detailScrollTo(a == "scroll_top")
			}
		case "full_screen":
			if m.detailFocus == focusDesc {
				m.openDescPage()
			}
		case "open":
			if m.detailFocus == focusDesc {
				m.openDescPage()
				return m, nil
			}
			if m.detailFocus == focusRelated {
				m.openSelectedRelated()
				return m, nil
			}
			return m, m.openJob()
		case "help":
			m.help = true
		case "config":
			m.cfgScreen, m.cfgTop = true, 0
		case "quit":
			m.confirmQuit = true
		}
		return m, nil // R, U, views and the rest are inert here
	}
	if m.view == 2 || m.view == 6 {
		switch m.act(m.viewScreen(), key) {
		case "wake":
			if m.view == 2 {
				return m, m.stageWake()
			}
		case "reload":
			return m, m.reloadKey()
		case "search": // search lives on the issue list
			if m.view == 2 {
				m.view, m.il.searching = 6, true
				return m, nil
			}
		}
	}
	if m.view == 6 && m.issueListKey(k) {
		return m, nil
	}
	if m.view == 2 && m.stageKey(key) {
		return m, nil
	}
	if m.view == 4 {
		switch m.act(keymap.ScreenTimeline, key) {
		case "move_down":
			m.tlMove(1)
			return m, nil
		case "move_up":
			m.tlMove(-1)
			return m, nil
		case "open":
			m.tlWhy = !m.tlWhy && len(tlItems(m.snap)) > 0
			return m, nil
		case "back":
			m.tlWhy = false
			return m, nil
		}
	}
	if m.view == 3 && m.logKeyPress(key) {
		return m, nil
	}
	act := m.act(m.viewScreen(), key)
	if act == "full_log" && m.view == 1 {
		if m.hasLogPath() {
			return m.openCtlLog(), nil
		}
		return m, nil
	}
	if act == "starter_update" && m.view == 1 {
		return m, m.starterKey()
	}
	if act == "run_now" && m.view == 1 && m.focus == boxTick {
		return m, m.runNowKey()
	}
	if (act == "budget_up" || act == "budget_down") && m.view == 1 {
		if m.focus != boxLimits {
			m.setToast("focus Budget & limits first")
		} else if act == "budget_up" {
			m.budgetKey(func() (string, error) { return m.ctl.BudgetUp() })
		} else {
			m.budgetKey(func() (string, error) { return m.ctl.BudgetDown() })
		}
		return m, nil
	}
	if act == "open" && m.view == 1 && m.focus == boxTick {
		if cmd, ok := m.openScanner(); ok {
			return m, cmd
		}
	}
	if m.view == 1 && m.dashKey(key) {
		return m, nil
	}
	if v, ok := viewActions[act]; ok {
		m.view = v
		return m, nil
	}
	switch act {
	case "next_view":
		m.view = m.view%6 + 1
	case "prev_view":
		m.view = (m.view+4)%6 + 1
	case "pause":
		m.pauseKey()
	case "slot_up":
		m.slotKey(func() (string, error) { return m.ctl.SlotUp() })
	case "slot_down":
		m.slotKey(func() (string, error) { return m.ctl.SlotDown() })
	case "needs_human":
		m.holdKey(m.selectedIssue(), labels.NeedsHuman)
	case "hold":
		m.holdKey(m.selectedIssue(), labels.Hold)
	case "retry":
		m.retryKey(m.selectedIssue())
	case "approve":
		m.approveKey(m.selectedIssue())
	case "help":
		m.help = !m.help
	case "config":
		m.cfgScreen, m.cfgTop = true, 0
	case "move_down":
		m.move(1)
	case "move_up":
		m.move(-1)
	case "open_browser":
		if n := m.selectedIssue(); n > 0 && m.open != nil {
			m.openURL(n, IssueURL(m.Repo, n))
		}
	case "prev_tab":
		if m.view == 3 {
			m.tab = (m.tab + len(detailTabs) - 1) % len(detailTabs)
		}
	case "next_tab":
		if m.view == 3 {
			m.tab = (m.tab + 1) % len(detailTabs)
		}
	case "open":
		switch m.view {
		case 5:
			m.calmOpen = !m.calmOpen
		default:
			m.openDetail(m.sel())
		}
	case "back":
		m.calmOpen = false
	case "quit":
		m.confirmQuit = true
	}
	return m, nil
}

// issueClosed reports whether the snapshot knows issue n only as closed: it is
// not open and not in the approval queue (the rule the detail page uses),
// and known as closed from the closed cache, the issue list or a finish record.
func issueClosed(s snapshot.Snapshot, n int) bool {
	if findOpen(s, n) != nil {
		return false
	}
	known := false
	if _, ok := s.ClosedIssue(n); ok {
		known = true
	}
	for _, l := range s.IssueList {
		if l.Number == n && l.Closed {
			known = true
		}
	}
	for _, f := range s.Finished {
		if f.Issue == n {
			known = true
		}
	}
	if !known {
		return false // no data at all: keep today's behaviour
	}
	for _, q := range s.Queue {
		if q.Issue == n {
			return false
		}
	}
	return true
}

// refuseClosed toasts and returns true when issue n is closed.
func (m *Model) refuseClosed(n int) bool {
	if !issueClosed(m.snap, n) {
		return false
	}
	m.setToast(fmt.Sprintf("#%d is closed", n))
	return true
}

// approveKey opens the approve prompt for issue n when a plan waits for it.
func (m *Model) approveKey(n int) {
	if m.approve == nil || n <= 0 || m.refuseClosed(n) {
		return
	}
	for _, q := range m.snap.Queue {
		if q.Issue == n {
			q := q
			m.confirmApprove = &q
			m.status = ""
			return
		}
	}
	m.setToast(fmt.Sprintf("#%d has no plan waiting for approval", n))
}

// holdKey opens the hold or release prompt for issue n and label: release
// when the issue carries the label, hold when it does not.
func (m *Model) holdKey(n int, label string) {
	if m.hold == nil || n <= 0 || m.refuseClosed(n) {
		return
	}
	release := false
	if oi := findOpen(m.snap, n); oi != nil {
		for _, l := range oi.Labels {
			if l == label {
				release = true
			}
		}
	}
	m.confirmHold = &holdPrompt{Issue: n, Label: label, Release: release}
	m.status = ""
}

// retryKey opens the retry prompt for a failed issue n. On an issue that has
// not failed it only toasts.
func (m *Model) retryKey(n int) {
	if m.hold == nil || n <= 0 || m.refuseClosed(n) {
		return
	}
	failed := false
	if oi := findOpen(m.snap, n); oi != nil {
		failed = slices.Contains(oi.Labels, labels.ExecutorFailed)
	}
	if !failed {
		m.setToast(fmt.Sprintf("#%d has not failed; nothing to retry", n))
		return
	}
	m.confirmHold = &holdPrompt{Issue: n, Label: labels.ExecutorFailed, Release: true}
	m.status = ""
}

// selectedIssue is the issue the keys act on: the Do next card's item in view
// 5, the selected row of the issue list otherwise. 0 means none.
func (m Model) selectedIssue() int {
	if m.view == 6 {
		return m.ilSelected()
	}
	if m.view == 5 {
		items := calmItems(m.snap)
		if len(items) == 0 {
			return 0
		}
		return items[m.calmSelected(len(items))].Issue
	}
	return m.sel()
}

func (m *Model) move(d int) {
	if m.view == 5 {
		n := len(calmItems(m.snap))
		m.calmSel = min(max(m.calmSel+d, 0), max(n-1, 0))
		return
	}
	n := len(m.rows())
	if n == 0 {
		m.selected = 0
		return
	}
	m.selected += d
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected > n-1 {
		m.selected = n - 1
	}
}

// liftHint says how to lift a pause the UI does not own.
func liftHint(r controller.Reason) string {
	switch r {
	case controller.ReasonLabel:
		return "paused by the ard:pause label: remove it from the status issue"
	case controller.ReasonConfig:
		return "paused by config: set paused: false on main"
	case controller.ReasonLocalConfig:
		return "paused by local config: set paused: false in the working tree"
	default:
		return "paused by " + string(r) + ": fix the cause, p does not lift it"
	}
}

func (m *Model) pauseKey() {
	if m.ctl == nil {
		return
	}
	var other controller.Reason
	for _, p := range m.snap.Pause {
		switch p.Reason {
		case controller.ReasonPauseFile:
			m.confirmUnpause = true
			return
		case controller.ReasonPauseFileUnreadable:
			m.setToast("pause file path is unreadable: fix it by hand")
			return
		default:
			other = p.Reason
		}
	}
	if other != "" {
		m.setToast(liftHint(other))
		return
	}
	if err := m.ctl.Pause(); err != nil {
		m.setToast("pause failed: " + err.Error())
		return
	}
	m.setToast("paused (pause file written)")
}

func (m *Model) budgetKey(f func() (string, error)) {
	if m.ctl == nil {
		return
	}
	msg, err := f()
	if err != nil {
		msg = "budget: " + err.Error()
	}
	m.setToast(msg)
}

func (m *Model) slotKey(f func() (string, error)) {
	if m.ctl == nil {
		return
	}
	msg, err := f()
	if err != nil {
		msg = "slots: " + err.Error()
	}
	m.setToast(msg)
}
