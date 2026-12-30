package ui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/keymap"
)

// helpViews maps each screen that has a help page to the view that builds it.
var helpViews = map[keymap.Screen]int{
	keymap.ScreenDashboard:    1,
	keymap.ScreenAgents:       2,
	keymap.ScreenMasterDetail: 3,
	keymap.ScreenTimeline:     4,
	keymap.ScreenCalm:         5,
	keymap.ScreenIssueList:    6,
	keymap.ScreenConfig:       viewConfig,
	keymap.ScreenJob:          viewJobPage,
	keymap.ScreenIssueDetail:  viewDetail,
}

// helpAllow lists "screen/action" pairs that need no row of their own. Each
// value says why.
var helpAllow = map[string]string{}

// missingFromHelp returns the actions bound on a screen whose key appears in
// no help row, neither as a {action} token nor as a key label. allow is the
// set of "screen/action" pairs exempt from the check.
func missingFromHelp(s keymap.Screen, actions []keymap.Action, help string, allow map[string]string) []string {
	var out []string
	for _, a := range actions {
		if _, ok := allow[string(s)+"/"+a.Name]; ok {
			continue
		}
		found := false
		for _, k := range a.Keys {
			re := regexp.MustCompile(`(^|[\s/,(])` + regexp.QuoteMeta(helpKey(k)) + `($|[\s/,):;])`)
			if re.MatchString(help) {
				found = true
			}
		}
		if !found {
			out = append(out, string(s)+"/"+a.Name)
		}
	}
	return out
}

func TestHelpListsEveryScreenBinding(t *testing.T) {
	m := Model{}
	km, err := keymap.NewKeyMap(nil)
	if err != nil {
		t.Fatal(err)
	}
	for s, view := range helpViews {
		var rows []string
		for _, sec := range m.helpFor(view) {
			rows = append(append(rows, sec.Title), sec.Rows...)
		}
		help := strings.Join(rows, "\n")
		for _, miss := range missingFromHelp(s, km.Actions(s), help, helpAllow) {
			t.Errorf("bound but not in %s help: %s", s, miss)
		}
	}
}

func TestHelpCompletenessDetectsGap(t *testing.T) {
	acts := []keymap.Action{
		{Name: "listed", Keys: []string{"a"}},
		{Name: "unlisted", Keys: []string{"Z"}},
		{Name: "excused", Keys: []string{"Y"}},
	}
	got := missingFromHelp(keymap.ScreenConfig, acts, "  a   does a thing", map[string]string{"config/excused": "test"})
	if len(got) != 1 || got[0] != "config/unlisted" {
		t.Errorf("missing = %v, want [config/unlisted]", got)
	}
}
