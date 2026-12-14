package ui

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// View 6 (Issue list): a table of open and recently closed issues with
// search, filters and sort. It reads only the snapshot.

// Issue list state filter values.
const (
	ilOpen = iota
	ilClosed
	ilAll
)

var ilStateNames = [3]string{"open", "closed", "all"}

// Sort columns of the issue list.
const (
	ilByNumber = iota
	ilByTitle
	ilByStatus
	ilByCost
	ilByUpdated
	ilSortCount
)

var ilSortNames = [ilSortCount]string{"#", "Title", "Status", "Cost", "Updated"}

// ilStatuses lists the status words in filter and sort order (attention first).
var ilStatusOrder = []string{
	snapshot.StatusRunning, snapshot.StatusNeedsYou, snapshot.StatusFailed, snapshot.StatusPending,
	snapshot.StatusWaiting, snapshot.StatusHeld, snapshot.StatusDone, snapshot.StatusClosed, snapshot.StatusNone,
}

// ilState is the per-view state of the issue list. The zero value is the
// default: open issues, number descending, no search, no filters.
type ilState struct {
	sel       int // selected row
	top       int // first visible row
	search    string
	searching bool // the search line has the keys
	bar       bool // the filter bar has the keys
	barSel    int
	statuses  map[string]bool
	label     string // exact label filter, "" for none
	state     int    // ilOpen, ilClosed or ilAll
	sort      int
	asc       bool // reverse of the default descending order
}

func statusRank(s string) int {
	if i := slices.Index(ilStatusOrder, s); i >= 0 {
		return i
	}
	return len(ilStatusOrder)
}

