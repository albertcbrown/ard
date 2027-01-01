package ui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
)

// StarterFile is an edited file the update leaves alone, with its starter diff.
type StarterFile struct {
	Path, Diff string
	// Locked marks a file that is always the human's (config.yaml, context docs).
	Locked bool
}

// StarterPreview is what the starter update would do.
type StarterPreview struct {
	Update, Create, Dropped []string
	Left                    []StarterFile
	// Existing, when set, says ard-init is already on the remote: nothing can
	// be proposed and this is the message to show.
	Existing string
	// NeedsAgentImage lists "<dir>/<name>" of proposed roles skipped until an
	// agent image is set.
	NeedsAgentImage []string
}

// StarterSource runs the starter_update action in `ard serve`.
type StarterSource interface {
	// StarterPreview computes the plan; it writes nothing.
	StarterPreview(ctx context.Context) (StarterPreview, error)
	// StarterConfirm proposes the update, replacing the edited files in replace with the starter, and returns the toast line.
	StarterConfirm(ctx context.Context, replace []string) (string, error)
}

// WithStarterUpdate enables the starter_update key.
func (m Model) WithStarterUpdate(s StarterSource) Model {
	m.starter = s
	return m
}

// starterDialog is the open confirm dialog.
type starterDialog struct {
	loading bool
	prev    StarterPreview
	err     string
	sel     int             // selected edited file
	diff    bool            // the selected file's diff is open
	top     int             // first visible diff line
	replace map[string]bool // edited files toggled to "replace with starter"
}

type starterPreviewMsg struct {
	prev StarterPreview
	err  error
}

type starterDoneMsg struct {
	line string
	err  error
}

// starterScreen is the screen whose keys the starter notice and hints name.
func (m Model) starterScreen() keymap.Screen {
	if m.cfgScreen {
		return keymap.ScreenConfig
	}
	return keymap.ScreenDashboard
}

// starterKey handles the starter_update key on the dashboard.
func (m *Model) starterKey() tea.Cmd {
	if m.starter == nil {
		return nil
	}
	if m.snap.Starter.Drifted == 0 {
		m.setToast("starter roles are up to date")
		return nil
	}
	if m.snap.Starter.BinaryOlder {
		m.setToast("ard binary is older than .ard/ard-init.lock; upgrade ard")
		return nil
	}
	if m.starterBusy {
		return nil
	}
	m.starterDlg = &starterDialog{loading: true}
	src := m.starter
	return func() tea.Msg {
		p, err := src.StarterPreview(context.Background())
		return starterPreviewMsg{prev: p, err: err}
	}
}

// starterDialogKey handles every key while the dialog is open.
func (m Model) starterDialogKey(key string) (Model, tea.Cmd) {
	d := m.starterDlg
	if d.diff {
		lines := strings.Split(d.prev.Left[d.sel].Diff, "\n")
		switch {
		case m.act(keymap.ScreenDashboard, key) == "move_down":
			d.top = min(d.top+1, max(len(lines)-1, 0))
		case m.act(keymap.ScreenDashboard, key) == "move_up":
			d.top = max(d.top-1, 0)
		default:
			d.diff, d.top = false, 0 // any other key closes the diff
		}
		return m, nil
	}
	if d.loading || d.err != "" || d.prev.Existing != "" {
		m.starterDlg = nil // nothing to apply: any key closes
		return m, nil
	}
	switch m.act(keymap.ScreenGlobal, key) {
	case "confirm":
		if d.loading || d.err != "" || d.prev.Existing != "" || m.starterBusy {
			m.starterDlg = nil
			return m, nil
		}
		m.starterDlg, m.starterBusy = nil, true
		m.status = "opening the starter update PR..."
		src := m.starter
		var rep []string
		for _, f := range d.prev.Left { // preview order, no duplicates
			if d.replace[f.Path] && !f.Locked {
				rep = append(rep, f.Path)
			}
		}
		return m, func() tea.Msg {
			line, err := src.StarterConfirm(context.Background(), rep)
			return starterDoneMsg{line: line, err: err}
		}
	case "open":
		if len(d.prev.Left) > 0 && !d.loading {
			d.diff, d.top = true, 0
		}
		return m, nil
	}
	switch m.act(keymap.ScreenDashboard, key) {
	case "starter_toggle":
		if d.loading || d.err != "" || d.prev.Existing != "" || len(d.prev.Left) == 0 || d.prev.Left[d.sel].Locked {
			return m, nil
		}
		if d.replace == nil {
			d.replace = map[string]bool{}
		}
		p := d.prev.Left[d.sel].Path
		d.replace[p] = !d.replace[p]
		return m, nil
	case "move_down":
		d.sel = min(d.sel+1, max(len(d.prev.Left)-1, 0))
		return m, nil
	case "move_up":
		d.sel = max(d.sel-1, 0)
		return m, nil
	}
	// Default No, but only esc, n and q cancel: a stray key must not lose the dialog.
	if m.act(keymap.ScreenGlobal, key) == "back" || m.act(keymap.ScreenGlobal, key) == "quit" || key == "n" {
		m.starterDlg = nil
		return m, nil
	}
	m.setToast("press " + m.gk("{confirm}") + " to apply or esc to cancel")
	return m, nil
}

func (m *Model) onStarterPreview(msg starterPreviewMsg) {
	d := m.starterDlg
	if d == nil {
		return
	}
	d.loading = false
	if msg.err != nil {
		d.err = Clean(msg.err.Error())
		return
	}
	d.prev = msg.prev
}

func (m *Model) onStarterDone(msg starterDoneMsg) {
	m.starterBusy = false
	m.status = ""
	if msg.err != nil {
		m.setToast("starter update failed: " + Clean(msg.err.Error()))
		return
	}
	line := Clean(msg.line)
	if strings.HasPrefix(line, "opened PR") { // only when a PR exists
		line += ". Merge it to apply. Nothing changes until it's merged."
	}
	m.setToast(line)
}

