package gitx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

func TestRmCached(t *testing.T) {
	ctx := context.Background()
	g := New("")

	commit := func(t *testing.T, dir string, names ...string) {
		t.Helper()
		for _, n := range names {
			stage(t, dir, n, n)
		}
		if _, err := g.Commit(ctx, CommitOp{Dir: dir, Message: "add", Author: author}); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name      string
		committed []string
		untracked []string
		rm        []string
		wantDel   []string
	}{
		{name: "tracked path", committed: []string{"a.txt"}, rm: []string{"a.txt"}, wantDel: []string{"a.txt"}},
		{name: "untracked path ignored", untracked: []string{"u.txt"}, rm: []string{"u.txt"}},
		{name: "literal pathspec", committed: []string{"a.txt"}, rm: []string{"*.txt"}},
		{name: "multiple paths", committed: []string{"a.txt", "b.txt"}, rm: []string{"a.txt", "b.txt"}, wantDel: []string{"a.txt", "b.txt"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, clone := gittest.NewRemote(t)
			if len(tc.committed) > 0 {
				commit(t, clone, tc.committed...)
			}
			for _, u := range tc.untracked {
				if err := os.WriteFile(filepath.Join(clone, u), []byte("u"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := g.RmCached(ctx, clone, tc.rm...); err != nil {
				t.Fatal(err)
			}
			for _, n := range append(tc.committed, tc.untracked...) {
				if _, err := os.Stat(filepath.Join(clone, n)); err != nil {
					t.Fatalf("%s should remain on disk: %v", n, err)
				}
			}
			changes, err := g.StagedChanges(ctx, clone)
			if err != nil {
				t.Fatal(err)
			}
			if len(changes) != len(tc.wantDel) {
				t.Fatalf("changes = %v, want deletions of %v", changes, tc.wantDel)
			}
			for i, c := range changes {
				if c.Path != tc.wantDel[i] || c.Status != 'D' {
					t.Fatalf("change %d = %+v, want D %s", i, c, tc.wantDel[i])
				}
			}
		})
	}

	t.Run("error", func(t *testing.T) {
		err := g.RmCached(ctx, t.TempDir(), "a.txt")
		if err == nil || !strings.Contains(err.Error(), "gitx: rm") {
			t.Fatalf("err = %v, want gitx: rm error", err)
		}
	})
}
