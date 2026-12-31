package ui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
)

// The operator pane is a placeholder in this slice: a dock under the current
// screen with an empty conversation area and an input line. Nothing is sent.

const (
	operatorMaxInput  = 4000
	operatorOffToast  = "operator is off (ui.operator: off)"
	operatorHintTitle = "operator"
)

// operatorState is the pane's state. The zero value is "no pane".
type operatorState struct {
	on      bool   // ui.operator is on and WithOperator was called
	persona bool   // .ard/agents/main exists
	focus   bool   // the input has the keyboard
	zoom    bool   // the pane fills the screen
	text    []rune // unsent input
	cur     int    // cursor position in text, in runes
	off     bool   // ui.operator is off: no pane, z and : only say so
}

// WithOperator enables the operator dock. persona says whether
// .ard/agents/main exists; without it the pane shows the ard init hint.
func (m Model) WithOperator(persona bool) Model {
	m.op.on, m.op.persona = true, persona
	m.relayout()
	return m
}

// WithOperatorOff marks ui.operator as off: no pane, and z and : only say so.
func (m Model) WithOperatorOff() Model {
	m.op = operatorState{off: true}
	m.relayout()
	return m
}

// dockRows is the number of rows the operator pane takes on a terminal of
// t rows and w columns.
func dockRows(t, w int) int {
	switch {
	case w < minWidth || t <= minHeight:
		return 0
	case t < 20:
		return 1
	}
	return max(8, t*30/100)
}

// relayout sets m.height to the rows above the dock and settles the pane
// state after a resize.
func (m *Model) relayout() {
	t := m.termHeight
	if !m.op.on || t <= 0 {
		if t > 0 {
			m.height = t
		}
		return
	}
	d := dockRows(t, m.width)
	m.height = t - d
	switch {
	case d == 0:
		m.op.focus, m.op.zoom = false, false
	case d == 1 && m.op.focus:
		m.op.zoom = true
	}
}

// opDock is the dock height for the current size; 0 when there is no pane.
func (m Model) opDock() int {
	if !m.op.on || m.termHeight <= 0 {
		return 0
	}
	return dockRows(m.termHeight, m.width)
}

// opScreen is the keymap scope of the screen in effect.
func (m Model) opScreen() keymap.Screen {
	switch {
	case m.cfgScreen:
		return keymap.ScreenConfig
	case m.ctlLog:
		return keymap.ScreenLog
	case m.jobPage:
		return keymap.ScreenJob
	case m.scPage:
		return keymap.ScreenScanner
	case m.detail:
		return keymap.ScreenIssueDetail
	}
	return m.viewScreen()
}

func (m Model) opKey(name string) string {
	k := m.keyLabel(m.opScreen(), name)
	if k == "" {
		k = m.keyLabel(keymap.ScreenGlobal, name)
	}
	return k
}

// opPrompt reports whether a y/N prompt is pending.
func (m Model) opPrompt() bool {
	return m.confirmQuit || m.confirmUnpause || m.confirmApprove != nil || m.confirmRunNow != nil || m.confirmHold != nil
}

// operatorGlobalKey handles the unfocused z and : keys, and the key filter
// of a zoomed pane. handled is false when the key is not for the pane.
func (m Model) operatorGlobalKey(key string) (Model, bool) {
	if m.help || m.starterDlg != nil || m.opPrompt() {
		return m, false
	}
	a := m.act(m.opScreen(), key)
	if !m.op.on {
		if !m.op.off {
			return m, false // no operator wiring: the keys are not special
		}
		if a == "operator_zoom" || a == "operator_focus" {
			m.setToast(operatorOffToast)
			return m, true
		}
		return m, false
	}
	if m.opDock() == 0 {
		return m, a == "operator_zoom" || a == "operator_focus"
	}
	if m.op.zoom {
		switch {
		case a == "operator_zoom" || a == "back":
			m.op.zoom = false
		case a == "operator_focus":
			m.op.focus = true
		case a == "help":
			m.help = true
		case a == "quit":
			m.confirmQuit = true
		}
		return m, true // no key acts on the hidden screen
	}
	switch a {
	case "operator_zoom":
		m.op.zoom = true
		return m, true
	case "operator_focus":
		m.op.focus = true
		if m.opDock() == 1 {
			m.op.zoom = true
		}
		return m, true
	}
	return m, false
}

// operatorKey is the focused input: it takes every key.
func (m Model) operatorKey(k tea.KeyPressMsg) Model {
	text := slices.Clone(m.op.text)
	cur := min(m.op.cur, len(text))
	switch key := k.String(); key {
	case "esc":
		m.op.focus, m.op.zoom = false, false
		return m
	case "backspace":
		if cur > 0 {
			text = slices.Delete(text, cur-1, cur)
			cur--
		}
	case "delete":
		if cur < len(text) {
			text = slices.Delete(text, cur, cur+1)
		}
	case "left":
		cur = max(cur-1, 0)
	case "right":
		cur = min(cur+1, len(text))
	case "home":
		cur = 0
	case "end":
		cur = len(text)
	case "ctrl+u":
		text, cur = nil, 0
	case "space":
		text, cur = opInsert(text, cur, []rune{' '})
	default:
		if k.Text != "" {
			text, cur = opInsert(text, cur, []rune(Clean(k.Text)))
		}
	}
	m.op.text, m.op.cur = text, cur
	return m
}

// opInsert inserts r at cur, keeping the input within the cap.
func opInsert(text []rune, cur int, r []rune) ([]rune, int) {
	if room := operatorMaxInput - len(text); len(r) > room {
		r = r[:max(room, 0)]
	}
	text = slices.Insert(text, cur, r...)
	return text, cur + len(r)
}

