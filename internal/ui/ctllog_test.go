package ui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/keymap"
)

func ctlTestModel(w, h int, lines []string, err error) Model {
	m := model(w, h, dashIdle())
	m.view = 1
	m.LogPath = "/tmp/serve.log"
	m.readLog = func(string) ([]string, error) { return lines, err }
	return m
}

func TestCtlLogOpenAndBack(t *testing.T) {
	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, fmt.Sprintf("log line %d", i))
	}
	m := pressKey(ctlTestModel(120, 30, lines, nil), "l")
	if !m.ctlLog {
		t.Fatal("l did not open the log")
	}
	v := m.View().Content
	if !strings.Contains(v, "log line 99") || strings.Contains(v, "log line 0 ") {
		t.Errorf("not followed to the end:\n%s", v)
	}
	m = pressKey(m, "f")
	if !m.logPrefs.full {
		t.Error("f did not go full screen")
	}
	m = pressKey(m, "esc")
	if !m.ctlLog || m.logPrefs.full {
		t.Fatal("first esc should leave full screen only")
	}
	m = pressKey(m, "/")
	if !m.logFilter.typing {
		t.Error("/ did not open the filter")
	}
	for _, c := range "e.5" {
		m = pressKey(m, string(c))
	}
	m = pressKey(m, "enter")
	if v := m.View().Content; !strings.Contains(ansi.Strip(v), "log line 55") {
		t.Errorf("filter result missing:\n%s", v)
	}
	m = pressKey(m, "esc") // clears the filter
	m = pressKey(m, "esc")
	if m.ctlLog {
		t.Fatal("esc did not return")
	}
}

func TestCtlLogNoPath(t *testing.T) {
	m := ctlTestModel(120, 30, []string{"x"}, nil)
	m.LogPath = ""
	if m = pressKey(m, "l"); m.ctlLog {
		t.Fatal("l opened without a log path")
	}
	if strings.Contains(m.View().Content, "full log") {
		t.Error("hint shown without a log path")
	}
}

func TestCtlLogHintRemap(t *testing.T) {
	for _, w := range []int{100, 120, 160} {
		m := ctlTestModel(w, 40, nil, nil)
		if !strings.Contains(m.View().Content, "l: full log") {
			t.Errorf("w=%d: default hint missing", w)
		}
		r := remapped(t, m, map[keymap.Screen]map[string][]string{keymap.ScreenDashboard: {"full_log": {"L"}}})
		v := r.View().Content
		if !strings.Contains(v, "L: full log") || strings.Contains(v, "l: full log") {
			t.Errorf("w=%d: remapped hint wrong:\n%s", w, v)
		}
		if p := pressKey(r, "l"); p.ctlLog {
			t.Errorf("w=%d: old key opens", w)
		}
		if p := pressKey(r, "L"); !p.ctlLog {
			t.Errorf("w=%d: new key does not open", w)
		}
	}
}

func TestCtlLogReadError(t *testing.T) {
	m := pressKey(ctlTestModel(120, 30, nil, fmt.Errorf("boom")), "l")
	if !strings.Contains(m.View().Content, "cannot read log: boom") {
		t.Error("error line missing")
	}
	m = pressKey(ctlTestModel(120, 30, nil, nil), "l")
	if !strings.Contains(m.View().Content, "log is empty") {
		t.Error("empty note missing")
	}
}

func TestTailFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "serve.log")
	if err := os.WriteFile(p, []byte("a\nb"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := tailFile(p)
	if err != nil || strings.Join(got, ",") != "a,b" {
		t.Errorf("no trailing newline: %v %v", got, err)
	}
	big := strings.Repeat("0123456789\n", ctlLogMax/11+10) + "last\n"
	if err := os.WriteFile(p, []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = tailFile(p)
	if err != nil || got[0] != "0123456789" || got[len(got)-1] != "last" || len(got) > ctlLogMax/11+2 {
		t.Errorf("big file: first %q last %q n=%d err=%v", got[0], got[len(got)-1], len(got), err)
	}
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _ = tailFile(p); len(got) != 0 {
		t.Errorf("empty file: %v", got)
	}
	if _, err := tailFile(filepath.Join(dir, "none")); err == nil {
		t.Error("missing file: no error")
	}
}

// The key map cannot unbind an action, so the empty-label branch is tested
// on the hint builder and on the right title it feeds.
func TestCtlLogHintUnbound(t *testing.T) {
	if hintFor("") != "" || hintFor("L") != "L: full log" {
		t.Errorf("hintFor: %q %q", hintFor(""), hintFor("L"))
	}
	for _, w := range []int{100, 120, 160} {
		m := ctlTestModel(w, 40, nil, nil)
		m.LogPath = ""
		if got := m.eventsRight(true); got != "" {
			t.Errorf("w=%d: title %q without a log path", w, got)
		}
		if strings.Contains(ansi.Strip(m.View().Content), "full log") {
			t.Errorf("w=%d: hint shown", w)
		}
	}
	m := ctlTestModel(160, 40, nil, nil)
	if got := m.eventsRight(true); !strings.HasPrefix(got, "l: full log  ") {
		t.Errorf("wide title %q", got)
	}
}

func TestCtlLogTickFollowsEnd(t *testing.T) {
	lines := []string{"first"}
	for i := 0; i < 60; i++ {
		lines = append(lines, fmt.Sprintf("old %d", i))
	}
	m := pressKey(ctlTestModel(120, 30, lines, nil), "l")
	cur := append(append([]string{}, lines...), "brand new line")
	m.readLog = func(string) ([]string, error) { return cur, nil }
	nm, _ := m.Update(tickMsg{})
	m = nm.(Model)
	if v := ansi.Strip(m.View().Content); !strings.Contains(v, "brand new line") {
		t.Errorf("new line not shown after tick:\n%s", v)
	}
}

func TestCtlLogWrapScrollKeys(t *testing.T) {
	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	m := pressKey(ctlTestModel(120, 30, lines, nil), "l")
	before := m.logPrefs.wrap
	if m = pressKey(m, "w"); m.logPrefs.wrap == before {
		t.Error("w did not toggle wrap")
	}
	send := func(m Model, k tea.KeyPressMsg) Model {
		nm, _ := m.handleKey(k)
		return nm
	}
	m = send(m, tea.KeyPressMsg{Code: tea.KeyPgUp})
	if v := ansi.Strip(m.View().Content); strings.Contains(v, "line 99") {
		t.Errorf("page up did not scroll:\n%s", v)
	}
	m = send(m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	m = pressKey(m, "G")
	if v := ansi.Strip(m.View().Content); !strings.Contains(v, "line 99") {
		t.Errorf("G did not return to the end:\n%s", v)
	}
	if m = pressKey(m, "m"); m.toast == "" {
		t.Error("mark gave no toast")
	}
	if m = pressKey(m, "?"); !m.help {
		t.Error("? did not open help")
	}
	m = pressKey(m, "esc")
	m.ctlLog = true
	if m = pressKey(m, "q"); !m.confirmQuit {
		t.Error("q did not ask to quit")
	}
}
