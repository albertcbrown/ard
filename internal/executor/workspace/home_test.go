package workspace

import (
	"path/filepath"
	"strings"
	"testing"
)

// The agent's session transcript lives in the job home's config dir. It must
// stay outside the worktree, so close-out and the evidence bundle never see
// it; Remove deletes the home with the job.
func TestHomeIsOutsideWorktree(t *testing.T) {
	w, err := New(Options{Root: t.TempDir(), Git: nopGit{}})
	if err != nil {
		t.Fatal(err)
	}
	wt, err := w.WorktreePath("o/r", "JOB1")
	if err != nil {
		t.Fatal(err)
	}
	home, err := w.HomePath("o/r", "JOB1")
	if err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(home, ConfigDirName)
	if rel, err := filepath.Rel(wt, cfg); err != nil || !strings.HasPrefix(rel, "..") {
		t.Errorf("config dir %s is inside worktree %s", cfg, wt)
	}
}
