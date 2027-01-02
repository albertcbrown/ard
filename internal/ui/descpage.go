package ui

import (
	"fmt"

	"github.com/albertcbrown/ard/internal/keymap"

	tea "charm.land/bubbletea/v2"
)

// openDescPage opens the full-page Description reader at the source line the
// panel shows first.
func (m *Model) openDescPage() {
	body := detailBody(m.snap, m.detailIssue)
	src := sourceLine(body, descWidth(m.width), m.detailScroll)
	m.descFull = true
	m.descFullScroll = screenLine(body, m.width-4, src)
}

// descPageKey is the key handler of the full-page reader. Only the scroll
// keys, open, help, quit and the way back work; everything else is inert.
func (m Model) descPageKey(key string) (Model, tea.Cmd) {
	win := max(m.height-3+1-2, 1)
	n := len(m.descText(detailBody(m.snap, m.detailIssue), m.width-4))
	top := max(n-win, 0)
	move := func(d int) { m.descFullScroll = min(max(m.descFullScroll+d, 0), top) }
	switch m.act(keymap.ScreenIssueDetail, key) {
	case "back", "full_screen":
		m.descFull = false
	case "move_down":
		move(1)
	case "move_up":
		move(-1)
	case "page_down":
		move(max(win-1, 1))
	case "page_up":
		move(-max(win-1, 1))
	case "scroll_top":
		m.descFullScroll = 0
	case "scroll_bottom":
		m.descFullScroll = top
	case "open_browser":
		if m.open != nil {
			m.openURL(m.detailIssue, IssueURL(m.Repo, m.detailIssue))
		}
	case "help":
		m.help = true
	case "quit":
		m.confirmQuit = true
	}
	return m, nil
}

// renderDescPage draws the full-page reader: a title row and one heavy box
// that fills the rest (bodyH+1 rows).
func renderDescPage(m Model, bodyH int) []string {
	w, n := m.width, m.detailIssue
	g := mdGlyphs(m.ascii)
	title := detailTitle(m.snap, n, findOpen(m.snap, n))
	if c, ok := m.snap.ClosedIssue(n); ok && title == "" {
		title = c.Title
	}
	head := fmt.Sprintf("ard › %s › #%d", m.Repo, n)
	if title != "" {
		head += "  " + title
	}
	l1 := joinEnds(titleStyle.Render(Trunc(head, w-12)), dimStyle.Render(m.expandRow(keymap.ScreenIssueDetail, "esc back")), w)

	h := bodyH + 1
	all := m.descText(detailBody(m.snap, n), w-4)
	win := max(h-2, 1)
	scroll := min(max(m.descFullScroll, 0), max(len(all)-win, 0))
	t, right, lines := descWindow(all, scroll, win, g, true, m.ascii)
	boxed := make([]string, len(lines))
	for i, l := range lines {
		boxed[i] = " " + l
	}
	return append([]string{l1}, box(g.heavy, t, right, boxed, w, h)...)
}
