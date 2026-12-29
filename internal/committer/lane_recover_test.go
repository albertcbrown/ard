package committer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/gitx"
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

// killAddGit returns a git wrapper that runs the real git, but kills every
// `worktree add` for the first killFirst calls .
func killAddGit(t *testing.T, killFirst int) string {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	script := "#!/bin/sh\nw=\nfor a in \"$@\"; do\n  if [ \"$a\" = worktree ]; then w=1; fi\n  if [ \"$a\" = add ] && [ -n \"$w\" ]; then\n" +
		"    echo x >> " + calls + "\n    n=$(wc -l < " + calls + ")\n    if [ \"$n\" -le " + strconv.Itoa(killFirst) + " ]; then kill -9 $$; fi\n  fi\ndone\nexec " + real + " \"$@\"\n"
	bin := filepath.Join(dir, "git")
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestCommitLaneAddKilledOnceSucceeds(t *testing.T) {
	e := newEnv(t)
	e.g = gitx.New(killAddGit(t, 1))
	c := newCodeEnvWith(t, e)
	r := c.req(CodeFile{Path: "new.go", Src: c.srcFile(t, "new.go", "package x\n")})
	r.Create = true
	if _, err := c.b.CommitCode(context.Background(), brName, r); err != nil {
		t.Fatal(err)
	}
}

func TestCommitLaneAddKilledIsLaneSetupTransient(t *testing.T) {
	e := newEnv(t)
	e.g = gitx.New(killAddGit(t, 1000))
	c := newCodeEnvWith(t, e)
	r := c.req(CodeFile{Path: "new.go", Src: c.srcFile(t, "new.go", "package x\n")})
	r.Create = true
	_, err := c.b.CommitCode(context.Background(), brName, r)
	if !errors.Is(err, ErrTransient) || !errors.Is(err, ErrLaneSetup) {
		t.Fatalf("err = %v, want ErrTransient and ErrLaneSetup", err)
	}
}
