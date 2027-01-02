package labels

import (
	"slices"
	"testing"
)

func TestTriageWaiting(t *testing.T) {
	for _, tc := range []struct {
		name string
		ls   []string
		want bool
	}{
		{"lead pending", []string{Waiting, Pending}, true},
		{"lead done", []string{Waiting, Pending, Done(StageTriage, "lead")}, false},
		{"role request", []string{Waiting, Request(StageTriage, "architect"), Done(StageTriage, "lead")}, true},
		{"role done", []string{Waiting, Request(StageTriage, "architect"), Done(StageTriage, "architect")}, false},
		{"gate waiting", []string{Waiting, Done(StageTriage, "lead"), Done(StageTriage, "engineer")}, false},
		{"not waiting", []string{Pending}, false},
	} {
		if got := TriageWaiting(tc.ls); got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}
}

func TestOutstandingTriage(t *testing.T) {
	for _, tc := range []struct {
		name string
		ls   []string
		want []string
	}{
		{"empty", nil, nil},
		{"lead pending", []string{Pending}, []string{"lead"}},
		{"lead done", []string{Pending, Done(StageTriage, "lead")}, nil},
		{"role request", []string{Request(StageTriage, "architect")}, []string{"architect"}},
		{"role done", []string{Request(StageTriage, "architect"), Done(StageTriage, "architect")}, nil},
		{"label order", []string{Request(StageTriage, "engineer"), Pending, Request(StageTriage, "architect")}, []string{"engineer", "lead", "architect"}},
		{"duplicates", []string{Pending, Pending, Request(StageTriage, "architect"), Request(StageTriage, "architect")}, []string{"lead", "architect"}},
		{"mixed", []string{Request(StageTriage, "architect"), Request(StageTriage, "engineer"), Done(StageTriage, "architect")}, []string{"engineer"}},
		{"non-triage ignored", []string{Waiting, Request(StageWorker, "engineer")}, nil},
	} {
		if got := OutstandingTriage(tc.ls); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
