package closeout

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func policyDoc(extra string) []byte {
	return []byte("---\nrole: engineer\nstatus: done\nattempt: 1\n" + extra + "---\nsummary\n")
}

func TestParsePolicyKeys(t *testing.T) {
	rf, err := Parse(policyDoc("size: m\nrisk: Medium\nareas: [Security, api]\npaths: [internal/a.go, docs/x.md]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if rf.Size != "M" || rf.Risk != "medium" || !reflect.DeepEqual(rf.Areas, []string{"security", "api"}) ||
		!reflect.DeepEqual(rf.Paths, []string{"internal/a.go", "docs/x.md"}) {
		t.Errorf("got %+v", rf)
	}
}

func TestParsePolicyBad(t *testing.T) {
	many := "[" + strings.Repeat("a, ", 60) + "a]"
	for name, extra := range map[string]string{
		"size":       "size: huge\n",
		"risk":       "risk: none\n",
		"area":       "areas: ['a`b']\n",
		"too many":   "paths: " + many + "\n",
		"empty path": "paths: ['']\n",
	} {
		if _, err := Parse(policyDoc(extra)); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: err = %v, want malformed", name, err)
		}
	}
}

func TestCheckPolicyStage(t *testing.T) {
	rf := RoleFile{Role: "engineer", Status: "done", Attempt: 1, Size: "S"}
	if err := rf.check(Job{Stage: StageTriage, Role: "engineer"}); err != nil {
		t.Errorf("engineer: %v", err)
	}
	rf.Role = "w"
	if err := rf.check(Job{Stage: StageWorker, Role: "w"}); !errors.Is(err, ErrMalformed) {
		t.Errorf("worker: err = %v, want malformed", err)
	}
}
