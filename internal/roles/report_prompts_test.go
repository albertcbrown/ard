package roles

import (
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
)

func TestStarterPromptsNameReportHeadings(t *testing.T) {
	paths := []string{
		"triage/lead", "triage/engineer", "triage/architect", "triage/product-manager",
		"triage/designer", "triage/documentation-planner",
		"reviewers/eng-review", "reviewers/license-review", "reviewers/product-manager-review", "reviewers/security-review",
		"workers/engineer",
	}
	heads := []string{"## Tried", "## Stuck at", "## Decision needed", "## Smallest next step"}
	for _, p := range paths {
		b, err := FS.ReadFile(p + "/prompt.txt")
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		last := -1
		for _, h := range heads {
			i := strings.Index(s, `"`+h+`"`)
			if i <= last {
				t.Errorf("%s: heading %q missing or out of order", p, h)
			}
			last = i
		}
		// The needs-human example parses to a real decision line.
		i := strings.Index(s, "status: needs-human\nattempt: 1\n---\n")
		if i < 0 {
			t.Errorf("%s: no needs-human example", p)
			continue
		}
		body := s[i:]
		body = body[:strings.Index(body, "\n```")]
		if d := closeout.ParseReport(body).Decision; d == "" {
			t.Errorf("%s: needs-human example has no decision line", p)
		}
	}
}
