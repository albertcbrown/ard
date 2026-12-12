package agentjob

import (
	"fmt"
	"strings"
	"testing"
)

func TestOpenIssues(t *testing.T) {
	var list []OpenIssue
	for i := 1; i <= MaxOpenIssues+3; i++ {
		list = append(list, OpenIssue{Number: i, Title: "t\nitle", Files: []string{"a.go"}})
	}
	list[0].Files = nil
	for i := 0; i < 30; i++ {
		list[1].Files = append(list[1].Files, fmt.Sprintf("f%d.go", i))
	}
	got := string(OpenIssues(list))
	if !strings.HasPrefix(got, UntrustedHeader) {
		t.Fatal("missing untrusted header")
	}
	for _, want := range []string{"### #1 t itle", "no plan yet", "f18.go", "(3 more omitted)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(got, "f19.go") || strings.Contains(got, "### #51") {
		t.Error("caps not applied")
	}
	if !strings.Contains(string(OpenIssues(nil)), "None.") {
		t.Error("empty list")
	}
}
