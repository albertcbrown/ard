package configcmd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/keymap"
)

func writeLocal(t *testing.T, root, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, config.LocalConfigPath), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runKeys(t *testing.T, root string) (string, string, error) {
	t.Helper()
	e, out, errb := testEnv(t, filepath.Join(root, ".ard", "config.yaml"))
	err := Keys(context.Background(), e, cli.ConfigKeysOpts{})
	return out.String(), errb.String(), err
}

func TestKeysSources(t *testing.T) {
	root := writeRepo(t, "keyboard:\n  agents:\n    hold: 'H'\n  global:\n    open: ['enter', 'space']\n    redraw: \"'\"\n")
	writeLocal(t, root, "keyboard:\n  global:\n    quit: 'x'\n")
	out, _, err := runKeys(t, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"keyboard:\n  global:\n",
		"    quit: 'x'  # local\n",
		"    open: ['enter', 'space']  # repo\n",
		"    redraw: ''''  # repo\n",
		"    help: '?'  # default\n",
		"    hold: 'H'  # repo\n",
		"    move_down: ['j', 'down']  # default\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestKeysNoKeyboardBlock(t *testing.T) {
	root := writeRepo(t, "max_pods: 3\n")
	out, _, err := runKeys(t, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, ": ") && !strings.HasSuffix(l, "# default") && !strings.HasSuffix(l, ":") {
			t.Errorf("non-default line %q", l)
		}
	}
	if !strings.Contains(out, "# default") {
		t.Errorf("no entries:\n%s", out)
	}
}

func TestKeysRoundTrip(t *testing.T) {
	root := writeRepo(t, "keyboard:\n  agents:\n    hold: 'H'\n  global:\n    open: ['enter', 'space']\n")
	writeLocal(t, root, "keyboard:\n  global:\n    quit: 'Q'\n")
	out, _, err := runKeys(t, root)
	if err != nil {
		t.Fatal(err)
	}
	before, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("output is not YAML: %v", err)
	}
	root2 := writeRepo(t, "max_pods: 3\n")
	writeLocal(t, root2, out)
	after, err := config.Load(root2)
	if err != nil {
		t.Fatalf("output does not load back: %v", err)
	}
	for _, s := range keymap.AllScreens() {
		a, b := before.Keyboard.Actions(s), after.Keyboard.Actions(s)
		if len(a) != len(b) {
			t.Fatalf("%s: %d vs %d actions", s, len(a), len(b))
		}
		for i := range a {
			if strings.Join(a[i].Keys, " ") != strings.Join(b[i].Keys, " ") {
				t.Errorf("%s.%s: %v vs %v", s, a[i].Name, a[i].Keys, b[i].Keys)
			}
		}
	}
}

func TestKeysInvalidMap(t *testing.T) {
	root := writeRepo(t, "keyboard:\n  global:\n    quit: '?'\n    help: '?'\n")
	out, _, err := runKeys(t, root)
	if out != "" {
		t.Errorf("stdout = %q, want empty", out)
	}
	var errs config.Errors
	if !errors.As(err, &errs) || !strings.Contains(err.Error(), "keyboard.global") {
		t.Fatalf("err = %v, want *config.Error naming keyboard.global", err)
	}
}

func TestKeysLocalOtherTopLevelKey(t *testing.T) {
	root := writeRepo(t, "max_pods: 3\n")
	writeLocal(t, root, "budgets:\n  per_day: 1\n")
	out, _, err := runKeys(t, root)
	if out != "" || err == nil || !strings.Contains(err.Error(), "config.local.yaml") {
		t.Errorf("out=%q err=%v", out, err)
	}
}
