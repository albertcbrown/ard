// Package keymap defines the remappable actions of the command center, their
// default keys and the screen scopes they belong to (Screen, Action).
package keymap

import (
	"fmt"
	"strconv"
	"strings"
)

// Screen names the scope of an action: global, or one screen of the command
// center. The values are the config vocabulary, so they must stay stable.
type Screen string

// The Screen constants below name every scope an Action can belong to:
// ScreenGlobal, then one per screen or sub-mode of the command center.
const (
	ScreenGlobal       Screen = "global"
	ScreenDashboard    Screen = "dashboard"     // view 1
	ScreenAgents       Screen = "agents"        // view 2
	ScreenMasterDetail Screen = "master_detail" // view 3
	ScreenTimeline     Screen = "timeline"      // view 4
	ScreenCalm         Screen = "calm"          // view 5
	ScreenIssueList    Screen = "issue_list"    // view 6
	ScreenIssueDetail  Screen = "issue_detail"  // the issue page
	ScreenJob          Screen = "job"           // the job page
	ScreenScanner      Screen = "scanner"       // the scanner page
	ScreenConfig       Screen = "config"        // the config screen
	// ScreenLog is the log scroll sub-mode, used while a log has focus on view
	// 3, the job page and the scanner page.
	ScreenLog Screen = "log"
)

// allScreens lists every scope, global first, in a fixed order.
var allScreens = []Screen{
	ScreenGlobal, ScreenDashboard, ScreenAgents, ScreenMasterDetail, ScreenTimeline,
	ScreenCalm, ScreenIssueList, ScreenIssueDetail, ScreenJob, ScreenScanner, ScreenConfig, ScreenLog,
}

// Action is one remappable command: a stable snake_case name, its scope, its
// default keys and a plain-words description. The unique key is (Screen, Name).
type Action struct {
	Name   string
	Screen Screen
	Keys   []string
	Desc   string
}

// each expands one action over several screens.
func each(name, desc string, keys []string, screens ...Screen) []Action {
	out := make([]Action, 0, len(screens))
	for _, s := range screens {
		out = append(out, Action{Name: name, Screen: s, Keys: keys, Desc: desc})
	}
	return out
}

func g(name, desc string, keys ...string) Action {
	return Action{Name: name, Screen: ScreenGlobal, Keys: keys, Desc: desc}
}

func sc(s Screen, name, desc string, keys ...string) Action {
	return Action{Name: name, Screen: s, Keys: keys, Desc: desc}
}

// actionTable is the registry of every command-center action. Defaults equal
// the keys the handlers use today. Fixed keys (see fixedKeys) and input modes
// (search text, filter bar, the y/N prompt's enter = cancel) are not rows.
var actionTable = buildActionTable()

