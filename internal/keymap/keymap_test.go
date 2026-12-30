package keymap

import (
	"regexp"
	"strings"
	"testing"
)

func TestNormalizeKey_Table(t *testing.T) {
	ok := map[string]string{
		"a": "a", "H": "H", "7": "7", "/": "/", "?": "?", "[": "[",
		"enter": "enter", "esc": "esc", "tab": "tab", "shift+tab": "shift+tab",
		"space": "space", " ": "space", "backspace": "backspace", "delete": "delete",
		"up": "up", "down": "down", "left": "left", "right": "right",
		"pgup": "pgup", "pgdown": "pgdown", "home": "home", "end": "end",
		"f1": "f1", "f12": "f12", "ctrl+l": "ctrl+l", "ctrl+d": "ctrl+d",
		"alt+enter": "alt+enter", "alt+j": "alt+j",
		// case rules
		"Enter": "enter", "ESC": "esc", "Ctrl+L": "ctrl+l", "PgDown": "pgdown", "Shift+Tab": "shift+tab",
	}
	for in, want := range ok {
		got, err := NormalizeKey(in)
		if err != nil || got != want {
			t.Errorf("NormalizeKey(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if a, _ := NormalizeKey("h"); a == "H" {
		t.Error("h and H must differ")
	}
	for _, in := range []string{"f13", "f0", "f01", "foo", "", "ctrl+", "ctrl+ab", "shift+enter", "\n"} {
		if got, err := NormalizeKey(in); err == nil {
			t.Errorf("NormalizeKey(%q) = %q; want error", in, got)
		}
	}
	_, err := NormalizeKey("shift+h")
	if err == nil || !strings.Contains(err.Error(), `"H"`) {
		t.Errorf("shift+h: want error with hint to write H, got %v", err)
	}
}

func TestParseKeys_StringOrList(t *testing.T) {
	good := []struct {
		in   any
		want string
	}{
		{"Enter", "enter"},
		{[]string{"j", "Down"}, "j,down"},
		{[]any{"j", "j", "k"}, "j,k"},
	}
	for _, c := range good {
		got, err := ParseKeys(c.in)
		if err != nil || strings.Join(got, ",") != c.want {
			t.Errorf("ParseKeys(%v) = %v, %v; want %s", c.in, got, err, c.want)
		}
	}
	for _, in := range []any{[]string{}, []any{"j", "shift+h"}, []any{1}, 5, map[string]any{}, nil, ""} {
		if got, err := ParseKeys(in); err == nil {
			t.Errorf("ParseKeys(%v) = %v; want error", in, got)
		}
	}
}

func TestResolve_LookupOrder(t *testing.T) {
	k, err := newKeyMap(map[Screen]map[string][]string{
		ScreenGlobal: {"quit": {"x"}},
		ScreenAgents: {"needs_human": {"x"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := k.Resolve(ScreenAgents, "x"); n != "needs_human" {
		t.Errorf("screen must beat global, got %q", n)
	}
	if n, _ := k.Resolve(ScreenDashboard, "x"); n != "quit" {
		t.Errorf("global fallback, got %q", n)
	}
	if _, ok := k.Resolve(ScreenAgents, "q"); ok {
		t.Error("default key of a remapped action must stop resolving")
	}
	if _, ok := k.Resolve(ScreenAgents, "h"); ok {
		t.Error("rebound-for-screen action keeps no global key on that screen")
	}
	if n, _ := k.Resolve(ScreenDashboard, "h"); n != "needs_human" {
		t.Errorf("other screens keep the global default, got %q", n)
	}
	if _, ok := k.Resolve(ScreenDashboard, "w"); ok {
		t.Error("agents-only default must not resolve on dashboard")
	}
	if n, ok := k.Resolve(ScreenAgents, "w"); !ok || n != "why" {
		t.Errorf("agents w = %q", n)
	}
	if _, ok := k.Resolve(ScreenAgents, "zz"); ok {
		t.Error("unmapped key must not resolve")
	}
}

func TestValidate_Conflicts(t *testing.T) {
	type ov = map[Screen]map[string][]string
	cases := []struct {
		name string
		ov   ov
		want []string // substrings of the error
	}{
		{"same screen", ov{ScreenAgents: {"why": {"n"}}}, []string{"wake", "why"}},
		{"global pair", ov{ScreenGlobal: {"pause": {"q"}}}, []string{"quit", "pause"}},
		{"hides global", ov{ScreenIssueList: {"sort": {"p"}}}, []string{"sort", "pause"}},
		{"esc", ov{ScreenGlobal: {"quit": {"esc"}}}, []string{"esc", "back"}},
		{"ctrl+c", ov{ScreenAgents: {"why": {"Ctrl+C"}}}, []string{"ctrl+c"}},
		{"question", ov{ScreenGlobal: {"pause": {"?"}}}, []string{"?", "help"}},
		{"unbind esc", ov{ScreenGlobal: {"back": {"b"}}}, []string{"can't be unbound"}},
		{"unbind help", ov{ScreenGlobal: {"help": {"F1"}}}, []string{"can't be unbound"}},
	}
	for _, c := range cases {
		_, err := NewKeyMap(c.ov)
		if err == nil {
			t.Errorf("%s: want error", c.name)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: error %q lacks %q", c.name, err, w)
			}
		}
	}
	good := []ov{
		{ScreenAgents: {"open": {"enter", "l"}}},                         // same action on a screen
		{ScreenAgents: {"why": {"x"}}, ScreenIssueList: {"sort": {"x"}}}, // same key, different screens
		{ScreenGlobal: {"help": {"?", "F1"}}},
		{ScreenIssueList: {"sort": {"s", "o"}}}, // o hides open_browser? checked below
	}
	for i, o := range good[:3] {
		if _, err := NewKeyMap(o); err != nil {
			t.Errorf("good[%d]: %v", i, err)
		}
	}
	if _, err := NewKeyMap(good[3]); err == nil {
		t.Error("sort on o must hide open_browser")
	}
	for _, o := range []ov{
		{"nope": {"quit": {"q"}}},
		{ScreenGlobal: {"nope": {"q"}}},
		{ScreenAgents: {"nope": {"q"}}},
		{ScreenGlobal: {"quit": {"shift+q"}}},
		{ScreenGlobal: {"quit": {}}},
	} {
		if _, err := NewKeyMap(o); err == nil {
			t.Errorf("%v: want error", o)
		}
	}
}

func TestRegistry_Defaults(t *testing.T) {
	name := regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	seen := map[string]bool{}
	used := map[Screen]bool{}
	for _, a := range actionTable {
		id := string(a.Screen) + "/" + a.Name
		if seen[id] {
			t.Errorf("duplicate action %s", id)
		}
		seen[id] = true
		used[a.Screen] = true
		if !name.MatchString(a.Name) {
			t.Errorf("%s: name is not snake_case", id)
		}
		if a.Desc == "" || len(a.Keys) == 0 {
			t.Errorf("%s: needs a description and a key", id)
		}
		if !knownScreen(a.Screen) {
			t.Errorf("%s: unknown screen", id)
		}
		for _, key := range a.Keys {
			if n, err := NormalizeKey(key); err != nil || n != key {
				t.Errorf("%s: default key %q: %q, %v", id, key, n, err)
			}
		}
	}
	for _, s := range allScreens {
		if !used[s] {
			t.Errorf("screen %s has no actions", s)
		}
	}
	k, err := NewKeyMap(nil)
	if err != nil {
		t.Fatal(err)
	}
	if errs := k.Validate(); len(errs) != 0 {
		t.Errorf("defaults conflict: %v", errs)
	}
	for key, action := range fixedKeys {
		if n, _ := k.Resolve(ScreenGlobal, key); n != action {
			t.Errorf("fixed key %s resolves to %q, want %s", key, n, action)
		}
	}
}

func TestRegistry_MatchesHandlers(t *testing.T) {
	k, err := NewKeyMap(nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		screen Screen
		key    string
		want   string
	}{
		{ScreenAgents, "h", "needs_human"}, {ScreenAgents, "H", "hold"}, {ScreenAgents, "t", "retry"},
		{ScreenAgents, "a", "approve"}, {ScreenAgents, "w", "why"}, {ScreenAgents, "R", "reload"},
		{ScreenAgents, "enter", "open"}, {ScreenAgents, "left", "move_left"},
		{ScreenGlobal, "tab", "next_view"}, {ScreenGlobal, "shift+tab", "prev_view"},
		{ScreenGlobal, "ctrl+l", "redraw"}, {ScreenGlobal, "=", "slot_up"}, {ScreenGlobal, "_", "slot_down"},
		{ScreenDashboard, "n", "run_now"}, {ScreenDashboard, "]", "budget_up"}, {ScreenDashboard, "[", "budget_down"}, {ScreenDashboard, "j", "move_down"},
		{ScreenMasterDetail, "]", "next_tab"}, {ScreenMasterDetail, "end", "follow"},
		{ScreenMasterDetail, "ctrl+u", "page_up"},
		{ScreenIssueList, "/", "search"}, {ScreenIssueList, "F", "state_prev"},
		{ScreenIssueList, "S", "sort_reverse"}, {ScreenIssueList, "l", "filter_bar"},
		{ScreenIssueDetail, "j", "next_blocked"}, {ScreenIssueDetail, "down", "move_down"},
		{ScreenJob, "k", "move_up"}, {ScreenScanner, "pgdown", "page_down"},
		{ScreenConfig, "c", "config"}, {ScreenTimeline, "esc", "back"},
	}
	for _, c := range cases {
		if got, _ := k.Resolve(c.screen, c.key); got != c.want {
			t.Errorf("%s %q = %q, want %q", c.screen, c.key, got, c.want)
		}
	}
	if got := k.Keys(ScreenAgents, "hold"); len(got) != 1 || got[0] != "H" {
		t.Errorf("Keys = %v", got)
	}
}

func TestBudgetActionsRemappable(t *testing.T) {
	k, err := newKeyMap(map[Screen]map[string][]string{ScreenDashboard: {"budget_up": {"+"}}})
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := k.Resolve(ScreenDashboard, "+"); !ok || n != "budget_up" {
		t.Errorf("remapped key: %q %v", n, ok)
	}
	if _, ok := k.Resolve(ScreenDashboard, "]"); ok {
		t.Error("old key must stop resolving")
	}
	if n, _ := k.Resolve(ScreenDashboard, "["); n != "budget_down" {
		t.Errorf("budget_down: %q", n)
	}
}

func TestNewKeyMapAll(t *testing.T) {
	type ov = map[Screen]map[string][]string
	cases := []struct {
		name     string
		ov       ov
		wantOK   bool
		wantErrs int      // exact count when > 0
		want     []string // substrings, each must appear in some error
	}{
		{"nil overrides", nil, true, 0, nil},
		{"valid override", ov{ScreenAgents: {"open": {"enter", "l"}}}, true, 0, nil},
		{"empty key list", ov{ScreenGlobal: {"quit": {}}}, false, 1, []string{"empty key list", "keyboard.global.quit"}},
		{"unknown key", ov{ScreenGlobal: {"quit": {"shift+q"}}}, false, 1, nil},
		{"single validation failure", ov{ScreenAgents: {"why": {"n"}}}, false, 0, []string{"wake", "why"}},
		{"several validation failures", ov{ScreenAgents: {"why": {"n"}}, ScreenGlobal: {"pause": {"q"}}}, false, 0, []string{"why", "pause"}},
	}
	for _, c := range cases {
		k, errs := NewKeyMapAll(c.ov)
		_, single := NewKeyMap(c.ov)
		if c.wantOK {
			if k == nil || errs != nil {
				t.Errorf("%s: got map %v, errs %v; want map and no errors", c.name, k, errs)
			} else if v := k.Validate(); len(v) != 0 {
				t.Errorf("%s: Validate = %v", c.name, v)
			}
			if single != nil {
				t.Errorf("%s: NewKeyMap failed: %v", c.name, single)
			}
			continue
		}
		if k != nil {
			t.Errorf("%s: want nil map", c.name)
		}
		if len(errs) == 0 {
			t.Errorf("%s: want errors", c.name)
		}
		if c.wantErrs > 0 && len(errs) != c.wantErrs {
			t.Errorf("%s: got %d errors, want %d: %v", c.name, len(errs), c.wantErrs, errs)
		}
		if single == nil {
			t.Errorf("%s: NewKeyMap should also fail", c.name)
		}
		for _, e := range errs {
			if !strings.HasPrefix(e.Error(), "keyboard.") {
				t.Errorf("%s: error %q lacks key path prefix", c.name, e)
			}
		}
		for _, w := range c.want {
			found := false
			for _, e := range errs {
				found = found || strings.Contains(e.Error(), w)
			}
			if !found {
				t.Errorf("%s: no error mentions %q: %v", c.name, w, errs)
			}
		}
	}
}

func TestDashboardFullLog(t *testing.T) {
	k, _ := NewKeyMap(nil)
	if n, _ := k.Resolve(ScreenDashboard, "l"); n != "full_log" {
		t.Errorf("default l: %q", n)
	}
	r, err := NewKeyMap(map[Screen]map[string][]string{ScreenDashboard: {"full_log": {"L"}}})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := r.Resolve(ScreenDashboard, "L"); n != "full_log" {
		t.Errorf("remapped L: %q", n)
	}
	if n, _ := r.Resolve(ScreenDashboard, "l"); n != "" {
		t.Errorf("old l still bound: %q", n)
	}
}

func TestDashboardStarterUpdate(t *testing.T) {
	k, _ := NewKeyMap(nil)
	if n, _ := k.Resolve(ScreenDashboard, "U"); n != "starter_update" {
		t.Errorf("default U: %q", n)
	}
	r, err := NewKeyMap(map[Screen]map[string][]string{ScreenDashboard: {"starter_update": {"P"}}})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := r.Resolve(ScreenDashboard, "P"); n != "starter_update" {
		t.Errorf("remapped P: %q", n)
	}
	if n, _ := r.Resolve(ScreenDashboard, "U"); n != "" {
		t.Errorf("old U still bound: %q", n)
	}
}

func TestStarterToggleKey(t *testing.T) {
	k, _ := NewKeyMap(nil)
	if n, _ := k.Resolve(ScreenDashboard, "space"); n != "starter_toggle" {
		t.Errorf("space = %q", n)
	}
	r, err := NewKeyMap(map[Screen]map[string][]string{ScreenDashboard: {"starter_toggle": {"T"}}})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := r.Resolve(ScreenDashboard, "T"); n != "starter_toggle" {
		t.Errorf("T = %q", n)
	}
}

func TestStarterUpdateOnConfig(t *testing.T) {
	k, err := NewKeyMap(nil)
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := k.Resolve(ScreenConfig, "U"); !ok || a != "starter_update" {
		t.Errorf("U on config = %q, %v", a, ok)
	}
	k, err = NewKeyMap(map[Screen]map[string][]string{ScreenConfig: {"starter_update": {"P"}}})
	if err != nil {
		t.Fatal(err)
	}
	if a, _ := k.Resolve(ScreenConfig, "P"); a != "starter_update" {
		t.Errorf("remapped P on config = %q", a)
	}
}
