package closeout

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/committer"
)

func TestNewCommitter(t *testing.T) {
	c := NewCommitter(nil, nil)
	tests := []struct {
		name, branch, msg string
	}{
		{"no main committer", "", "no main committer"},
		{"no branch committer", "worker/engineer-x", "no branch committer"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.Commit(context.Background(), tc.branch, committer.Request{})
			if !errors.Is(err, committer.ErrInvalid) || !strings.Contains(err.Error(), tc.msg) {
				t.Fatalf("err = %v, want ErrInvalid with %q", err, tc.msg)
			}
		})
	}
}
