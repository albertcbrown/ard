package docscheck

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/albertcbrown/ard/internal/keymap"
)

var fixtureActions = []keymap.Action{
	{Name: "quit", Screen: "global", Keys: []string{"q"}, Desc: "ask to quit"},
	{Name: "redraw", Screen: "global", Keys: []string{"r", "ctrl+l"}, Desc: "redraw the screen"},
}

func TestCheckKeymapFixtures(t *testing.T) {
	const head = "| Scope | Action | Default keys | Does |\n| --- | --- | --- | --- |\n"
	cases := []struct{ name, body, want string }{
		{"match", head + "| global | `quit` | `q` | ask to quit |\n| global | `redraw` | `r`, `ctrl+l` | redraw the screen |\n", ""},
		{"missing", head + "| global | `quit` | `q` | ask to quit |\n", "missing row global redraw"},
		{"wrong key", head + "| global | `quit` | `x` | ask to quit |\n| global | `redraw` | `r`, `ctrl+l` | redraw the screen |\n", "row global quit has keys"},
		{"extra", head + "| global | `quit` | `q` | ask to quit |\n| global | `redraw` | `r`, `ctrl+l` | redraw the screen |\n| global | `nope` | `z` | x |\n", "extra row global nope"},
		{"wrong scope", head + "| agents | `quit` | `q` | ask to quit |\n| global | `redraw` | `r`, `ctrl+l` | redraw the screen |\n", "missing row global quit"},
	}
	for _, c := range cases {
		got, err := CheckKeymap(fstest.MapFS{"keys.md": {Data: []byte(c.body)}}, "keys.md", fixtureActions)
		if err != nil {
			t.Fatal(err)
		}
		if c.want == "" {
			if len(got) != 0 {
				t.Errorf("%s: unexpected problems %q", c.name, got)
			}
			continue
		}
		if len(got) == 0 || !strings.Contains(got[0], c.want) {
			t.Errorf("%s: got %q, want a problem containing %q", c.name, got, c.want)
		}
	}
}

func TestRealKeysPageMatchesRegistry(t *testing.T) {
	km, err := keymap.NewKeyMap(nil)
	if err != nil {
		t.Fatal(err)
	}
	var actions []keymap.Action
	for _, s := range keymap.AllScreens() {
		actions = append(actions, km.Actions(s)...)
	}
	problems, err := CheckKeymap(os.DirFS(siteDir(t)), "keys.md", actions)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
