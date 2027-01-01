package closeout

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/github"
)

func refsReader(m map[int][]github.IssueRef) func(context.Context, int) ([]github.IssueRef, error) {
	return func(_ context.Context, n int) ([]github.IssueRef, error) {
		if r, ok := m[n]; ok {
			return r, nil
		}
		return nil, errors.New("read failed")
	}
}

func TestWaitDecision(t *testing.T) {
	open := func(n int) github.IssueRef { return github.IssueRef{Number: n, State: github.StateOpen} }
	closedAs := func(n int, r github.StateReason) github.IssueRef {
		return github.IssueRef{Number: n, State: github.StateClosed, StateReason: r}
	}
	j := Job{ID: "j", Stage: StageTriage, Role: "engineer", Issue: 10}
	for _, tc := range []struct {
		name  string
		refs  map[int][]github.IssueRef
		rf    RoleFile
		want  []int
		note  string
		nodep bool
	}{
		{name: "waits", refs: map[int][]github.IssueRef{10: {open(7), open(5)}, 5: {}, 7: {}}, want: []int{5, 7}},
		{name: "no links", refs: map[int][]github.IssueRef{10: {}}},
		{name: "only closed", refs: map[int][]github.IssueRef{10: {closedAs(5, github.ReasonCompleted)}}},
		{name: "not planned", refs: map[int][]github.IssueRef{10: {open(7), closedAs(5, github.ReasonNotPlanned)}},
			note: "ard will not wait: #5 was closed as not planned."},
		{name: "duplicate", refs: map[int][]github.IssueRef{10: {closedAs(5, github.ReasonDuplicate)}},
			note: "ard will not wait: #5 was closed as duplicate."},
		{name: "cycle", refs: map[int][]github.IssueRef{10: {open(5)}, 5: {open(10)}},
			note: `ard will not wait: the "Blocked by" links form a cycle: #10 → #5 → #10.`},
		{name: "unlinked prerequisite", refs: map[int][]github.IssueRef{10: {open(5)}, 5: {}},
			rf:   RoleFile{BlockedBy: []BlockedBy{{Issue: 9, Kind: KindPrerequisite}}},
			note: `ard will not wait: #9 is a prerequisite but is not under "Blocked by".`},
		{name: "read failure", refs: map[int][]github.IssueRef{},
			note: `ard will not wait: it could not read the "Blocked by" links.`},
		{name: "no hook", nodep: true},
	} {
		d := Deps{BlockedBy: refsReader(tc.refs)}
		if tc.nodep {
			d.BlockedBy = nil
		}
		got, note := waitDecision(context.Background(), j, tc.rf, d, 10)
		if len(got) != len(tc.want) || note != tc.note {
			t.Errorf("%s: got %v %q", tc.name, got, note)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s: got %v", tc.name, got)
			}
		}
	}
}

func TestWaitLine(t *testing.T) {
	for _, tc := range []struct {
		in   []int
		want string
	}{
		{[]int{4}, "ard re-triages this when #4 closes."},
		{[]int{9, 4}, "ard re-triages this when #4, #9 close."},
		{[]int{3, 1, 2}, "ard re-triages this when #1, #2, #3 close."},
	} {
		if got := waitLine(tc.in); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestRenderCommentWaiting(t *testing.T) {
	r := Record{Job: Job{ID: "j", Stage: StageTriage, Role: "architect", Issue: 3},
		Plan: Plan{Outcome: OutcomeWaiting, Status: StatusBlocked, Summary: "needs #4", Blockers: []int{4}}}
	got := RenderComment(r, github.Repo{}, true)
	if !strings.Contains(got, "· blocked**") || !strings.HasSuffix(got, "\n\nard re-triages this when #4 closes.\n") {
		t.Errorf("comment:\n%s", got)
	}
}
