package closeout

import (
	"context"
	"testing"

	"github.com/albertcbrown/ard/internal/state"
)

func TestReviewPassed(t *testing.T) {
	good := &ReviewPlan{CommitSHA: "abc"}
	tests := []struct {
		name    string
		jobs    []state.Job
		wantSHA string
		wantOK  bool
		wantErr bool
	}{
		{name: "none"},
		{name: "done", jobs: []state.Job{reviewJob(t, "A", "r", 9, PhaseClosed, OutcomeDone, good)}, wantSHA: "abc", wantOK: true},
		{name: "newest wins", jobs: []state.Job{
			reviewJob(t, "A", "r", 9, PhaseClosed, OutcomeDone, good),
			reviewJob(t, "B", "r", 9, PhaseClosed, OutcomeChanges, good)}},
		{name: "other role and pr skipped", jobs: []state.Job{
			reviewJob(t, "A", "r", 9, PhaseClosed, OutcomeDone, good),
			reviewJob(t, "B", "other", 9, PhaseClosed, OutcomeChanges, good),
			reviewJob(t, "C", "r", 10, PhaseClosed, OutcomeChanges, good)}, wantSHA: "abc", wantOK: true},
		{name: "not closed", jobs: []state.Job{reviewJob(t, "A", "r", 9, PhaseCommented, OutcomeDone, good)}},
		{name: "not done", jobs: []state.Job{reviewJob(t, "A", "r", 9, PhaseClosed, OutcomeNeedsHuman, good)}},
		{name: "no review plan", jobs: []state.Job{reviewJob(t, "A", "r", 9, PhaseClosed, OutcomeDone, nil)}},
		{name: "head moved", jobs: []state.Job{reviewJob(t, "A", "r", 9, PhaseClosed, OutcomeDone, &ReviewPlan{CommitSHA: "abc", HeadMoved: true})}},
		{name: "empty sha", jobs: []state.Job{reviewJob(t, "A", "r", 9, PhaseClosed, OutcomeDone, &ReviewPlan{})}},
		{name: "undecodable", jobs: []state.Job{{ID: "A", CloseoutPlan: []byte("{")}}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sha, ok, err := ReviewPassed(context.Background(), fakeCloseouts{tc.jobs}, 7, 9, "r")
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if sha != tc.wantSHA || ok != tc.wantOK {
				t.Errorf("got %q %v, want %q %v", sha, ok, tc.wantSHA, tc.wantOK)
			}
		})
	}
}

func TestReviewPassedStoreError(t *testing.T) {
	sha, ok, err := ReviewPassed(context.Background(), errCloseouts{}, 7, 9, "r")
	if err == nil || ok || sha != "" {
		t.Errorf("got %q %v %v, want error", sha, ok, err)
	}
}
