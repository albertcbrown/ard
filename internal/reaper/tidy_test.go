package reaper

import (
	"context"
	"errors"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/state"
)

type tidyCleaner struct {
	calls []executor.CleanupOptions
	err   error
}

func (c *tidyCleaner) Cleanup(_ context.Context, _ executor.Handle, o executor.CleanupOptions) error {
	c.calls = append(c.calls, o)
	return c.err
}

// tidyStore embeds a nil FinishStore and overrides only MarkCleaned.
type tidyStore struct {
	FinishStore
	cleaned []string
	err     error
}

func (s *tidyStore) MarkCleaned(_ context.Context, id string) error {
	s.cleaned = append(s.cleaned, id)
	return s.err
}

func TestFinisherTidy(t *testing.T) {
	h := executor.Handle{JobID: "j1"}
	keep := []closeout.Outcome{
		closeout.OutcomeFailed, closeout.OutcomeRetry, closeout.OutcomeLimited,
		closeout.OutcomeNeedsHuman, closeout.OutcomeNeedsNetwork,
	}
	tests := []struct {
		name       string
		outcomes   []closeout.Outcome
		handle     executor.Handle
		nilCleaner bool
		cleanErr   error
		markErr    error
		wantCalls  []bool // KeepWorktree per call
		wantMarked bool
	}{
		{"keeps-worktree-outcomes", keep, h, false, nil, nil, []bool{true}, false},
		{"keep-outcome-cleanup-error", keep, h, false, errors.New("boom"), nil, []bool{true}, false},
		{"keep-outcome-empty-handle", keep, executor.Handle{}, false, nil, nil, nil, false},
		{"keep-outcome-nil-cleaner", keep, h, true, nil, nil, nil, false},
		{"normal-close-out", []closeout.Outcome{closeout.OutcomeDone}, h, false, nil, nil, []bool{false}, true},
		{"cleanup-error", []closeout.Outcome{closeout.OutcomeDone}, h, false, errors.New("boom"), nil, []bool{false}, false},
		{"empty-handle", []closeout.Outcome{closeout.OutcomeDone}, executor.Handle{}, false, nil, nil, nil, true},
		{"nil-cleaner", []closeout.Outcome{closeout.OutcomeDone}, h, true, nil, nil, nil, true},
		{"mark-cleaned-error", []closeout.Outcome{closeout.OutcomeDone}, h, false, nil, errors.New("db"), []bool{false}, true},
	}
	for _, tc := range tests {
		for _, out := range tc.outcomes {
			t.Run(tc.name+"/"+string(out), func(t *testing.T) {
				c := &tidyCleaner{err: tc.cleanErr}
				s := &tidyStore{err: tc.markErr}
				f := &Finisher{Store: s, Log: quiet}
				if !tc.nilCleaner {
					f.Cleaner = c
				}
				f.Tidy(context.Background(), state.Job{ID: "j1"}, tc.handle, out)
				if len(c.calls) != len(tc.wantCalls) {
					t.Fatalf("cleanup calls = %d, want %d", len(c.calls), len(tc.wantCalls))
				}
				for i, k := range tc.wantCalls {
					if c.calls[i].KeepWorktree != k {
						t.Errorf("call %d KeepWorktree = %v, want %v", i, c.calls[i].KeepWorktree, k)
					}
				}
				if tc.wantMarked {
					if len(s.cleaned) != 1 || s.cleaned[0] != "j1" {
						t.Errorf("MarkCleaned calls = %v, want [j1]", s.cleaned)
					}
				} else if len(s.cleaned) != 0 {
					t.Errorf("MarkCleaned called: %v", s.cleaned)
				}
			})
		}
	}
}