// matchIssue reports whether the issue passes the state, status and label
// filters and the search. The search is plain text, case-insensitive, over the
// cleaned title or body.
func matchIssue(is snapshot.ListedIssue, st ilState) bool {
	switch st.state {
	case ilOpen:
		if is.Closed {
			return false
		}
	case ilClosed:
		if !is.Closed {
			return false
		}
	}
	if len(st.statuses) > 0 && !st.statuses[is.Status] {
		return false
	}
	if st.label != "" {
		found := false
		for _, l := range is.Labels {
			if strings.EqualFold(Clean(l), st.label) {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	if q := strings.ToLower(Clean(st.search)); q != "" {
		if !strings.Contains(strings.ToLower(Clean(is.Title)), q) && !strings.Contains(strings.ToLower(Clean(is.Body)), q) {
			return false
		}
	}
	return true
}

// issueRows are the rows the list shows: filtered, then sorted. Rows with no
// cost sort last in both directions; ties go by number.
func issueRows(s snapshot.Snapshot, st ilState) []snapshot.ListedIssue {
	var out []snapshot.ListedIssue
	for _, is := range s.IssueList {
		if matchIssue(is, st) {
			out = append(out, is)
		}
	}
	cmp := func(a, b snapshot.ListedIssue) int {
		switch st.sort {
		case ilByTitle:
			return strings.Compare(strings.ToLower(Clean(a.Title)), strings.ToLower(Clean(b.Title)))
		case ilByStatus:
			return statusRank(a.Status) - statusRank(b.Status)
		case ilByCost:
			switch {
			case a.CostUSD == nil || b.CostUSD == nil:
				return 0
			case *a.CostUSD < *b.CostUSD:
				return -1
			case *a.CostUSD > *b.CostUSD:
				return 1
			}
			return 0
		case ilByUpdated:
			return a.UpdatedAt.Compare(b.UpdatedAt)
		}
		return a.Number - b.Number
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if st.sort == ilByCost && (a.CostUSD == nil) != (b.CostUSD == nil) {
			return a.CostUSD != nil
		}
		c := cmp(a, b)
		if c == 0 {
			return a.Number > b.Number
		}
		if st.asc {
			return c < 0
		}
		return c > 0
	})
	return out
}

func (m Model) ilRows() []snapshot.ListedIssue { return issueRows(m.snap, m.il) }

// ilSelected is the issue number of the selected row, 0 when none.
func (m Model) ilSelected() int {
	r := m.ilRows()
	if m.il.sel < 0 || m.il.sel >= len(r) {
		return 0
	}
	return r[m.il.sel].Number
}

// selectListIssue moves the selection to issue n, when it is listed.
func (m *Model) selectListIssue(n int) {
	for i, is := range m.ilRows() {
		if is.Number == n {
			m.il.sel = i
			return
		}
	}
	m.ilClamp()
}

func (m *Model) ilClamp() {
	m.il.sel = min(max(m.il.sel, 0), max(len(m.ilRows())-1, 0))
}

// ilLabels are the distinct cleaned labels of the listed issues, sorted.
func ilLabels(s snapshot.Snapshot) []string {
	seen := map[string]bool{}
	var out []string
	for _, is := range s.IssueList {
		for _, l := range is.Labels {
			if l = Clean(l); l != "" && !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	sort.Strings(out)
	return out
}

// ilBarItems are the rows of the filter bar: the statuses, then the labels.
func (m Model) ilBarItems() (statuses, lbls []string) {
	return ilStatusOrder, ilLabels(m.snap)
}

// issueListKey handles the keys of view 6 that differ from the other views.
// It reports whether it took the key and returns the command to run.
func (m *Model) issueListKey(k tea.KeyPressMsg) bool {
	key := k.String()
	if m.il.searching {
		switch key {
		case "enter":
			m.il.searching = false
		case "esc":
			m.il.searching, m.il.search = false, ""
		case "backspace":
			if r := []rune(m.il.search); len(r) > 0 {
				m.il.search = string(r[:len(r)-1])
			}
		default:
			if k.Text != "" && len([]rune(m.il.search)) < 200 {
				m.il.search += Clean(k.Text)
			}
		}
		m.il.sel, m.il.top = 0, 0
		return true
	}
	if m.il.bar {
		sts, lbls := m.ilBarItems()
		n := len(sts) + len(lbls)
		switch key {
		case "j", "down":
			m.il.barSel = min(m.il.barSel+1, n-1)
		case "k", "up":
			m.il.barSel = max(m.il.barSel-1, 0)
		case " ", "space", "enter", "x":
			if m.il.barSel < len(sts) {
				s := sts[m.il.barSel]
				if m.il.statuses == nil {
					m.il.statuses = map[string]bool{}
				}
				if m.il.statuses[s] {
					delete(m.il.statuses, s)
				} else {
					m.il.statuses[s] = true
				}
			} else if i := m.il.barSel - len(sts); i < len(lbls) {
				if m.il.label == lbls[i] {
					m.il.label = ""
				} else {
					m.il.label = lbls[i]
				}
			}
			m.il.sel, m.il.top = 0, 0
		case "c":
			m.il.statuses, m.il.label = nil, ""
			m.il.sel, m.il.top = 0, 0
		case "esc", "l", "q":
			m.il.bar = false
		}
		return true
	}
	switch m.act(keymap.ScreenIssueList, key) {
	case "move_down":
		m.il.sel++
	case "move_up":
		m.il.sel--
	case "page_down":
		m.il.sel += 10
	case "page_up":
		m.il.sel -= 10
	case "open":
		m.openDetail(m.ilSelected())
		return true
	case "search":
		m.il.searching = true
	case "back":
		if m.il.search != "" {
			m.il.search = ""
			m.il.sel, m.il.top = 0, 0
		}
		return true
	case "state_next":
		m.il.state = (m.il.state + 1) % 3
		m.il.sel, m.il.top = 0, 0
	case "state_prev":
		m.il.state = (m.il.state + 2) % 3
		m.il.sel, m.il.top = 0, 0
	case "filter_bar":
		m.il.bar, m.il.barSel = true, 0
	case "sort":
		m.il.sort = (m.il.sort + 1) % ilSortCount
	case "sort_reverse":
		m.il.asc = !m.il.asc
	case "needs_human", "hold", "retry", "approve":
		if n := m.ilSelected(); n > 0 {
			for _, is := range m.snap.IssueList {
				if is.Number == n && is.Closed {
					m.setToast(fmt.Sprintf("#%d is closed", n))
					return true
				}
			}
		}
		return false
	default:
		return false
	}
	m.ilClamp()
	return true
}

// ilFooter is the footer of view 6.
func (m Model) ilFooter() string {
	switch {
	case m.il.searching:
		return "type to search  enter keep  esc clear"
	case m.il.bar:
		return m.expandRow(keymap.ScreenIssueList, "{move_down}/{move_up} move  space toggle  c clear  esc close")
	}
	return m.expandRow(keymap.ScreenIssueList, "{move_down}/{move_up} move  {open} open  {search} search  {state_next} state  {filter_bar} filter  {sort} sort  {reload} reload  ? help")
}

// ilCol is one column of the table.
type ilCol struct {
	name  string
	sort  int // ilBy* it sorts on, -1 for none
	width int
	right bool
}

// ilLayout picks the columns and their widths for width w. # and Cost and
// Status are fixed; Labels and Assignee shrink with the width and drop below
// 100 (Assignee at 100, Labels at 90); Title takes what is left.
func ilLayout(rows []snapshot.ListedIssue, w int) []ilCol {
	num, cost, lab, asg := 3, 6, 6, 8
	for _, is := range rows {
		num = max(num, len(fmt.Sprint(is.Number))+1)
		cost = max(cost, ansi.StringWidth(ilCost(is)))
		lab = max(lab, ansi.StringWidth(ilLabelText(is)))
		asg = max(asg, ansi.StringWidth(ilAssignee(is)))
	}
	cols := []ilCol{{"#", ilByNumber, num, false}}
	var mid []ilCol
	if w >= 90 {
		mid = append(mid, ilCol{"Labels", -1, min(lab, max(w/5, 8)), false})
	}
	if w >= 100 {
		mid = append(mid, ilCol{"Assignee", -1, min(asg, max(w/9, 8)), false})
	}
	tail := []ilCol{{"Status", ilByStatus, 9, false}, {"Cost", ilByCost, cost, true}}
	used := 0
	for _, c := range append(append(cols, mid...), tail...) {
		used += c.width + 2
	}
	title := ilCol{"Title", ilByTitle, max(w-used, 4), false}
	out := append(cols, title)
	out = append(out, mid...)
	return append(out, tail...)
}

func ilCost(is snapshot.ListedIssue) string {
	if is.CostUSD == nil {
		return "-"
	}
	return fmt.Sprintf("$%.2f", *is.CostUSD)
}

func ilAssignee(is snapshot.ListedIssue) string {
	var out []string
	for _, a := range is.Assignees {
		if a = Clean(a); a != "" {
			out = append(out, a)
		}
	}
	if len(out) == 0 {
		return "-"
	}
	return strings.Join(out, ", ")
}

// ilLabelParts are the cleaned labels, plain ones first; the ard: prefix is
// stripped and dim reports it.
func ilLabelParts(is snapshot.ListedIssue) (names []string, dim []bool) {
	for _, pass := range []bool{false, true} {
		for _, l := range is.Labels {
			l = Clean(l)
			isArd := len(l) >= len(labels.Prefix) && strings.EqualFold(l[:len(labels.Prefix)], labels.Prefix)
			if isArd != pass || l == "" {
				continue
			}
			if isArd {
				l = l[len(labels.Prefix):]
			}
			names, dim = append(names, l), append(dim, isArd)
		}
	}
	return names, dim
}

func ilLabelText(is snapshot.ListedIssue) string {
	names, _ := ilLabelParts(is)
	if len(names) == 0 {
		return "-"
	}
	return strings.Join(names, ",")
}

// ilLabelCell draws the labels cut to w cells, ard: ones dimmed unless plain.
func ilLabelCell(is snapshot.ListedIssue, w int, plain bool) string {
	names, dim := ilLabelParts(is)
	if len(names) == 0 {
		return "-"
	}
	text := strings.Join(names, ",")
	if plain {
		return Trunc(text, w)
	}
	if ansi.StringWidth(text) > w {
		text = Trunc(text, w)
		// the cut text is drawn in one style: dim when it only has ard: labels
		allDim := !slices.Contains(dim, false)
		if allDim {
			return dimStyle.Render(text)
		}
		return text
	}
	var parts []string
	for i, n := range names {
		if dim[i] {
			n = dimStyle.Render(n)
		}
		parts = append(parts, n)
	}
	return strings.Join(parts, ",")
}

func statusStyled(s string) string {
	switch s {
	case snapshot.StatusRunning:
		return greenStyle.Render(s)
	case snapshot.StatusPending:
		return blueStyle.Render(s)
	case snapshot.StatusFailed:
		return redStyle.Render(s)
	case snapshot.StatusNeedsYou:
		return yellowStyle.Render(s)
	case snapshot.StatusNone, snapshot.StatusDone, snapshot.StatusClosed:
		return dimStyle.Render(s)
	}
	return s
}

// padCell cuts or pads a (possibly styled) cell to exactly w cells.
func padCell(s string, w int, right bool) string {
	s = ansi.Truncate(s, w, "…")
	pad := strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
	if right {
		return pad + s
	}
	return s + pad
}

// ilTitleLine is the view title with the filter chips.
func (m Model) ilTitleLine(shown, total int) string {
	st := m.il
	chips := []string{ilStateNames[st.state]}
	if len(st.statuses) > 0 {
		var ss []string
		for _, s := range ilStatusOrder {
			if st.statuses[s] {
				ss = append(ss, s)
			}
		}
		chips = append(chips, "status:"+strings.Join(ss, ","))
	}
	if st.label != "" {
		chips = append(chips, "label:"+Clean(st.label))
	}
	if st.search != "" || st.searching {
		c := "/" + Clean(st.search)
		if st.searching {
			c += "_"
		}
		chips = append(chips, c)
	}
	line := fmt.Sprintf("Issue list · %d of %d", shown, total)
	for _, c := range chips {
		line += " [" + c + "]"
	}
	if !m.snap.OpenAsOf.IsZero() {
		line += " · as of " + tz().ShortSec(m.snap.OpenAsOf)
	}
	return line
}

// renderIssueList draws view 6 into exactly h rows of width w.
func renderIssueList(m Model, w, h int) []string {
	if m.il.bar {
		return ilBarRows(m, w, h)
	}
	rows := m.ilRows()
	sel := min(max(m.il.sel, 0), max(len(rows)-1, 0))
	out := []string{headStyle.Render(Trunc(m.ilTitleLine(len(rows), len(m.snap.IssueList)), w))}
	cols := ilLayout(rows, w)
	arrow := glyph(m.ascii, "↓", "v")
	if m.il.asc {
		arrow = glyph(m.ascii, "↑", "^")
	}
	var hdr []string
	for _, c := range cols {
		name := c.name
		if c.sort == m.il.sort {
			name += " " + arrow
		}
		hdr = append(hdr, padCell(dimStyle.Render(name), c.width, c.right))
	}
	out = append(out, strings.Join(hdr, "  "))
	room := max(h-len(out), 0)
	if len(rows) == 0 {
		msg := "no issues match"
		if len(m.snap.IssueList) == 0 {
			msg = "no issues yet"
		}
		return append(out, dimStyle.Render(" "+msg))
	}
	top := m.il.top
	if sel < top {
		top = sel
	}
	if sel >= top+room {
		top = sel - room + 1
	}
	for i := top; i < len(rows) && i < top+room; i++ {
		is := rows[i]
		plain := i == sel
		var cells []string
		for _, c := range cols {
			var s string
			switch c.name {
			case "#":
				s = fmt.Sprintf("#%d", is.Number)
			case "Title":
				s = Trunc(is.Title, c.width)
			case "Labels":
				s = ilLabelCell(is, c.width, plain)
			case "Assignee":
				s = Trunc(ilAssignee(is), c.width)
			case "Status":
				s = is.Status
				if !plain {
					s = statusStyled(s)
				}
			case "Cost":
				s = ilCost(is)
			}
			cells = append(cells, padCell(s, c.width, c.right))
		}
		line := strings.Join(cells, "  ")
		if plain {
			line = selStyle.Render(line)
		}
		out = append(out, line)
	}
	return out
}

// ilBarRows draws the filter bar: statuses, then the labels present.
func ilBarRows(m Model, w, h int) []string {
	sts, lbls := m.ilBarItems()
	out := []string{headStyle.Render(Trunc("Filter · space toggles, c clears, esc closes", w))}
	var items []string
	for _, s := range sts {
		items = append(items, checkbox(m.il.statuses[s])+" status: "+s)
	}
	for _, l := range lbls {
		items = append(items, checkbox(m.il.label == l)+" label: "+l)
	}
	room := max(h-1, 1)
	top := max(m.il.barSel-room+1, 0)
	for i := top; i < len(items) && i < top+room; i++ {
		line := Trunc(" "+items[i], w)
		if i == m.il.barSel {
			line = selStyle.Render(line)
		}
		out = append(out, line)
	}
	return out
}

func checkbox(on bool) string {
	if on {
		return "[x]"
	}
	return "[ ]"
}
