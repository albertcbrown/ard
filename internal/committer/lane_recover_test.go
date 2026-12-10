package committer

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

// halfAdd registers a worktree at wt, removes its directory and locks it with
// reason: the state an interrupted `git worktree add` leaves behind.
func halfAdd(t *testing.T, e *env, wt, reason string) string {
	t.Helper()
	gittest.Run(t, e.clone, "worktree", "add", "--detach", wt, "HEAD")
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	common := strings.TrimSpace(gittest.Run(t, e.clone, "rev-parse", "--absolute-git-dir"))
	lock := filepath.Join(common, "worktrees", filepath.Base(wt), "locked")
	if err := os.WriteFile(lock, []byte(reason+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return lock
}

func laneWT(e *env) string {
	return filepath.Join(e.work, "committer-branch-"+strings.ReplaceAll(brName, "/", "-"))
}

func TestCommitRecoversInterruptedLaneAdd(t *testing.T) {
	e := newEnv(t)
	buf := logBuf(e)
	halfAdd(t, e, laneWT(e), "initializing")
	c := newCodeEnvWith(t, e)
	r := c.req(CodeFile{Path: "new.go", Src: c.srcFile(t, "new.go", "package x\n")})
	r.Create = true
	if _, err := c.b.CommitCode(context.Background(), brName, r); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(buf.String(), "committer.lane_recovered"); n != 1 {
		t.Errorf("%d lane_recovered records, want 1:\n%s", n, buf.String())
	}
}

func TestCommitLeavesOtherLockedLane(t *testing.T) {
	e := newEnv(t)
	buf := logBuf(e)
	lock := halfAdd(t, e, laneWT(e), "other")
	c := newCodeEnvWith(t, e)
	r := c.req(CodeFile{Path: "new.go", Src: c.srcFile(t, "new.go", "package x\n")})
	r.Create = true
	_, err := c.b.CommitCode(context.Background(), brName, r)
	if err == nil || !strings.Contains(err.Error(), "missing but locked") {
		t.Fatalf("err = %v, want missing but locked", err)
	}
	if _, serr := os.Stat(lock); serr != nil {
		t.Errorf("lock removed: %v", serr)
	}
	if strings.Contains(buf.String(), "committer.lane_recovered") {
		t.Errorf("unexpected recovery:\n%s", buf.String())
	}
}
