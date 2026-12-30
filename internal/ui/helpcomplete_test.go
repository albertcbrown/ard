package ui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/keymap"
)

// rawHelp maps each screen that has a help page to its unexpanded help rows.
// Binding rows use {action} tokens, so a bare key in prose never counts.
var rawHelp = map[keymap.Screen][]helpSection{
	keymap.ScreenDashboard:    dashHelp(),
	keymap.ScreenAgents:       stagesHelp(),
	keymap.ScreenMasterDetail: masterDetailHelp(),
	keymap.ScreenTimeline:     timelineHelp(),
	keymap.ScreenCalm:         calmHelp(),
	keymap.ScreenIssueList:    issueListHelp(),
	keymap.ScreenConfig:       configHelp,
	keymap.ScreenJob:          jobPageHelp(),
	keymap.ScreenIssueDetail:  detailHelp(),
	keymap.ScreenScanner:      scannerHelp(),
}

// helpAllow lists "screen/action" pairs that need no row of their own. Each
// value says why.
var helpAllow = map[string]string{}

// missingFromHelp returns the actions bound on a screen that no help row
// names with an {action} token (also {action+} or {action:N}). Log-scope
// actions may be named by the screens that embed a log. allow is the set of
// "screen/action" pairs exempt from the check.
func missingFromHelp(s keymap.Screen, actions []keymap.Action, help string, allow map[string]string) []string {
	var out []string
	for _, a := range actions {
		if _, ok := allow[string(s)+"/"+a.Name]; ok {
			continue
		}
		re := regexp.MustCompile(`\{` + regexp.QuoteMeta(a.Name) + `(\+)?(:\d+)?\}`)
		if (a.Name == "page_up" || a.Name == "page_down") && strings.Contains(help, "{paging}") {
			continue // {paging} expands to both page keys
		}
		if !re.MatchString(help) {
			out = append(out, string(s)+"/"+a.Name)
		}
	}
	return out
}

func TestHelpListsEveryScreenBinding(t *testing.T) {
	km, err := keymap.NewKeyMap(nil)
	if err != nil {
		t.Fatal(err)
	}
	for s, secs := range rawHelp {
		var rows []string
		for _, sec := range secs {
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
	got := missingFromHelp(keymap.ScreenConfig, acts, "  {listed}   does a thing; unlisted Z in prose", map[string]string{"config/excused": "test"})
	if len(got) != 1 || got[0] != "config/unlisted" {
		t.Errorf("missing = %v, want [config/unlisted]", got)
	}
}
