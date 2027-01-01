package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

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
	for _, w := range []string{"starter roles: 5 files behind (2 warnings) — U to apply an update", "scanners/cve: scan is behind the starter"} {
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
		if !strings.Contains(out, c.want) || strings.Contains(out, "to apply an update") {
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
	if f.confirms != 1 || !strings.Contains(m.toast, "PR #7") || !strings.Contains(m.toast, "Nothing changes until it's merged") {
		t.Errorf("confirms %d toast %q", f.confirms, m.toast)
	}
}

func TestStarterCancelAndExisting(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{"a"}}}
	m, cmd := press(starterModel(driftView, f), "U")
	m = runCmd(m, cmd)
	if m, cmd = press(m, "x"); m.starterDlg == nil || cmd != nil || !strings.Contains(m.toast, "press y to apply or esc to cancel") {
		t.Errorf("stray key closed the dialog or gave no hint: toast %q", m.toast)
	}
	for _, k := range []string{"esc", "q", "n"} {
		m2, _ := press(m, k)
		if m2.starterDlg != nil || f.confirms != 0 {
			t.Errorf("%s did not cancel", k)
		}
	}
	m, _ = press(m, "n")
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

func TestStarterActionLine(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{"a", "b"}, Create: []string{"c"}, Left: []StarterFile{{Path: ".ard/x", Diff: "-a\n+b\n"}}}}
	m, cmd := press(starterModel(driftView, f), "U")
	m = runCmd(m, cmd)
	want := "y  apply: open the ard-init PR (3 files)"
	rows := strings.Split(Render(m), "\n")
	if !strings.Contains(rows[1], want) || !strings.Contains(rows[len(rows)-1], "esc  cancel") {
		t.Errorf("action line missing at top or bottom:\n%s", strings.Join(rows, "\n"))
	}
	f.prev.Left = nil
	m, cmd = press(starterModel(driftView, f), "U")
	m = runCmd(m, cmd)
	if strings.Contains(m.starterFooter(), "view diff") {
		t.Error("view diff offered without edited files")
	}
}

func TestStarterDialogGolden(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{
		Update:  []string{".ard/scanners/cve/scan", ".ard/roles/engineer/prompt.txt"},
		Create:  []string{".ard/scanners/lint/scan"},
		Left:    []StarterFile{{Path: ".ard/triage/lead.md", Diff: "-a\n+b\n"}, {Path: ".ard/config.yaml", Locked: true}},
		Dropped: []string{".ard/old/gone"},
	}}
	for _, sz := range [][2]int{{80, 24}, {160, 45}} {
		s := dashIdle()
		s.Starter = driftView
		m := dashModel(sz[0], sz[1], s).WithStarterUpdate(f)
		m, cmd := press(m, "U")
		m = runCmd(m, cmd)
		goldenFile(t, fmt.Sprintf("starter-dialog-%dx%d", sz[0], sz[1]), Render(m))
	}
}

func cfgStarterModel(w, h int, f *fakeStarter, v snapshot.StarterView) Model {
	s := cfgSnap(false)
	s.Starter = v
	m := model(w, h, s).WithStarterUpdate(f)
	m.cfgScreen = true
	return m
}

func TestStarterFromConfig(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{"a"}}}
	m, cmd := press(cfgStarterModel(120, 40, f, driftView), "U")
	if m.starterDlg == nil || cmd == nil {
		t.Fatal("U did not open the dialog on the config screen")
	}
	m = runCmd(m, cmd)
	if v := Render(m); !strings.Contains(v, "Apply the starter update") {
		t.Errorf("dialog not drawn over config:\n%s", v)
	}
	m, _ = press(m, "esc")
	if m.starterDlg != nil || !m.cfgScreen {
		t.Error("esc should return to the config screen")
	}
	if v := Render(m); !strings.Contains(v, "U to apply an update") || !strings.Contains(m.configFooter(), "U starter update") {
		t.Errorf("config lacks the drift hint:\n%s", v)
	}
	m, _ = press(cfgStarterModel(120, 40, f, snapshot.StarterView{}), "U")
	if m.starterDlg != nil || !strings.Contains(m.toast, "up to date") {
		t.Errorf("no drift: toast %q", m.toast)
	}
	if strings.Contains(cfgStarterModel(120, 40, f, snapshot.StarterView{}).configFooter(), "starter update") {
		t.Error("footer shows U without drift")
	}
	m, _ = press(cfgStarterModel(120, 40, f, snapshot.StarterView{BinaryOlder: true, Drifted: 1}), "U")
	if m.starterDlg != nil || !strings.Contains(m.toast, "older") {
		t.Errorf("binary older: toast %q", m.toast)
	}
}

