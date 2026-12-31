package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// opModel is a model with the dock on, sized through a WindowSizeMsg.
func opModel(w, h int, persona bool) Model {
	m := model(w, h, fixed()).WithOperator(persona)
	nm, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return nm.(Model)
}

func resize(m Model, w, h int) Model {
	nm, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return nm.(Model)
}

func typeKeys(m Model, s string) Model {
	for _, r := range s {
		nm, _ := m.handleKey(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = nm
	}
	return m
}

func special(m Model, code rune) Model {
	nm, _ := m.handleKey(tea.KeyPressMsg{Code: code})
	return nm
}

func opRows(m Model) []string { return strings.Split(ansi.Strip(Render(m)), "\n") }

func TestOperatorDockGoldens(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {160, 40}, {80, 16}} {
		w, h := sz[0], sz[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			m := opModel(w, h, true)
			out := Render(m)
			checkFrame(t, out, w, h)
			got := ansi.Strip(out) + "\n"
			p := filepath.Join("testdata", fmt.Sprintf("operator-%dx%d.golden", w, h))
			if *update {
				if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("frame differs from %s:\n%s", p, got)
			}
		})
	}
}

func TestOperatorDockRows(t *testing.T) {
	for _, c := range []struct{ w, h, want int }{
		{80, 24, 8}, {120, 40, 12}, {160, 40, 12}, {80, 20, 8}, {80, 19, 1}, {80, 16, 1}, {80, 9, 1}, {80, 8, 0}, {19, 24, 0},
	} {
		if got := dockRows(c.h, c.w); got != c.want {
			t.Errorf("dockRows(%d,%d) = %d, want %d", c.h, c.w, got, c.want)
		}
	}
	m := opModel(80, 24, true)
	if m.height != 16 {
		t.Errorf("screen height = %d, want 16", m.height)
	}
	if rows := opRows(m); !strings.HasPrefix(rows[16], "── operator ") {
		t.Errorf("pane title row = %q", rows[16])
	}
	for _, sz := range [][2]int{{80, 8}, {19, 24}} {
		out := Render(opModel(sz[0], sz[1], true))
		if strings.Contains(out, "operator") && sz[1] != 8 {
			t.Errorf("%v: pane drawn: %q", sz, out)
		}
		checkFrame(t, out, sz[0], sz[1])
	}
}

func TestOperatorPersonaHint(t *testing.T) {
	const hint = "run `ard init` to add the operator persona"
	for _, sz := range [][2]int{{80, 24}, {80, 16}} {
		if out := ansi.Strip(Render(opModel(sz[0], sz[1], false))); !strings.Contains(out, hint) {
			t.Errorf("%v: no hint", sz)
		}
		if out := ansi.Strip(Render(opModel(sz[0], sz[1], true))); strings.Contains(out, "ard init") {
			t.Errorf("%v: hint with persona", sz)
		}
	}
	m := pressKey(opModel(80, 24, false), "z")
	if out := ansi.Strip(Render(m)); !strings.Contains(out, hint) {
		t.Error("zoomed pane lost the hint")
	}
}

func TestOperatorFocusTypesEverything(t *testing.T) {
	m := opModel(80, 24, true)
	view, sel := m.view, m.selected
	m = pressKey(m, ":")
	if !m.op.focus {
		t.Fatal(": does not focus")
	}
	m = typeKeys(m, "q?z1 ")
	if string(m.op.text) != "q?z1 " || m.confirmQuit || m.help || m.view != view || m.op.zoom {
		t.Fatalf("text=%q quit=%v help=%v view=%d zoom=%v", string(m.op.text), m.confirmQuit, m.help, m.view, m.op.zoom)
	}
	for _, c := range []rune{tea.KeyEnter, tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown} {
		m = special(m, c)
	}
	if string(m.op.text) != "q?z1 " || m.selected != sel || !m.op.focus {
		t.Fatalf("inert keys changed state: %q", string(m.op.text))
	}
	if rows := opRows(m); !strings.Contains(rows[23], "> q?z1 █") || !strings.HasPrefix(rows[15], "typing to the operator  esc back  ctrl+c stop") {
		t.Errorf("focused frame:\n%s", strings.Join(rows[14:], "\n"))
	}
	m = special(m, tea.KeyEscape)
	if m.op.focus || string(m.op.text) != "q?z1 " {
		t.Fatal("esc must unfocus and keep the text")
	}
	if rows := opRows(m); !strings.Contains(rows[23], "> q?z1") {
		t.Errorf("text lost: %q", rows[23])
	}
	m = pressKey(m, ":")
	if _, cmd := m.handleKey(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}); cmd == nil {
		t.Error("ctrl+c must still quit")
	}
}