func buildActionTable() []Action {
	t := []Action{
		g("quit", "ask to quit", "q"),
		g("force_quit", "quit at once", "ctrl+c"),
		g("help", "show or hide the key help", "?"),
		g("back", "go back, close or cancel", "esc"),
		g("redraw", "redraw the screen", "r", "ctrl+l"),
		g("confirm", "confirm a y/N prompt", "y"),
		g("open", "open the selected item", "enter"),
		g("next_view", "go to the next view", "tab"),
		g("prev_view", "go to the previous view", "shift+tab"),
		g("view_dashboard", "go to view 1, the dashboard", "1"),
		g("view_agents", "go to view 2, the agents", "2"),
		g("view_master_detail", "go to view 3, master-detail", "3"),
		g("view_timeline", "go to view 4, the timeline", "4"),
		g("view_calm", "go to view 5, the calm view", "5"),
		g("view_issue_list", "go to view 6, the issue list", "6"),
		g("pause", "pause or resume the loop", "p"),
		g("slot_up", "add a worker slot", "+", "="),
		g("slot_down", "remove a worker slot", "-", "_"),
		g("needs_human", "hold the selected issue for a human, or release it", "h"),
		g("hold", "put the selected issue on hold, or release it", "H"),
		g("retry", "retry the selected issue", "t"),
		g("approve", "approve the selected plan", "a"),
		g("open_browser", "open the selected issue or pull request in the browser", "o"),
		g("config", "show or hide the config screen", "c"),
		g("operator_zoom", "zoom or restore the operator pane", "z"),
		g("operator_focus", "type to the operator", ":"),

		sc(ScreenDashboard, "move_left", "move focus to the box on the left", "left"),
		sc(ScreenDashboard, "move_right", "move focus to the box on the right", "right"),
		sc(ScreenDashboard, "run_now", "run the scanner of the selected loop row now", "n"),
		sc(ScreenDashboard, "budget_up", "raise today's spend cap by $10", "]"),
		sc(ScreenDashboard, "budget_down", "lower today's spend cap by $10", "["),
		sc(ScreenDashboard, "full_log", "open the full controller log (serve.log)", "l"),
		sc(ScreenDashboard, "starter_update", "apply an update of the starter .ard/ files (opens the ard-init PR)", "U"),
		sc(ScreenDashboard, "starter_toggle", "toggle an edited file in the starter update dialog between keep mine and replace with the starter", "space"),

		sc(ScreenConfig, "starter_update", "apply an update of the starter .ard/ files (opens the ard-init PR)", "U"),

		sc(ScreenScanner, "run_now", "run this scanner now", "n"),
		sc(ScreenAgents, "move_left", "go to the previous stage", "left"),
		sc(ScreenAgents, "move_right", "go to the next stage", "right"),
		sc(ScreenAgents, "why", "show or hide why the card is where it is", "w"),
		sc(ScreenAgents, "wake", "wake the stage now", "n"),
		sc(ScreenAgents, "reload", "reload the snapshot", "R"),
		sc(ScreenAgents, "search", "search the issue list", "/"),

		sc(ScreenMasterDetail, "prev_tab", "previous detail tab", "["),
		sc(ScreenMasterDetail, "next_tab", "next detail tab", "]"),
		sc(ScreenMasterDetail, "raw_log", "cycle the log view (transcript, parsed, raw)", "v"),
		sc(ScreenMasterDetail, "follow", "follow the end of the log", "G", "end"),

		sc(ScreenJob, "raw_log", "cycle the log view (transcript, parsed, raw)", "v"),
		sc(ScreenJob, "follow", "follow the end of a live log", "G", "end"),
		sc(ScreenJob, "toggle_prompt", "collapse or expand the prompt header of the log", "i"),

		sc(ScreenLog, "autoscroll", "toggle autoscroll (follow the end of the log)", "s"),
		sc(ScreenLog, "scroll_top", "scroll to the top of the log", "g", "home"),
		sc(ScreenLog, "scroll_bottom", "scroll to the end of the log and resume autoscroll", "G", "end"),
		sc(ScreenLog, "scroll_up", "scroll the log up a line", "up"),
		sc(ScreenLog, "scroll_down", "scroll the log down a line", "down"),
		sc(ScreenLog, "scroll_page_up", "scroll the log up a page", "pgup", "ctrl+u"),
		sc(ScreenLog, "scroll_page_down", "scroll the log down a page", "pgdown", "ctrl+d"),
		sc(ScreenLog, "wrap", "toggle line wrap", "w"),
		sc(ScreenLog, "full_screen", "toggle full screen of the log", "f"),
		sc(ScreenLog, "scroll_left", "scroll the log left (wrap off)", "left"),
		sc(ScreenLog, "scroll_right", "scroll the log right (wrap off)", "right"),
		sc(ScreenLog, "filter", "filter the log by a regular expression (tab switches to search)", "/"),
		sc(ScreenLog, "search", "highlight matches of a regular expression without hiding lines", "ctrl+f"),
		sc(ScreenLog, "match_next", "jump to the next match", "n"),
		sc(ScreenLog, "match_prev", "jump to the previous match", "N"),
		sc(ScreenLog, "mark", "insert a marker at the end of a live log", "m"),

		sc(ScreenIssueList, "search", "search issues", "/"),
		sc(ScreenIssueList, "reload", "reload the snapshot", "R"),
		sc(ScreenIssueList, "state_next", "next state filter", "f"),
		sc(ScreenIssueList, "state_prev", "previous state filter", "F"),
		sc(ScreenIssueList, "filter_bar", "open the status and label filter bar", "l"),
		sc(ScreenIssueList, "sort", "change the sort column", "s"),
		sc(ScreenIssueList, "sort_reverse", "reverse the sort order", "S"),

		sc(ScreenIssueDetail, "open_pr", "open the pull request in the browser", "O"),
		sc(ScreenIssueDetail, "next_blocked", "go to the next blocked issue", "j"),
		sc(ScreenIssueDetail, "prev_blocked", "go to the previous blocked issue", "k"),
		sc(ScreenIssueDetail, "panel_left", "focus the previous panel", "left"),
		sc(ScreenIssueDetail, "panel_right", "focus the next panel", "right"),
		sc(ScreenIssueDetail, "scroll_top", "scroll to the top of the Description", "home"),
		sc(ScreenIssueDetail, "scroll_bottom", "scroll to the end of the Description", "end"),
		sc(ScreenIssueDetail, "full_screen", "open or close the full-page Description", "f"),
	}
	down, up := []string{"j", "down"}, []string{"k", "up"}
	t = append(t, each("move_down", "move the selection down", down,
		ScreenDashboard, ScreenAgents, ScreenMasterDetail, ScreenTimeline, ScreenCalm, ScreenIssueList, ScreenJob, ScreenScanner, ScreenConfig)...)
	t = append(t, each("move_up", "move the selection up", up,
		ScreenDashboard, ScreenAgents, ScreenMasterDetail, ScreenTimeline, ScreenCalm, ScreenIssueList, ScreenJob, ScreenScanner, ScreenConfig)...)
	t = append(t, sc(ScreenIssueDetail, "move_down", "select the next row, or scroll the Description down a line", "down"),
		sc(ScreenIssueDetail, "move_up", "select the previous row, or scroll the Description up a line", "up"))
	t = append(t, each("page_down", "scroll a page down", []string{"pgdown", "ctrl+d"},
		ScreenMasterDetail, ScreenIssueList, ScreenIssueDetail, ScreenJob, ScreenScanner)...)
	t = append(t, each("page_up", "scroll a page up", []string{"pgup", "ctrl+u"},
		ScreenMasterDetail, ScreenIssueList, ScreenIssueDetail, ScreenJob, ScreenScanner)...)
	return t
}

