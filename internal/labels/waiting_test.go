package labels

import "testing"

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
