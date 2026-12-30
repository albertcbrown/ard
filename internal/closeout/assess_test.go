package closeout

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseAssessment(t *testing.T) {
	front := func(extra string) []byte {
		return []byte("---\nrole: engineer\nstatus: done\nattempt: 1\n" + extra + "---\nsummary\n")
	}
	tests := []struct {
		name    string
		in      string
		size    string
		risk    string
		areas   []string
		wantErr string
	}{
		{"none", "", "", "", nil, ""},
		{"all", "size: L\nrisk: high\nareas: [security, privacy]\n", "L", "high", []string{"security", "privacy"}, ""},
		{"duplicates dropped", "size: S\nrisk: low\nareas: [security, security]\n", "S", "low", []string{"security"}, ""},
		{"unknown size", "size: XXL\n", "", "", nil, "size"},
		{"lowercase size", "size: l\n", "", "", nil, "size"},
		{"unknown risk", "risk: critical\n", "", "", nil, "risk"},
		{"unknown area", "areas: [speed]\n", "", "", nil, "area 1"},
		{"too many areas", "areas: [security, security, security, security, security, security, security, security, security, security, security]\n", "", "", nil, "max"},
		{"size wrong type", "size: 5\n", "", "", nil, "wrong type"},
		{"files wrong type", "files: internal/x/**\n", "", "", nil, "frontmatter"},
		{"files absolute", "files: [/etc/passwd]\n", "", "", nil, "absolute"},
		{"files dotdot", "files: [a/../b]\n", "", "", nil, ".."},
		{"files bad glob", "files: ['a[']\n", "", "", nil, "glob"},
		{"files too many", "files: [" + strings.Repeat("a, ", 50) + "b]\n", "", "", nil, "max"},
		{"files ok", "files: ['internal/x/**', 'go.mod']\n", "", "", nil, ""},
		{"areas wrong type", "areas: security\n", "", "", nil, "frontmatter"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rf, err := Parse(front(tc.in))
			if tc.wantErr != "" {
				if !errors.Is(err, ErrMalformed) || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want ErrMalformed containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if rf.Size != tc.size || rf.Risk != tc.risk || !reflect.DeepEqual(rf.Areas, tc.areas) {
				t.Errorf("got %q %q %v", rf.Size, rf.Risk, rf.Areas)
			}
		})
	}
}

func TestCheckAssessmentStage(t *testing.T) {
	rf := RoleFile{Role: "engineer", Status: "done", Attempt: 1, Summary: "s", Size: "M", Risk: "low"}
	tests := []struct {
		name string
		j    Job
		bad  bool
	}{
		{"triage engineer", Job{Stage: StageTriage, Role: "engineer"}, false},
		{"triage lead", Job{Stage: StageTriage, Role: "lead"}, true},
		{"worker", Job{Stage: StageWorker, Role: "engineer"}, true},
	}
	for _, tc := range tests {
		r := rf
		r.Role = tc.j.Role
		err := r.check(tc.j)
		if (err != nil) != tc.bad || (err != nil && !errors.Is(err, ErrMalformed)) {
			t.Errorf("%s: err = %v, bad = %v", tc.name, err, tc.bad)
		}
	}
	r := RoleFile{Role: "lead", Status: "done", Attempt: 1, Summary: "s", Areas: []string{"security"}}
	if err := r.check(Job{Stage: StageTriage, Role: "lead"}); err == nil {
		t.Error("areas on the lead accepted")
	}
}