// fixedKeys are keys that cannot be unbound or given to another action. Each
// maps to the one global action that owns it.
var fixedKeys = map[string]string{
	"esc":    "back",
	"ctrl+c": "force_quit",
	"?":      "help",
}

var keyNames = map[string]bool{
	"enter": true, "esc": true, "tab": true, "shift+tab": true, "space": true,
	"backspace": true, "delete": true, "up": true, "down": true, "left": true,
	"right": true, "pgup": true, "pgdown": true, "home": true, "end": true,
}

func isFuncKey(s string) bool {
	if !strings.HasPrefix(s, "f") {
		return false
	}
	n, err := strconv.Atoi(s[1:])
	return err == nil && n >= 1 && n <= 12 && strconv.Itoa(n) == s[1:]
}

func isBaseKey(s string) bool {
	return keyNames[s] || isFuncKey(s) || (len([]rune(s)) == 1 && s != " ")
}

// NormalizeKey checks one key name and returns its canonical form. A single
// character is kept as written (an uppercase letter is Shift+letter); names
// and ctrl+/alt+ combos are case-insensitive and returned in lower case.
func NormalizeKey(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("empty key name")
	}
	if s == " " {
		return "space", nil
	}
	if rs := []rune(s); len(rs) == 1 {
		if rs[0] < ' ' || rs[0] == 0x7f {
			return "", fmt.Errorf("invalid key %q", s)
		}
		return s, nil
	}
	l := strings.ToLower(s)
	if rest, ok := strings.CutPrefix(l, "shift+"); ok && rest != "tab" {
		if rs := []rune(rest); len(rs) == 1 {
			return "", fmt.Errorf("invalid key %q: write %q for Shift+%s", s, strings.ToUpper(rest), rest)
		}
		return "", fmt.Errorf("invalid key %q: only shift+tab is a named Shift key; write an uppercase letter for Shift+letter", s)
	}
	for _, mod := range []string{"ctrl+", "alt+"} {
		if rest, ok := strings.CutPrefix(l, mod); ok {
			if !isBaseKey(rest) || strings.HasPrefix(rest, "shift+") {
				return "", fmt.Errorf("invalid key %q", s)
			}
			return mod + rest, nil
		}
	}
	if isBaseKey(l) {
		return l, nil
	}
	return "", fmt.Errorf("invalid key %q", s)
}