// operatorPaste puts pasted text in the focused input.
func (m Model) operatorPaste(s string) Model {
	s = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(s)
	text := slices.Clone(m.op.text)
	m.op.text, m.op.cur = opInsert(text, min(m.op.cur, len(text)), []rune(Clean(s)))
	return m
}

// opRule is the pane's title row.
func (m Model) opRule(w int) string {
	hints := m.opKey("operator_focus") + " type  " + m.opKey("operator_zoom") + " zoom"
	switch {
	case m.op.focus:
		hints = "esc back"
	case m.op.zoom:
		hints = m.opKey("operator_focus") + " type  " + m.opKey("operator_zoom") + " restore"
	}
	bar := "─"
	if m.ascii {
		bar = "-"
	}
	left := strings.Repeat(bar, 2) + " " + operatorHintTitle + " "
	right := " " + hints + " " + strings.Repeat(bar, 2)
	fill := w - ansi.StringWidth(left) - ansi.StringWidth(right)
	if fill < 1 {
		right = ""
		fill = w - ansi.StringWidth(left)
	}
	return dimStyle.Render(left + strings.Repeat(bar, max(fill, 0)) + right)
}

const personaHint = "operator: run `ard init` to add the operator persona"

// opInputRow is the input row: prefix, text and cursor, scrolled sideways.
func (m Model) opInputRow(w int) string {
	const prefix = "> "
	room := max(w-len(prefix), 1)
	cursor := "█"
	if m.ascii {
		cursor = "_"
	}
	text := m.op.text
	if !m.op.focus {
		if len(text) == 0 {
			return prefix + dimStyle.Render(m.opKey("operator_focus")+" to type")
		}
		return prefix + Trunc(string(text), room)
	}
	cur := min(m.op.cur, len(text))
	if len(text) == 0 {
		return prefix + cursor + dimStyle.Render(Trunc("ask the operator (esc to leave)", max(room-1, 0)))
	}
	// Show a window of the text that holds the cursor; one cell is the cursor.
	avail := max(room-1, 1)
	start := 0
	if cur > avail {
		start = cur - avail
	}
	end := min(len(text), start+avail)
	before, after := string(text[start:cur]), string(text[cur:end])
	return prefix + before + cursor + after
}

// opPaneRows draws the pane in exactly n rows (n >= 1).
func (m Model) opPaneRows(n, w int) []string {
	if n == 1 {
		left := operatorHintTitle
		if !m.op.persona {
			left = personaHint
		}
		right := m.opKey("operator_focus") + " open  " + m.opKey("operator_zoom") + " zoom"
		if ansi.StringWidth(left)+2+ansi.StringWidth(right) > w {
			right = ""
		}
		return []string{dimStyle.Render(joinEnds(Trunc(left, w), right, w))}
	}
	rows := []string{m.opRule(w)}
	conv := n - 2
	var body []string
	if !m.op.persona {
		body = strings.Split(ansi.Wrap(personaHint, max(w, 1), " "), "\n")
	} else if fr := m.feedRows(w); len(fr) > 0 {
		// The newest feed lines, already dim; the hint shows instead when there is no persona.
		if len(fr) > conv {
			fr = fr[len(fr)-conv:]
		}
		rows = append(rows, fr...)
		for i := len(fr); i < conv; i++ {
			rows = append(rows, "")
		}
		return append(rows, m.opInputRow(w))
	}
	for i := 0; i < conv; i++ {
		l := ""
		if i < len(body) {
			l = dimStyle.Render(body[i])
		}
		rows = append(rows, l)
	}
	return append(rows, m.opInputRow(w))
}

// opFooter is the row under a zoomed pane.
func (m Model) opZoomFooter() string {
	switch {
	case m.confirmQuit:
		return m.gk("quit? {confirm}/n")
	case m.toast != "":
		return Clean(m.toast)
	case m.status != "":
		return Clean(m.status)
	case m.op.focus:
		return opFocusFooter
	}
	return "esc restore  " + m.gk("{help} help  {quit} quit")
}

const opFocusFooter = "typing to the operator  esc back  ctrl+c stop"

// opHint is the footer hint of the screens, with the effective keys.
func (m Model) opHint() string {
	return m.opKey("operator_focus") + " operator  " + m.opKey("operator_zoom") + " zoom"
}

// opFooterHeld reports whether a prompt, toast or status owns the footer row.
func (m Model) opFooterHeld() bool {
	return m.opPrompt() || m.toast != "" || m.status != ""
}

// withOpHint adds the operator hint at the right of footer f (a row of w
// cells). The screen's own hints give way first, whole items from the right;
// the help and quit items stay. The hint is dropped if it still does not fit.
// A prompt, toast or status keeps the whole row.
func (m Model) withOpHint(f string, w int) string {
	if !m.op.on || m.help || m.starterDlg != nil || m.opDock() == 0 || m.opFooterHeld() {
		return f
	}
	if m.op.focus {
		return opFocusFooter
	}
	hint := m.opHint()
	items := strings.Split(f, "  ")
	if strings.TrimSpace(f) == "" {
		items = nil
	}
	protected := func(s string) bool {
		return strings.HasPrefix(s, "?") || strings.Contains(s, "quit")
	}
	for len(items) > 0 && ansi.StringWidth(strings.Join(items, "  "))+2+ansi.StringWidth(hint) > w {
		cut := -1
		for i := len(items) - 1; i >= 0; i-- {
			if !protected(items[i]) {
				cut = i
				break
			}
		}
		if cut < 0 {
			return f // cannot make room: drop the hint
		}
		items = slices.Delete(items, cut, cut+1)
	}
	left := strings.Join(items, "  ")
	gap := w - ansi.StringWidth(left) - ansi.StringWidth(hint)
	if gap < 1 {
		return f
	}
	return left + strings.Repeat(" ", gap) + hint
}
