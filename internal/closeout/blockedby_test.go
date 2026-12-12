package closeout

import (
	"errors"
	"strings"
	"testing"
)

func blockedDoc(role, list string) []byte {
	return []byte("---\nrole: " + role + "\nstatus: done\nattempt: 1\n" + list + "---\nx\n")
}

func TestBlockedByParse(t *testing.T) {
	many := "blocked_by:\n"
	for i := 1; i <= 7; i++ {
		many += "  - {issue: " + string(rune('0'+i)) + ", kind: overlap, why: w}\n"
	}
	tests := []struct {
		name    string
		list    string
		want    []BlockedBy
		wantErr bool
	}{
		{"valid", "blocked_by:\n  - issue: 745\n    kind: prerequisite\n    why: needs the loop\n",
			[]BlockedBy{{745, KindPrerequisite, "needs the loop"}}, false},
		{"unknown kind dropped", "blocked_by:\n  - {issue: 4, kind: friends, why: x}\n  - {issue: 5, kind: naming, why: y}\n",
			[]BlockedBy{{5, KindNaming, "y"}}, false},
		{"zero and negative and text dropped", "blocked_by:\n  - {issue: 0, kind: overlap}\n  - {issue: -3, kind: overlap}\n  - {issue: abc, kind: overlap}\n  - {kind: overlap}\n", nil, false},
		{"truncated to five", many, nil, false},
		{"why is cleaned", "blocked_by:\n  - {issue: 9, kind: migration, why: \"ping @bob [x](http://e) `y`\"}\n",
			[]BlockedBy{{9, KindMigration, "ping bob x(http://e) y"}}, false},
		{"not a list", "blocked_by: 5\n", nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rf, err := Parse(blockedDoc("engineer", tc.list))
			if tc.wantErr {
				if !errors.Is(err, ErrMalformed) {
					t.Fatalf("err = %v, want ErrMalformed", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "truncated to five" {
				if len(rf.BlockedBy) != MaxBlockedBy {
					t.Fatalf("got %d entries", len(rf.BlockedBy))
				}
				return
			}
			if len(rf.BlockedBy) != len(tc.want) {
				t.Fatalf("got %+v, want %+v", rf.BlockedBy, tc.want)
			}
			for i := range tc.want {
				if rf.BlockedBy[i] != tc.want[i] {
					t.Errorf("[%d] = %+v, want %+v", i, rf.BlockedBy[i], tc.want[i])
				}
			}
		})
	}
}

func TestBlockedByWhyCap(t *testing.T) {
	if got := cleanWhy(strings.Repeat("é", 500)); len([]rune(got)) != MaxBlockedWhy {
		t.Fatalf("len = %d", len([]rune(got)))
	}
}

func TestBlockedByOnlyTriageEngineer(t *testing.T) {
	rf, err := Parse(blockedDoc("lead", "blocked_by:\n  - {issue: 4, kind: overlap, why: w}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rf.check(Job{Stage: StageTriage, Role: "lead"}); !errors.Is(err, ErrMalformed) {
		t.Fatalf("lead: %v", err)
	}
	rf.Role = "engineer"
	if err := rf.check(Job{Stage: StageTriage, Role: "engineer"}); err != nil {
		t.Fatalf("engineer: %v", err)
	}
	if err := rf.check(Job{Stage: StageWorker, Role: "engineer"}); !errors.Is(err, ErrMalformed) {
		t.Fatalf("worker: %v", err)
	}
}