func TestConfigStarterGolden(t *testing.T) {
	f := &fakeStarter{}
	for _, sz := range [][2]int{{80, 24}, {160, 45}} {
		out := Render(cfgStarterModel(sz[0], sz[1], f, driftView))
		for i, r := range strings.Split(out, "\n") {
			if ansi.StringWidth(r) != sz[0] {
				t.Errorf("%v row %d width %d", sz, i, ansi.StringWidth(r))
			}
		}
		goldenFile(t, fmt.Sprintf("config-starter-%dx%d", sz[0], sz[1]), out)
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
	km2, err := keymap.NewKeyMap(map[keymap.Screen]map[string][]string{keymap.ScreenConfig: {"starter_update": {"P"}}})
	if err != nil {
		t.Fatal(err)
	}
	cm := cfgStarterModel(120, 40, f, driftView).WithKeyMap(km2)
	if v := Render(cm); !strings.Contains(v, "P to apply an update") {
		t.Errorf("config notice ignores the remap:\n%s", v)
	}
	if cm2, _ := press(cm, "P"); cm2.starterDlg == nil {
		t.Error("remapped config key does not open the dialog")
	}
	if v := Render(m); !strings.Contains(v, "P to apply an update") {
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

func TestStarterFeedbackIsRendered(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{".ard/a"}}}
	m := starterModel(driftView, f)
	m, _ = press(m, "U")
	m.starterDlg.loading = false
	m.starterDlg.prev = f.prev
	m, _ = press(m, "x")
	if !strings.Contains(Render(m), "press y to apply or esc to cancel") {
		t.Errorf("dialog does not show the stray-key toast:\n%s", Render(m))
	}
	// config screen shows a toast
	m = starterModel(driftView, f)
	m.cfgScreen = true
	m.setToast("opened PR #7: https://example.test/pr/7")
	if !strings.Contains(Render(m), "opened PR #7") {
		t.Errorf("config screen does not show the toast:\n%s", Render(m))
	}
	m.toast, m.status = "", "opening the starter update PR..."
	if !strings.Contains(Render(m), "opening the starter update PR") {
		t.Errorf("config screen does not show the status")
	}
}

func TestStarterDoneNoPR(t *testing.T) {
	var m Model
	m.onStarterDone(starterDoneMsg{line: "nothing to propose: only edited files differ"})
	if strings.Contains(m.toast, "Merge it") {
		t.Errorf("toast = %q", m.toast)
	}
}

func TestStarterDialogNeedsAgentImage(t *testing.T) {
	f := &fakeStarter{prev: StarterPreview{Update: []string{"a"}, NeedsAgentImage: []string{"reviewers/security-review"}}}
	m, cmd := press(starterModel(driftView, f), "U")
	m = runCmd(m, cmd)
	want := "reviewers/security-review needs ARD_AGENT_IMAGE: skipped until set"
	if p := ansi.Strip(Render(m)); !strings.Contains(p, want) {
		t.Errorf("dialog lacks %q:\n%s", want, p)
	}
	g := &fakeStarter{prev: StarterPreview{Update: []string{"a"}, NeedsAgentImage: []string{"x/y"}, Existing: "branch ard-init exists"}}
	m, cmd = press(starterModel(driftView, g), "U")
	m = runCmd(m, cmd)
	if p := ansi.Strip(Render(m)); strings.Contains(p, "needs ARD_AGENT_IMAGE") {
		t.Errorf("shown while ard-init exists:\n%s", p)
	}
}
