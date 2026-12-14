package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/albertcbrown/ard/internal/keymap"
)

func kbFS(repo, local string) fstest.MapFS {
	m := fstest.MapFS{}
	if repo != "" {
		m[".ard/config.yaml"] = &fstest.MapFile{Data: []byte(repo)}
	}
	if local != "" {
		m[LocalConfigPath] = &fstest.MapFile{Data: []byte(local)}
	}
	return m
}

func TestKeyboardErrors(t *testing.T) {
	cases := []struct {
		name, repo, local string
		file, key, msg    string
	}{
		{"unknown screen", "keyboard:\n  nope:\n    quit: x\n", "", ".ard/config.yaml", "keyboard.nope", "unknown screen"},
		{"unknown action", "keyboard:\n  agents:\n    nope: x\n", "", ".ard/config.yaml", "keyboard.agents.nope", "unknown action"},
		{"bad key", "keyboard:\n  global:\n    quit: shift+h\n", "", ".ard/config.yaml", "keyboard.global.quit", ""},
		{"bad ctrl", "keyboard:\n  global:\n    quit: 'ctrl+'\n", "", ".ard/config.yaml", "keyboard.global.quit", ""},
		{"conflict", "keyboard:\n  global:\n    quit: '?'\n    help: '?'\n", "", ".ard/config.yaml", "keyboard.global", "both"},
		{"esc rebound", "keyboard:\n  global:\n    quit: esc\n", "", ".ard/config.yaml", "keyboard.global.quit", "esc"},
		{"local other key", "", "paused: true\n", LocalConfigPath, "paused", "only keyboard: is allowed"},
		{"local bad yaml", "", "keyboard: [\n", LocalConfigPath, "", "invalid YAML"},
		{"local conflict", "keyboard:\n  global:\n    quit: x\n", "keyboard:\n  global:\n    pause: x\n", LocalConfigPath, "keyboard.global", "both"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := LoadFS(kbFS(c.repo, c.local), "/r")
			if err == nil {
				t.Fatal("want error")
			}
			errs := err.(Errors)
			for _, e := range errs {
				if e.File == c.file && e.Key == c.key && strings.Contains(e.Msg, c.msg) {
					return
				}
			}
			t.Errorf("no error {%s %s %q} in %v", c.file, c.key, c.msg, err)
		})
	}
}

func TestKeyboardMerge(t *testing.T) {
	repo := "keyboard:\n  global:\n    quit: x\n    pause: ['P', 'ctrl+h']\n"
	local := "keyboard:\n  global:\n    quit: z\n"
	cases := []struct {
		name, repo, local string
		quit, pause       string
	}{
		{"neither", "", "", "q", "p"},
		{"repo only", repo, "", "x", "P"},
		{"local only", "", local, "z", "p"},
		{"local over repo", repo, local, "z", "P"},
		{"empty local block", repo, "keyboard:\n", "x", "P"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := LoadFS(kbFS(c.repo, c.local), "/r")
			if err != nil {
				t.Fatal(err)
			}
			if got := res.Keyboard.Keys(keymap.ScreenGlobal, "quit"); got[0] != c.quit {
				t.Errorf("quit = %v, want %s", got, c.quit)
			}
			if got := res.Keyboard.Keys(keymap.ScreenGlobal, "pause"); got[0] != c.pause {
				t.Errorf("help = %v, want %s", got, c.pause)
			}
		})
	}
}

func TestKeyboardDefaultsUnchanged(t *testing.T) {
	res, err := LoadFS(fstest.MapFS{}, "/r")
	if err != nil || res.Keyboard == nil {
		t.Fatalf("res=%v err=%v", res, err)
	}
	def, _ := keymap.NewKeyMap(nil)
	for _, k := range []string{"q", "?", "tab", "esc"} {
		a, _ := res.Keyboard.Resolve(keymap.ScreenGlobal, k)
		b, _ := def.Resolve(keymap.ScreenGlobal, k)
		if a != b {
			t.Errorf("%s: %q vs %q", k, a, b)
		}
	}
}

func TestApplyLocalKeyboard(t *testing.T) {
	root := t.TempDir()
	res, err := LoadFS(kbFS("keyboard:\n  global:\n    quit: x\n", ""), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".ard"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ApplyLocalKeyboard(res, root); err != nil {
		t.Fatalf("missing local file: %v", err)
	}
	p := filepath.Join(root, LocalConfigPath)
	if err := os.WriteFile(p, []byte("keyboard:\n  global:\n    pause: P\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ApplyLocalKeyboard(res, root); err != nil {
		t.Fatal(err)
	}
	if got := res.Keyboard.Keys(keymap.ScreenGlobal, "quit"); got[0] != "x" {
		t.Errorf("repo quit lost: %v", got)
	}
	if got := res.Keyboard.Keys(keymap.ScreenGlobal, "pause"); got[0] != "P" {
		t.Errorf("local pause: %v", got)
	}
	if err := os.WriteFile(p, []byte("paused: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ApplyLocalKeyboard(res, root); err == nil {
		t.Error("want error for non-keyboard key")
	}
}

func TestKeyboardLocalSymlinkRefused(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".ard"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "other.yaml")
	if err := os.WriteFile(target, []byte("keyboard:\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, LocalConfigPath)); err != nil {
		t.Skip("no symlinks")
	}
	if _, err := Load(root); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Errorf("err = %v", err)
	}
}

func TestKeySource(t *testing.T) {
	repo := "keyboard:\n  global:\n    quit: Q\n    pause: Z\n  agents:\n    hold: 'H'\n"
	local := "keyboard:\n  global:\n    pause: P\n"
	res, err := LoadFS(kbFS(repo, local), "/r")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		s    keymap.Screen
		a    string
		want KeySource
	}{
		{keymap.ScreenGlobal, "help", KeySourceDefault},
		{keymap.ScreenGlobal, "quit", KeySourceRepo},
		{keymap.ScreenGlobal, "pause", KeySourceLocal}, // local over repo
		{keymap.ScreenAgents, "hold", KeySourceRepo},
	} {
		if got := res.KeySource(c.s, c.a); got != c.want {
			t.Errorf("KeySource(%s, %s) = %s, want %s", c.s, c.a, got, c.want)
		}
	}
}
