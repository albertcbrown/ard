package closeout

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/albertcbrown/ard/internal/state"
)

var errTriageStore = errors.New("store down")

type errStore struct{}

func (errStore) CloseoutsOf(context.Context, int, string) ([]state.Job, error) {
	return nil, errTriageStore
}

func TestTriageOf(t *testing.T) {
	ctx := context.Background()
	small := Plan{Size: "S", Risk: "low", Areas: []string{"docs"}}
	large := Plan{Size: "L", Risk: "high", Areas: []string{"security"}}
	tests := []struct {
		name   string
		jobs   func() []state.Job
		want   Assessment
		wantID string
		wantOK bool
	}{
		{"no records", func() []state.Job { return nil }, Assessment{}, "", false},
		{"newest wins", func() []state.Job {
			return []state.Job{
				triageRec(t, "01", "engineer", OutcomeDone, small),
				triageRec(t, "03", "engineer", OutcomeDone, large),
			}
		}, Assessment{Size: "L", Risk: "high", Areas: []string{"security"}}, "03", true},
		{"order independent", func() []state.Job {
			return []state.Job{
				triageRec(t, "03", "engineer", OutcomeDone, large),
				triageRec(t, "01", "engineer", OutcomeDone, small),
			}
		}, Assessment{Size: "L", Risk: "high", Areas: []string{"security"}}, "03", true},
		{"ignored records", func() []state.Job {
			return []state.Job{
				triageRec(t, "01", "engineer", OutcomeDone, small),
				triageRec(t, "02", "engineer", OutcomeNeedsHuman, large),
				triageRec(t, "03", "engineer", OutcomeFailed, large),
				triageRec(t, "04", "lead", OutcomeDone, large),
			}
		}, Assessment{Size: "S", Risk: "low", Areas: []string{"docs"}}, "01", true},
		{"only non-matching", func() []state.Job {
			return []state.Job{
				triageRec(t, "01", "lead", OutcomeDone, large),
				triageRec(t, "02", "engineer", OutcomeFailed, large),
			}
		}, Assessment{}, "", false},
		{"empty assessment", func() []state.Job {
			return []state.Job{triageRec(t, "01", "engineer", OutcomeDone, Plan{})}
		}, Assessment{}, "01", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, id, ok, err := TriageOf(ctx, stageStore{StageTriage: tc.jobs()}, 7)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) || id != tc.wantID || ok != tc.wantOK {
				t.Errorf("got (%+v, %q, %v), want (%+v, %q, %v)", got, id, ok, tc.want, tc.wantID, tc.wantOK)
			}
		})
	}

	t.Run("store error", func(t *testing.T) {
		_, _, ok, err := TriageOf(ctx, errStore{}, 7)
		if !errors.Is(err, errTriageStore) || ok {
			t.Errorf("got ok=%v err=%v", ok, err)
		}
	})
	t.Run("malformed record", func(t *testing.T) {
		s := stageStore{StageTriage: {{ID: "x", CloseoutPlan: []byte("{")}}}
		_, _, ok, err := TriageOf(ctx, s, 7)
		if err == nil || ok {
			t.Errorf("got ok=%v err=%v, want error", ok, err)
		}
	})
}
