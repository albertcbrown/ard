package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/snapshot"
)

const (
	repoKeys  = "keyboard:\n  global:\n    open: 'E'\n    confirm: 'x'\n    redraw: ['ctrl+l']\n  issue_list:\n    sort: 'z'\n"
	localKeys = "keyboard:\n  global:\n    open: 'ctrl+e'\n  agents:\n    reload: 'Z'\n"
)

// remapModel loads a repo and local config the way serve does and returns a
// model that uses the resulting key map.
func remapModel(t *testing.T, repo, local string, view int) Model {
	t.Helper()
	fsys := fstest.MapFS{}
	if repo != "" {
		fsys[".ard/config.yaml"] = &fstest.MapFile{Data: []byte(repo)}
	}
	if local != "" {
		fsys[config.LocalConfigPath] = &fstest.MapFile{Data: []byte(local)}
	}
	res, err := config.LoadFS(fsys, "/r")
	if err != nil {
		t.Fatal(err)
	}
	m := model(120, 40, snapshot.Snapshot{}).WithKeyMap(res.Keyboard)
	m.view = view
	return m
}

func checkHelpGolden(t *testing.T, name, repo, local string) {
	t.Helper()
	var b strings.Builder
	for _, v := range []int{1, 2, 3, 6, viewDetail, viewJobPage, viewConfig} {
		m := remapModel(t, repo, local, 1)
		b.WriteString(strings.Join(m.helpLines(v), "\n") + "\n--\n")
	}
	got := b.String()
	if strings.ContainsAny(got, "{}") {
		t.Errorf("help has an unexpanded key token:\n%s", got)
	}
	p := filepath.Join("testdata", name+".golden")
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
		t.Errorf("help differs from %s:\n%s", p, got)
	}
}

func TestHelpRemappedRepoFile(t *testing.T) {
	checkHelpGolden(t, "help-remap-repo", repoKeys, "")
	h := strings.Join(remapModel(t, repoKeys, "", 6).helpLines(6), "\n")
	if !strings.Contains(h, "E              open the issue page") || strings.Contains(h, "enter          open") {
		t.Errorf("view 6 help does not show the remapped open key:\n%s", h)
	}
}

func TestHelpRemappedLocalFile(t *testing.T) {
	checkHelpGolden(t, "help-remap-local", repoKeys, localKeys)
	h := strings.Join(remapModel(t, repoKeys, localKeys, 2).helpLines(2), "\n")
	if !strings.Contains(h, "ctrl+e") || strings.Contains(h, "  E ") {
		t.Errorf("local open key does not win over the repo file:\n%s", h)
	}
	if !strings.Contains(h, "Z  ") {
		t.Errorf("view 2 help lacks the local reload key:\n%s", h)
	}
}

func TestHelpDefaultsHaveNoTokens(t *testing.T) {
	for _, v := range []int{viewConfig, viewJobPage, viewDetail, 1, 2, 3, 4, 5, 6, 99} {
		if h := strings.Join(helpLines(v), "\n"); strings.ContainsAny(h, "{}") {
			t.Errorf("view %d default help has a token:\n%s", v, h)
		}
	}
}

func TestFootersRemapped(t *testing.T) {
	for _, v := range []int{3, 4, 6} {
		m := remapModel(t, repoKeys, "", v)
		f := m.footer()
		if !strings.Contains(f, "E ") || strings.Contains(f, "enter ") {
			t.Errorf("view %d footer %q does not show the remapped open key", v, f)
		}
	}
	m := remapModel(t, repoKeys, "", 6)
	if f := m.footer(); !strings.Contains(f, "z sort") {
		t.Errorf("view 6 footer %q lacks the remapped sort key", f)
	}
	m = remapModel(t, repoKeys, "", 1)
	m.confirmQuit = true
	if f := m.footer(); f != "quit? x/n" {
		t.Errorf("quit prompt %q", f)
	}
	m.confirmQuit = false
	m.confirmHold = &holdPrompt{Issue: 3, Label: "ard:hold"}
	if f := m.footer(); f != "x confirm  any other key cancels" {
		t.Errorf("hold footer %q", f)
	}
	if l := ansi.Strip(holdPromptLine(m, m.confirmHold, 120)); !strings.Contains(l, "[x/N]") {
		t.Errorf("hold prompt %q", l)
	}
	if l := ansi.Strip(holdPromptLine(Model{}, m.confirmHold, 120)); !strings.Contains(l, "[y/N]") {
		t.Errorf("default hold prompt %q", l)
	}
}

func TestFootersFitWidthRemapped(t *testing.T) {
	long := "keyboard:\n  global:\n    open: 'ctrl+e'\n    pause: 'ctrl+p'\n    redraw: 'ctrl+l'\n    quit: 'ctrl+q'\n"
	for v := 1; v <= 6; v++ {
		m := remapModel(t, long, "", v)
		m.width = 80
		for _, l := range strings.Split(ansi.Strip(Render(m)), "\n") {
			if w := ansi.StringWidth(l); w > 80 {
				t.Errorf("view %d line is %d cells wide: %q", v, w, l)
			}
		}
	}
}