// ParseKeys reads a key value: a string or a list of strings. It returns the
// normalized keys with duplicates removed, in order.
func ParseKeys(v any) ([]string, error) {
	var raw []string
	switch x := v.(type) {
	case string:
		raw = []string{x}
	case []string:
		raw = x
	case []any:
		for _, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, fmt.Errorf("key list entry %v is not a string", e)
			}
			raw = append(raw, s)
		}
	default:
		return nil, fmt.Errorf("a key must be a string or a list of strings, not %T", v)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty key list")
	}
	var out []string
	seen := map[string]bool{}
	for _, r := range raw {
		k, err := NormalizeKey(r)
		if err != nil {
			return nil, err
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out, nil
}

// KeyMap is the effective key map: defaults with overrides applied.
type KeyMap struct {
	rows map[Screen][]Action
	// overGlobal[s] holds the global action names that screen s overrides.
	overGlobal map[Screen]map[string]bool
}

// AllScreens returns every scope, global first, in the registry order.
func AllScreens() []Screen { return append([]Screen(nil), allScreens...) }

// Actions returns the effective rows of one scope in registry order. The
// returned Keys are copies.
func (k *KeyMap) Actions(screen Screen) []Action {
	rows := k.rows[screen]
	out := make([]Action, len(rows))
	for i, a := range rows {
		a.Keys = append([]string(nil), a.Keys...)
		out[i] = a
	}
	return out
}

func knownScreen(s Screen) bool {
	for _, a := range allScreens {
		if a == s {
			return true
		}
	}
	return false
}

// NewKeyMap builds the effective map from overrides (scope, then action name,
// then keys) and rejects conflicts. Nil overrides give the defaults. A screen
// may override a global action's name to rebind it for that screen only.
func NewKeyMap(overrides map[Screen]map[string][]string) (*KeyMap, error) {
	k, err := newKeyMap(overrides)
	if err != nil {
		return nil, err
	}
	if errs := k.Validate(); len(errs) > 0 {
		return nil, errs[0]
	}
	return k, nil
}

func newKeyMap(overrides map[Screen]map[string][]string) (*KeyMap, error) {
	k := &KeyMap{rows: map[Screen][]Action{}, overGlobal: map[Screen]map[string]bool{}}
	norm := map[Screen]map[string][]string{}
	for _, s := range allScreens {
		ov := overrides[s]
		for name, keys := range ov {
			if !knownScreen(s) {
				break
			}
			if len(keys) == 0 {
				return nil, fmt.Errorf("keyboard.%s.%s: empty key list", s, name)
			}
			var nk []string
			seen := map[string]bool{}
			for _, raw := range keys {
				n, err := NormalizeKey(raw)
				if err != nil {
					return nil, fmt.Errorf("keyboard.%s.%s: %w", s, name, err)
				}
				if !seen[n] {
					seen[n] = true
					nk = append(nk, n)
				}
			}
			if norm[s] == nil {
				norm[s] = map[string][]string{}
			}
			norm[s][name] = nk
		}
	}
	for s := range overrides {
		if !knownScreen(s) {
			return nil, fmt.Errorf("keyboard.%s: unknown screen", s)
		}
	}
	for _, a := range actionTable {
		if keys, ok := norm[a.Screen][a.Name]; ok {
			a.Keys = keys
		}
		k.rows[a.Screen] = append(k.rows[a.Screen], a)
	}
	for _, s := range allScreens {
		for name, keys := range norm[s] {
			if has(k.rows[s], name) && actionDeclared(s, name) {
				continue
			}
			var ga *Action
			if s != ScreenGlobal {
				for i := range actionTable {
					if actionTable[i].Screen == ScreenGlobal && actionTable[i].Name == name {
						ga = &actionTable[i]
					}
				}
			}
			if ga == nil {
				return nil, fmt.Errorf("keyboard.%s.%s: unknown action", s, name)
			}
			a := *ga
			a.Screen, a.Keys = s, keys
			k.rows[s] = append(k.rows[s], a)
			if k.overGlobal[s] == nil {
				k.overGlobal[s] = map[string]bool{}
			}
			k.overGlobal[s][name] = true
		}
	}
	return k, nil
}

func has(rows []Action, name string) bool {
	for _, a := range rows {
		if a.Name == name {
			return true
		}
	}
	return false
}

func actionDeclared(s Screen, name string) bool {
	for _, a := range actionTable {
		if a.Screen == s && a.Name == name {
			return true
		}
	}
	return false
}

// Resolve returns the action a key triggers on a screen: the screen's own
// bindings first, then the global ones (except actions the screen rebinds).
func (k *KeyMap) Resolve(screen Screen, key string) (string, bool) {
	for _, a := range k.rows[screen] {
		for _, kk := range a.Keys {
			if kk == key {
				return a.Name, true
			}
		}
	}
	if screen == ScreenGlobal {
		return "", false
	}
	for _, a := range k.rows[ScreenGlobal] {
		if k.overGlobal[screen][a.Name] {
			continue
		}
		for _, kk := range a.Keys {
			if kk == key {
				return a.Name, true
			}
		}
	}
	return "", false
}

// Keys returns the effective keys of an action on a screen: the screen's own
// binding, else the global one. It returns nil for an unknown action.
func (k *KeyMap) Keys(screen Screen, name string) []string {
	for _, a := range k.rows[screen] {
		if a.Name == name {
			return append([]string(nil), a.Keys...)
		}
	}
	for _, a := range k.rows[ScreenGlobal] {
		if a.Name == name {
			return append([]string(nil), a.Keys...)
		}
	}
	return nil
}

// Validate reports every conflict: two actions on one key in a scope, a
// screen key hiding a global action, and fixed keys moved or unbound.
func (k *KeyMap) Validate() []error {
	var errs []error
	for _, s := range allScreens {
		byKey := map[string]string{}
		for _, a := range k.rows[s] {
			for _, key := range a.Keys {
				if owner, ok := fixedKeys[key]; ok && owner != a.Name {
					errs = append(errs, fmt.Errorf("keyboard.%s.%s: %q can't be rebound: it always means %s", s, a.Name, key, owner))
				}
				if other, ok := byKey[key]; ok && other != a.Name {
					errs = append(errs, fmt.Errorf("keyboard.%s: key %q is bound to both %s and %s", s, key, other, a.Name))
				}
				byKey[key] = a.Name
				if s == ScreenGlobal {
					continue
				}
				for _, ga := range k.rows[ScreenGlobal] {
					if k.overGlobal[s][ga.Name] || ga.Name == a.Name {
						continue
					}
					for _, gk := range ga.Keys {
						if gk == key {
							errs = append(errs, fmt.Errorf("keyboard.%s.%s: key %q hides the global action %s", s, a.Name, key, ga.Name))
						}
					}
				}
			}
			for key, owner := range fixedKeys {
				if a.Name != owner {
					continue
				}
				found := false
				for _, kk := range a.Keys {
					found = found || kk == key
				}
				if !found {
					errs = append(errs, fmt.Errorf("keyboard.%s.%s: %q can't be unbound", s, a.Name, key))
				}
			}
		}
	}
	return errs
}

// NewKeyMapAll is NewKeyMap but reports every problem, not only the first.
// Each error text starts with the key path ("keyboard.agents.quit: ").
func NewKeyMapAll(overrides map[Screen]map[string][]string) (*KeyMap, []error) {
	k, err := newKeyMap(overrides)
	if err != nil {
		return nil, []error{err}
	}
	if errs := k.Validate(); len(errs) > 0 {
		return nil, errs
	}
	return k, nil
}
