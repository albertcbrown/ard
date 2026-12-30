package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
)

type fakeStarter struct {
	prev     StarterPreview
	err      error
	confirms int
	replace  []string
}

func (f *fakeStarter) StarterPreview(context.Context) (StarterPreview, error) { return f.prev, f.err }
func (f *fakeStarter) StarterConfirm(_ context.Context, replace []string) (string, error) {
	f.confirms++
	f.replace = replace
	return "opened PR #7: https://example.test/pr/7", nil
}

func starterModel(v snapshot.StarterView, f *fakeStarter) Model {
	s := dashIdle()
	s.Starter = v
	return dashModel(120, 40, s).WithStarterUpdate(f)
}

var driftView = snapshot.StarterView{Drifted: 5, Warnings: 2, Warn: []string{"scanners/cve: scan is behind the starter", "scanners/lint: scan is behind the starter"}}

func TestStarterNotice(t *testing.T) {
	f := &fakeStarter{}
	v := Render(starterModel(driftView, f))
	for _, w := range []string{"starter roles: 5 files behind (2 warnings) — U to propose an update", "scanners/cve: scan is behind the starter"} {
		if !strings.Contains(v, w) {
			t.Errorf("missing %q:\n%s", w, v)
		}
	}
	for _, c := range []struct {
		name string
		v    snapshot.StarterView
		want string
	}{
		{"binary older", snapshot.StarterView{BinaryOlder: true}, "ard binary is older than .ard/ard-init.lock; upgrade ard"},
		{"proposed", snapshot.StarterView{Drifted: 3, Proposed: 12}, "update proposed in PR #12"},
	} {
		out := Render(starterModel(c.v, f))
		if !strings.Contains(out, c.want) || strings.Contains(out, "to propose an update") {
			t.Errorf("%s: view:\n%s", c.name, out)
		}
	}
	if out := Render(starterModel(snapshot.StarterView{}, f)); strings.Contains(out, "starter roles") {
		t.Error("notice shown without drift")
	}
	if !strings.Contains(warnStyle.Render("x"), "x") {
		t.Fatal("style")
	}
}

func TestStarterConfirmFlow(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{".ard/scanners/cve/scan"}, Left: []StarterFile{{Path: ".ard/x", Diff: "-a\n+b\n"}}, Dropped: []string{".ard/gone"}}}
	m := starterModel(driftView, f)
	m, cmd := press(m, "U")
	if m.starterDlg == nil || cmd == nil {
		t.Fatal("dialog not opened")
	}
	m = runCmd(m, cmd)
	v := Render(m)
	for _, w := range []string{".ard/scanners/cve/scan", ".ard/x", ".ard/gone", "Edited, left alone"} {
		if !strings.Contains(v, w) {
			t.Errorf("dialog lacks %q:\n%s", w, v)
		}
	}
	m, _ = press(m, "enter") // open the diff
	if v := Render(m); !strings.Contains(v, "+b") {
		t.Errorf("diff not shown:\n%s", v)
	}
	m, _ = press(m, "x") // close diff
	if m.starterDlg == nil {
		t.Fatal("dialog closed by the diff key")
	}
	m, cmd = press(m, "y")
	if cmd == nil || !m.starterBusy {
		t.Fatal("confirm did not start")
	}
	m = runCmd(m, cmd)
	if f.confirms != 1 || !strings.Contains(m.toast, "PR #7") {
		t.Errorf("confirms %d toast %q", f.confirms, m.toast)
	}
}

func TestStarterCancelAndExisting(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{"a"}}}
	m, cmd := press(starterModel(driftView, f), "U")
	m = runCmd(m, cmd)
	m, cmd = press(m, "n")
	if m.starterDlg != nil || cmd != nil || f.confirms != 0 {
		t.Error("other key did not cancel")
	}
	f.prev = StarterPreview{Existing: "branch ard-init exists: open PR #4 https://example.test/pr/4"}
	m, cmd = press(m, "U")
	m = runCmd(m, cmd)
	if v := Render(m); !strings.Contains(v, "open PR #4") {
		t.Errorf("existing branch not shown:\n%s", v)
	}
	if _, cmd = press(m, "y"); cmd != nil || f.confirms != 0 {
		t.Error("confirm ran with an existing branch")
	}
	f.err = errors.New("boom")
	m, _ = press(m, "n")
	m, cmd = press(m, "U")
	m = runCmd(m, cmd)
	if v := Render(m); !strings.Contains(v, "boom") {
		t.Errorf("error not shown:\n%s", v)
	}
}

