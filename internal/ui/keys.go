package ui

import (
	"fmt"
	"os/exec"
	"runtime"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/labels"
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
		m.setToast("could not open the browser: " + Clean(err.Error()))
		return
	}
	m.setToast(fmt.Sprintf("opened #%d in the browser", n))
}

func (m Model) handleKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	key := k.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.view == 6 && (m.il.searching || m.il.bar) && !m.cfgScreen && !m.help && !m.detail && !m.jobPage && !m.scPage &&
		!m.confirmQuit && m.confirmHold == nil && m.confirmApprove == nil && m.confirmRunNow == nil && !m.confirmUnpause {
		m.issueListKey(k) // search and the filter bar swallow every key: q and digits are text
		return m, nil
	}
	if key == "r" || key == "ctrl+l" {
		return m, tea.ClearScreen // redraw only: confirms and selection stay
	}
	if m.cfgScreen {
		if m.help { // help drawn over the config screen
			if key == "?" || key == "esc" {
				m.help = false
			}
			return m, nil
		}
		switch key {
		case "?":
			m.help = true
		case "c", "esc":
			m.cfgScreen, m.cfgTop = false, 0
		case "j", "down":
			m.cfgTop = min(m.cfgTop+1, m.cfgMaxTop())
		case "k", "up":
			m.cfgTop = max(m.cfgTop-1, 0)
		}
		return m, nil // every other key is inert here
	}
	if m.help {
		if key == "?" || key == "esc" {
			m.help = false
		}
		return m, nil
	}
	if m.confirmQuit {
		if key == "y" || key == "enter" {
			return m, tea.Quit
		}
		m.confirmQuit = false
		return m, nil
	}
	if m.confirmUnpause {
		m.confirmUnpause = false
		if key == "y" || key == "enter" {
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
		if key != "y" || m.approve == nil {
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
		if key != "y" || m.runNow == nil {
			return m, nil // default No: every other key cancels
		}
		return m, m.runNowCmd("scanner", p.Name)
	}
	if it := m.confirmHold; it != nil {
		m.confirmHold = nil
		if key != "y" || m.hold == nil {
			return m, nil // default No: every other key cancels
		}
		n, label, release, run := it.Issue, it.Label, it.Release, m.hold
		m.status = fmt.Sprintf("updating #%d...", n)
		return m, func() tea.Msg {
			line, err := run(n, label, release)
			return holdDoneMsg{n: n, label: label, release: release, line: line, err: err}
		}
	}
	if m.jobPage {
		return m.jobKey(key)
	}
	if m.scPage {
		return m.scannerKey(key)
	}
	if m.detail {
		switch key {
		case "h":
			m.holdKey(m.detailIssue, labels.NeedsHuman)
		case "H":
			m.holdKey(m.detailIssue, labels.Hold)
		case "t":
			m.retryKey(m.detailIssue)
		case "esc":
			m.closeDetail()
		case "o":
			if m.open != nil {
				_ = m.open(IssueURL(m.Repo, m.detailIssue))
			}
		case "j":
			m.nextBlocked(1)
		case "k":
			m.nextBlocked(-1)
		case "down":
			m.detailJobMove(1)
		case "up":
			m.detailJobMove(-1)
		case "pgdown", "ctrl+d":
			m.detailScrollBy(5)
		case "pgup", "ctrl+u":
			m.detailScrollBy(-5)
		case "enter":
			return m, m.openJob()
		case "?":
			m.help = true
		case "c":
			m.cfgScreen, m.cfgTop = true, 0
		case "q":
			m.confirmQuit = true
		}
		return m, nil // R, U, views and the rest are inert here
	}
	if m.view == 2 && key == "n" {
		return m, m.stageWake()
	}
	if key == "R" && (m.view == 2 || m.view == 6) {
		return m, m.reloadKey()
	}
	if m.view == 2 && key == "/" { // search lives on the issue list
		m.view, m.il.searching = 6, true
		return m, nil
	}
	if m.view == 6 && m.issueListKey(k) {
		return m, nil
	}
	if m.view == 2 && m.stageKey(key) {
		return m, nil
	}
	if m.view == 4 {
		switch key {
		case "j", "down":
			m.tlMove(1)
			return m, nil
		case "k", "up":
			m.tlMove(-1)
			return m, nil
		case "enter":
			m.tlWhy = !m.tlWhy && len(tlItems(m.snap)) > 0
			return m, nil
		case "esc":
			m.tlWhy = false
			return m, nil
		}
	}
	if m.view == 3 && m.logKeyPress(key) {
		return m, nil
	}
	if key == "n" && m.view == 1 && m.focus == boxTick {
		return m, m.runNowKey()
	}
	if key == "enter" && m.view == 1 && m.focus == boxTick {
		if cmd, ok := m.openScanner(); ok {
			return m, cmd
		}
	}
	if m.view == 1 && m.dashKey(key) {
		return m, nil
	}
	switch key {
	case "1", "2", "3", "4", "5", "6":
		m.view = int(key[0] - '0')
	case "tab":
		m.view = m.view%6 + 1
	case "shift+tab":
		m.view = (m.view+4)%6 + 1
	case "p":
		m.pauseKey()
	case "+", "=":
		m.slotKey(func() (string, error) { return m.ctl.SlotUp() })
	case "-", "_":
		m.slotKey(func() (string, error) { return m.ctl.SlotDown() })
	case "h":
		m.holdKey(m.selectedIssue(), labels.NeedsHuman)
	case "H":
		m.holdKey(m.selectedIssue(), labels.Hold)
	case "t":
		m.retryKey(m.selectedIssue())
	case "a":
		if n := m.selectedIssue(); m.approve != nil && n > 0 {
			for _, q := range m.snap.Queue {
				if q.Issue == n && n > 0 {
					q := q
					m.confirmApprove = &q
					m.status = ""
					break
				}
			}
		}
	case "?":
		m.help = !m.help
	case "c":
		m.cfgScreen, m.cfgTop = true, 0
	case "j", "down":
		m.move(1)
	case "k", "up":
		m.move(-1)
	case "o":
		if n := m.selectedIssue(); n > 0 && m.open != nil {
			m.openURL(n, IssueURL(m.Repo, n))
		}
	case "[":
		if m.view == 3 {
			m.tab = (m.tab + len(detailTabs) - 1) % len(detailTabs)
		}
	case "]":
		if m.view == 3 {
			m.tab = (m.tab + 1) % len(detailTabs)
		}
	case "enter":
		switch {
		case m.view == 5:
			m.calmOpen = !m.calmOpen
		default:
			m.openDetail(m.sel())
		}
	case "esc":
		m.calmOpen = false
	case "q":
		m.confirmQuit = true
	}
	return m, nil
}

// holdKey opens the hold or release prompt for issue n and label: release
// when the issue carries the label, hold when it does not.
func (m *Model) holdKey(n int, label string) {
	if m.hold == nil || n <= 0 {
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
	if m.hold == nil || n <= 0 {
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