// starterNotice is the dashboard's notice lines for the starter drift.
func starterNotice(m Model, w int) []string {
	v := m.snap.Starter
	var out []string
	switch {
	case v.BinaryOlder:
		out = append(out, warnStyle.Render(Trunc("ard binary is older than .ard/ard-init.lock; upgrade ard", w)))
	case v.Proposed > 0 && v.Drifted > 0:
		out = append(out, dimStyle.Render(Trunc(fmt.Sprintf("update proposed in PR #%d", v.Proposed), w)))
	case v.Drifted > 0:
		line := fmt.Sprintf("starter roles: %d files behind (%d warnings)", v.Drifted, v.Warnings)
		if m.starter != nil {
			if k := m.keyLabel(m.starterScreen(), "starter_update"); k != "" {
				line += " — " + helpKey(k) + " to apply an update"
			}
		}
		out = append(out, dimStyle.Render(Trunc(line, w)))
		for _, s := range v.Warn {
			out = append(out, warnStyle.Render(Trunc("! "+Clean(s), w)))
		}
	}
	return out
}

// renderStarterDialog draws the confirm dialog as a full page.
func renderStarterDialog(m Model) []string {
	d, w := m.starterDlg, m.width
	row := func(s string) string { return Trunc(Clean(s), w) }
	rows := []string{warnStyle.Render(row("Apply the starter update (opens the ard-init PR)"))}
	if !d.loading && d.err == "" && d.prev.Existing == "" && !d.diff {
		for _, r := range d.prev.NeedsAgentImage {
			rows = append(rows, warnStyle.Render(row(r+" needs ARD_AGENT_IMAGE: skipped until set")))
		}
		for _, l := range wrapWords(m.starterActionLine(), w) {
			rows = append(rows, warnStyle.Render(row(l)))
		}
	}
	switch {
	case d.loading:
		return append(rows, "", dimStyle.Render("reading main..."))
	case d.err != "":
		return append(rows, "", row("failed: "+d.err))
	case d.prev.Existing != "":
		return append(rows, "", row(d.prev.Existing), dimStyle.Render("nothing is pushed"))
	}
	if d.diff {
		f := d.prev.Left[d.sel]
		rows = append(rows, "", row(f.Path+" (main against the starter)"))
		lines := strings.Split(f.Diff, "\n")
		for _, l := range lines[min(d.top, len(lines)):] {
			rows = append(rows, row(l))
		}
		return rows
	}
	section := func(title string, paths []string) {
		if len(paths) == 0 {
			return
		}
		rows = append(rows, "", row(fmt.Sprintf("%s (%d)", title, len(paths))))
		for _, p := range paths {
			rows = append(rows, row("  "+p))
		}
	}
	section("Files to update", d.prev.Update)
	section("New files", d.prev.Create)
	if len(d.prev.Left) > 0 {
		rows = append(rows, "", row(fmt.Sprintf("Edited, left alone (%d); %s views the starter diff", len(d.prev.Left), m.gk("{open}"))))
		for i, f := range d.prev.Left {
			mark := "  "
			if i == d.sel {
				mark = "> "
			}
			switch {
			case f.Locked:
				rows = append(rows, row(mark+f.Path+" (yours: not replaced by ard)"))
			case d.replace[f.Path]:
				rows = append(rows, warnStyle.Render(row(mark+"[replace] "+f.Path)))
			default:
				rows = append(rows, row(mark+f.Path))
			}
		}
	}
	section("No longer in the starter, left in place", d.prev.Dropped)
	k := d.replaceCount()
	line := fmt.Sprintf("Apply: %d files", len(d.prev.Update)+len(d.prev.Create)+k)
	if k > 0 {
		line += fmt.Sprintf(", replacing %d edited files with the starter", k)
	}
	rows = append(rows, "", row(line))
	return rows
}

// replaceCount is the number of toggled files.
func (d *starterDialog) replaceCount() int {
	n := 0
	for _, f := range d.prev.Left {
		if d.replace[f.Path] && !f.Locked {
			n++
		}
	}
	return n
}

func (m Model) starterFooter() string {
	d := m.starterDlg
	switch {
	case m.toast != "": // the stray-key hint replaces the hints while it is live
		return Clean(m.toast)
	case d.diff:
		return m.expandRow(keymap.ScreenDashboard, "{move_down}/{move_up} scroll  any other key closes the diff")
	case d.loading || d.err != "" || d.prev.Existing != "":
		return "any key closes"
	}
	return m.starterActionLine()
}

// starterActionLine names the apply key, shown at the top and bottom of the dialog.
func (m Model) starterActionLine() string {
	d := m.starterDlg
	n := len(d.prev.Update) + len(d.prev.Create) + d.replaceCount()
	line := fmt.Sprintf("{confirm}  apply: open the ard-init PR (%d files)", n)
	if len(d.prev.Left) > 0 {
		line += "   {open}  view diff"
		for _, f := range d.prev.Left {
			if !f.Locked {
				line += "   " + helpKey(m.keyLabel(keymap.ScreenDashboard, "starter_toggle")) + "  replace"
				break
			}
		}
	}
	return m.gk(line + "   esc  cancel")
}

// wrapWords splits s at its three-space action separators into lines no
// wider than w.
func wrapWords(s string, w int) []string {
	var out []string
	cur := ""
	for _, part := range strings.Split(s, "   ") {
		switch {
		case cur == "":
			cur = part
		case ansi.StringWidth(cur+"   "+part) <= w:
			cur += "   " + part
		default:
			out = append(out, cur)
			cur = part
		}
	}
	return append(out, cur)
}
