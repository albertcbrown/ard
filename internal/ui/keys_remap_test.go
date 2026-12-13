package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func remapped(t *testing.T, m Model, o map[keymap.Screen]map[string][]string) Model {
	t.Helper()
	k, err := keymap.NewKeyMap(o)
	if err != nil {
		t.Fatal(err)
	}
	return m.WithKeyMap(k)
}

func TestRemapGlobalQuit(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"quit": {"x"}}})
	if m = pressKey(m, "q"); m.confirmQuit {
		t.Fatal("old key q still asks to quit")
	}
	if m = pressKey(m, "x"); !m.confirmQuit {
		t.Fatal("remapped key x does not ask to quit")
	}
}

func TestRemapViewsAndNextView(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{
		keymap.ScreenGlobal: {"view_calm": {"9"}, "next_view": {"N"}},
	})
	if m = pressKey(m, "5"); m.view == 5 {
		t.Fatal("old key 5 still opens calm")
	}
	if m = pressKey(m, "9"); m.view != 5 {
		t.Fatalf("view %d after 9", m.view)
	}
	m.view = 1
	if m = pressKey(m, "N"); m.view != 2 {
		t.Fatalf("view %d after N", m.view)
	}
	tab, _ := m.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tab.view != 2 {
		t.Fatalf("old key tab still changes the view: %d", tab.view)
	}
}

func TestRemapPause(t *testing.T) {
	f := &fakeCtl{}
	m, _ := ctlModel(f)
	m = remapped(t, m, map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"pause": {"P"}}})
	m = pressKey(m, "p")
	if f.pause != 0 {
		t.Fatal("old key p still pauses")
	}
	pressKey(m, "P")
	if f.pause != 1 {
		t.Fatalf("pause calls %d after P", f.pause)
	}
}

func TestRemapDashboardMove(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenDashboard: {"move_right": {"x"}}})
	m.view = 1
	before := m.focus
	if m = pressKey(m, "x"); m.focus == before {
		t.Fatal("remapped key does not move focus")
	}
	f := m.focus
	if m = arrow(m, tea.KeyRight); m.focus != f {
		t.Fatal("old key right still moves focus")
	}
}

func TestRemapOpenCalm(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"open": {"m"}}})
	m.view = 5
	if m = pressKey(m, "enter"); m.calmOpen {
		t.Fatal("old key enter still opens")
	}
	if m = pressKey(m, "m"); !m.calmOpen {
		t.Fatal("remapped key m does not open")
	}
}

func TestConfirmRemapAndEnterCancels(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"confirm": {"Y"}}})
	m.confirmQuit = true
	if m = pressKey(m, "enter"); m.confirmQuit {
		t.Fatal("enter did not cancel the quit prompt")
	}
	m.confirmQuit = true
	if m = pressKey(m, "y"); m.confirmQuit {
		t.Fatal("old key y did not cancel")
	}
	m.confirmQuit = true
	if _, cmd := m.handleKey(keyMsg("Y")); cmd == nil {
		t.Fatal("remapped Y did not confirm quit")
	}
}

func TestSearchSuspendsMap(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"quit": {"x"}}})
	m.view = 6
	m.il.searching = true
	m = pressKey(m, "x")
	if m.confirmQuit || m.il.search != "x" {
		t.Fatalf("quit=%v query=%q", m.confirmQuit, m.il.search)
	}
}

func TestDefaultsNoKeyboard(t *testing.T) {
	m := model(100, 30, snapshot.Snapshot{})
	if m.keys != nil {
		t.Fatal("keys set by default")
	}
	if m = pressKey(m, "q"); !m.confirmQuit {
		t.Fatal("default q does not ask to quit")
	}
}

func TestFootersShowRemappedKeys(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenDashboard: {"move_right": {"x"}}, keymap.ScreenCalm: {"open": {"m"}}})
	if f := m.dashFooter(); !strings.Contains(f, "left/x box") {
		t.Errorf("dash footer %q", f)
	}
	if f := m.calmFooter(); !strings.Contains(f, "m details") {
		t.Errorf("calm footer %q", f)
	}
}