func TestStarterNoDriftAndBusy(t *testing.T) {
	f := &fakeStarter{}
	m, cmd := press(starterModel(snapshot.StarterView{}, f), "U")
	if m.starterDlg != nil || cmd != nil || m.toast == "" {
		t.Error("no drift: key should only toast")
	}
	m = starterModel(driftView, f)
	m.starterBusy = true
	if m, cmd = press(m, "U"); m.starterDlg != nil || cmd != nil {
		t.Error("second run started while busy")
	}
}

func TestStarterRemapped(t *testing.T) {
	f := &fakeStarter{}
	km, err := keymap.NewKeyMap(map[keymap.Screen]map[string][]string{keymap.ScreenDashboard: {"starter_update": {"P"}}})
	if err != nil {
		t.Fatal(err)
	}
	m := starterModel(driftView, f).WithKeyMap(km)
	if v := Render(m); !strings.Contains(v, "P to propose an update") {
		t.Errorf("notice ignores the remap:\n%s", v)
	}
	if !strings.Contains(m.footer(), "P starter update") {
		t.Errorf("footer = %q", m.footer())
	}
	if m, cmd := press(m, "U"); m.starterDlg != nil || cmd != nil {
		t.Error("old key still works")
	}
	if m2, cmd := press(m, "P"); m2.starterDlg == nil || cmd == nil {
		t.Error("remapped key does not open the dialog")
	}
}

func TestStarterToggleReplace(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{"a", "b"}, Left: []StarterFile{
		{Path: ".ard/scanners/cve/scan", Diff: "-a\n+b\n"},
		{Path: ".ard/config.yaml", Diff: "-c\n+d\n", Locked: true},
	}}}
	m := starterModel(driftView, f)
	m, cmd := press(m, "U")
	m = runCmd(m, cmd)
	v := Render(m)
	for _, w := range []string{"Apply: 2 files", "(yours: not replaced by ard)", "replace"} {
		if !strings.Contains(v, w) {
			t.Errorf("missing %q:\n%s", w, v)
		}
	}
	if strings.Contains(v, "[replace]") || strings.Contains(v, "replacing") {
		t.Errorf("marked before toggle:\n%s", v)
	}
	m, _ = press(m, "space")
	v = Render(m)
	for _, w := range []string{"[replace] .ard/scanners/cve/scan", "Apply: 3 files, replacing 1 edited files with the starter"} {
		if !strings.Contains(v, w) {
			t.Errorf("missing %q:\n%s", w, v)
		}
	}
	m, _ = press(m, "enter") // still shows the diff
	if v := Render(m); !strings.Contains(v, "+b") {
		t.Errorf("diff not shown:\n%s", v)
	}
	m, _ = press(m, "x")
	m, _ = press(m, "down") // the locked row
	m, _ = press(m, "space")
	if v := Render(m); strings.Contains(v, "[replace] .ard/config.yaml") || !strings.Contains(v, "Apply: 3 files, replacing 1 ") {
		t.Errorf("locked file toggled:\n%s", v)
	}
	m, _ = press(m, "up")
	m, _ = press(m, "space") // off again
	if v := Render(m); strings.Contains(v, "[replace]") || !strings.Contains(v, "Apply: 2 files") {
		t.Errorf("not toggled off:\n%s", v)
	}
	m, _ = press(m, "space")
	m, cmd = press(m, "y")
	runCmd(m, cmd)
	if len(f.replace) != 1 || f.replace[0] != ".ard/scanners/cve/scan" {
		t.Errorf("confirm sent %v", f.replace)
	}
}
