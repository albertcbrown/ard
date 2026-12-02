package closeout

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/committer"
)

func TestAdapterCommit(t *testing.T) {
	tests := []struct {
		name    string
		branch  string
		c       Committer
		wantMsg string
	}{
		{name: "no main", c: NewCommitter(nil, nil), wantMsg: "no main committer"},
		{name: "no branches", branch: "worker/x", c: NewCommitter(nil, nil), wantMsg: "no branch committer"},
		{name: "routes to branches", branch: "worker/x", c: NewCommitter(nil, committer.NewBranches(committer.Config{}, nil, nil))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.c.Commit(context.Background(), tc.branch, committer.Request{})
			if !errors.Is(err, committer.ErrInvalid) {
				t.Fatalf("err = %v, want ErrInvalid", err)
			}
			if tc.wantMsg != "" && !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("err = %v, want %q", err, tc.wantMsg)
			}
			if tc.wantMsg == "" && strings.Contains(err.Error(), "no branch committer") {
				t.Errorf("err = %v, call did not reach Branches", err)
			}
		})
	}
}