func TestOperatorInputEditing(t *testing.T) {
	m := pressKey(opModel(80, 24, true), ":")
	m = typeKeys(m, "abc")
	m = special(m, tea.KeyLeft)
	m = typeKeys(m, "X")
	if string(m.op.text) != "abXc" {
		t.Fatalf("insert: %q", string(m.op.text))
	}
	m = special(m, tea.KeyBackspace)
	m = special(m, tea.KeyHome)
	m = special(m, tea.KeyDelete)
	if string(m.op.text) != "bc" {
		t.Fatalf("edit: %q", string(m.op.text))
	}
	m = special(m, tea.KeyEnd)
	m = typeKeys(m, strings.Repeat("y", 40))
	checkFrame(t, Render(m), 80, 24)
	nm, _ := m.handleKey(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	if len(nm.op.text) != 0 {
		t.Error("ctrl+u does not clear")
	}
}

func TestOperatorPaste(t *testing.T) {
	m := pressKey(opModel(80, 24, true), ":")
	nm, _ := m.Update(tea.PasteMsg{Content: "a\nb\tc\r\nd"})
	m = nm.(Model)
	if string(m.op.text) != "a b c d" {
		t.Fatalf("paste = %q", string(m.op.text))
	}
	nm, _ = m.Update(tea.PasteMsg{Content: strings.Repeat("x", 5000)})
	if n := len(nm.(Model).op.text); n != operatorMaxInput {
		t.Fatalf("len = %d, want %d", n, operatorMaxInput)
	}
	// Unfocused, a paste goes nowhere.
	m = special(m, tea.KeyEscape)
	nm, _ = m.Update(tea.PasteMsg{Content: "zzz"})
	if string(nm.(Model).op.text) != "a b c d" {
		t.Error("unfocused paste changed the input")
	}
}

func TestOperatorZoom(t *testing.T) {
	for v := 1; v <= 6; v++ {
		m := opModel(80, 24, true)
		m.view = v
		m.selected = 2
		before := Render(m)
		m = pressKey(m, "z")
		if !m.op.zoom {
			t.Fatalf("view %d: z does not zoom", v)
		}
		out := Render(m)
		checkFrame(t, out, 80, 24)
		rows := strings.Split(ansi.Strip(out), "\n")
		if !strings.HasPrefix(rows[0], "── operator ") || !strings.HasPrefix(rows[23], "esc restore  ? help  q quit") {
			t.Fatalf("view %d zoomed frame:\n%s", v, ansi.Strip(out))
		}
		for _, k := range []string{"2", "j", "tab", "enter", "p", "a", "c", "n"} {
			m = pressKey(m, k)
		}
		if m.view != v || m.selected != 2 || m.cfgScreen || m.detail || m.confirmApprove != nil || !m.op.zoom {
			t.Fatalf("view %d: a key acted on the hidden screen", v)
		}
		m = pressKey(m, "z")
		if m.op.zoom || Render(m) != before {
			t.Fatalf("view %d: z does not restore the screen", v)
		}
		m = pressKey(m, "z")
		m = special(m, tea.KeyEscape)
		if m.op.zoom || Render(m) != before {
			t.Fatalf("view %d: esc does not restore the screen", v)
		}
	}
}

func TestOperatorZoomedKeys(t *testing.T) {
	m := pressKey(opModel(80, 24, true), "z")
	if m = pressKey(m, "?"); !m.help {
		t.Fatal("? does not open help while zoomed")
	}
	m = pressKey(m, "?")
	if m = pressKey(m, "q"); !m.confirmQuit {
		t.Fatal("q does not ask to quit while zoomed")
	}
	if got := opRows(m)[23]; !strings.HasPrefix(got, "quit? y/n") {
		t.Fatalf("footer = %q", got)
	}
	m = pressKey(m, "n")
	if m = pressKey(m, ":"); !m.op.focus || !m.op.zoom {
		t.Fatal(": does not focus the zoomed pane")
	}
	if got := opRows(m)[23]; !strings.HasPrefix(got, "typing to the operator") {
		t.Fatalf("focused footer = %q", got)
	}
	m = special(m, tea.KeyEscape)
	if m.op.zoom || m.op.focus {
		t.Fatal("esc must unfocus and restore")
	}
}

func TestOperatorCollapsedAndResize(t *testing.T) {
	m := opModel(80, 16, true)
	if rows := opRows(m); !strings.HasPrefix(rows[15], "operator") || !strings.HasSuffix(strings.TrimRight(rows[15], " "), ": open  z zoom") {
		t.Fatalf("collapsed line = %q", rows[15])
	}
	if m = pressKey(m, ":"); !m.op.zoom || !m.op.focus {
		t.Fatal(": on a one-line pane must zoom and focus")
	}
	m = resize(special(m, tea.KeyEscape), 80, 24)
	m = pressKey(m, ":")
	if m.op.zoom || !m.op.focus {
		t.Fatal("docked pane must only focus")
	}
	m = resize(m, 80, 16)
	if !m.op.zoom || !m.op.focus {
		t.Fatal("a resize that collapses a focused pane must zoom it")
	}
	m = resize(m, 80, 8)
	if m.op.zoom || m.op.focus || m.height != 8 {
		t.Fatalf("dock removed: zoom=%v focus=%v height=%d", m.op.zoom, m.op.focus, m.height)
	}
	if m = pressKey(m, "z"); m.op.zoom {
		t.Error("z zooms with no pane")
	}
}

func TestOperatorKeysAreTextInBars(t *testing.T) {
	m := opModel(120, 40, true)
	m.view = 6
	m = pressKey(m, "/")
	m = typeKeys(m, "z:")
	if m.il.search != "z:" || m.op.zoom || m.op.focus {
		t.Fatalf("search = %q zoom=%v focus=%v", m.il.search, m.op.zoom, m.op.focus)
	}
	m = special(m, tea.KeyEscape)
	m.help = true
	m = pressKey(m, "z")
	m = pressKey(m, ":")
	if m.op.zoom || m.op.focus {
		t.Error("z or : acted on the help overlay")
	}
	m.help = false
	m.confirmQuit = true
	m = pressKey(m, "z")
	if m.op.zoom || m.confirmQuit {
		t.Error("z must cancel a prompt, not zoom")
	}
}

func TestOperatorOnEveryScreenFocus(t *testing.T) {
	for _, set := range []func(*Model){
		func(m *Model) { m.view = 1 }, func(m *Model) { m.view = 4 }, func(m *Model) { m.view = 6 },
		func(m *Model) { m.cfgScreen = true }, func(m *Model) { m.detail, m.detailIssue = true, 1 },
	} {
		m := opModel(100, 30, true)
		set(&m)
		m = pressKey(m, ":")
		m = typeKeys(m, "q?z")
		if string(m.op.text) != "q?z" || m.confirmQuit || m.help || m.op.zoom {
			t.Fatalf("keys leaked to the screen: %q", string(m.op.text))
		}
	}
}

func TestOperatorOff(t *testing.T) {
	m := model(80, 24, fixed()).WithOperatorOff()
	m = resize(m, 80, 24)
	out := ansi.Strip(Render(m))
	if strings.Contains(out, "operator  ") && strings.Contains(out, "z zoom") || strings.Contains(out, "── operator") {
		t.Errorf("pane or hint shown:\n%s", out)
	}
	m = pressKey(m, "z")
	if m.toast != operatorOffToast || m.op.zoom {
		t.Fatalf("toast = %q", m.toast)
	}
	m.toast = ""
	if m = pressKey(m, ":"); m.toast != operatorOffToast {
		t.Fatalf("toast = %q", m.toast)
	}
	m.help = true
	if h := strings.Join(m.helpLines(m.view), "\n"); strings.Contains(h, "Operator") {
		t.Error("help lists the operator while off")
	}
	// Without WithOperator at all, z and : are not special.
	p := model(80, 24, fixed())
	if p = pressKey(p, "z"); p.toast != "" {
		t.Errorf("plain model toast = %q", p.toast)
	}
}

func TestOperatorFooterHint(t *testing.T) {
	m := opModel(120, 40, true)
	for v := 1; v <= 6; v++ {
		m.view = v
		rows := opRows(m)
		if f := strings.TrimRight(rows[27], " "); !strings.HasSuffix(f, ": operator  z zoom") {
			t.Errorf("view %d footer = %q", v, f)
		}
	}
	m.view = 3
	n := opModel(40, 24, true)
	n.view = 3
	f := opRows(n)[15]
	if strings.Contains(f, "operator") && !strings.Contains(f, "? ") {
		t.Errorf("narrow footer dropped help: %q", f)
	}
	checkFrame(t, Render(n), 40, 24)
	m.toast = "hello"
	if f := opRows(m)[27]; strings.Contains(f, "operator") {
		t.Errorf("toast row has the hint: %q", f)
	}
	m.toast, m.confirmQuit = "", true
	if f := opRows(m)[27]; strings.Contains(f, "z zoom") {
		t.Errorf("prompt row has the hint: %q", f)
	}
	c := opModel(120, 40, true)
	c.cfgScreen = true
	rows := opRows(c)
	if f := rows[27]; !strings.Contains(f, ": operator  z zoom") {
		t.Errorf("config bottom border = %q", f)
	}
}

func TestOperatorHelpSection(t *testing.T) {
	m := opModel(120, 40, true)
	pages := []int{viewConfig, viewJobPage, viewDetail, 1, 2, 3, 4, 5, 6}
	for _, v := range pages {
		h := strings.Join(m.helpLines(v), "\n")
		for _, want := range []string{"Operator\n", "  :              type to the operator", "  z              zoom the operator pane", "  esc            leave the input"} {
			if !strings.Contains(h, want) {
				t.Errorf("page %d: help lacks %q", v, want)
			}
		}
	}
	m.scPage = true
	if h := strings.Join(helpLinesFor(m), "\n"); !strings.Contains(h, "type to the operator") {
		t.Error("scanner help lacks the operator section")
	}
}

func TestOperatorRemap(t *testing.T) {
	m := remapped(t, opModel(100, 30, true), map[keymap.Screen]map[string][]string{
		keymap.ScreenGlobal: {"operator_zoom": {"Z"}, "operator_focus": {"ctrl+o"}}})
	if m = pressKey(m, "z"); m.op.zoom {
		t.Fatal("old zoom key still works")
	}
	if m = pressKey(m, "Z"); !m.op.zoom {
		t.Fatal("new zoom key does not work")
	}
	m = pressKey(m, "Z")
	if f := strings.TrimRight(opRows(m)[20], " "); !strings.HasSuffix(f, "ctrl+o operator  Z zoom") {
		t.Errorf("hint = %q", f)
	}
}

func TestOperatorAsciiPane(t *testing.T) {
	m := opModel(80, 24, true)
	m.ascii = true
	m = pressKey(m, ":")
	rows := opRows(m)
	if !strings.HasPrefix(rows[16], "-- operator ") || !strings.Contains(rows[23], "_") {
		t.Errorf("ascii pane:\n%s", strings.Join(rows[16:], "\n"))
	}
	if strings.Contains(strings.Join(rows[16:], ""), "─") || strings.Contains(strings.Join(rows[16:], ""), "█") {
		t.Error("ascii pane draws wide glyphs")
	}
}

var _ = snapshot.Snapshot{}

func TestOperatorQuitPromptOverConfigScreen(t *testing.T) {
	for _, answer := range []string{"y", "esc"} {
		m := opModel(120, 40, true)
		m.cfgScreen = true
		m = typeKeys(m, "z")
		m = typeKeys(m, "q")
		if !m.confirmQuit {
			t.Fatal("q while zoomed did not ask to quit")
		}
		if answer == "y" {
			_, cmd := m.handleKey(tea.KeyPressMsg{Code: 'y', Text: "y"})
			if cmd == nil || cmd() != tea.Quit() {
				t.Fatal("y did not quit")
			}
			continue
		}
		m = special(m, tea.KeyEscape)
		if m.confirmQuit || !m.cfgScreen || !m.op.zoom {
			t.Fatalf("esc: confirmQuit=%v cfgScreen=%v zoom=%v", m.confirmQuit, m.cfgScreen, m.op.zoom)
		}
	}
}
