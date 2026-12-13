package worker

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
)

const helloSHA = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

func fetchedRole(sha, by string) string {
	s := "---\nrole: engineer\nstatus: done\nattempt: 1\nfetched:\n  - url: https://example.org/tool.bin\n    date: 2026-12-13\n    status: 200\n"
	if sha != "" {
		s += "    sha256: " + sha + "\n"
	}
	return s + "    verified_by: " + by + "\n    path: tool.bin\n---\nBody.\n"
}

// fetchScript lands tool.bin and writes roles[k] on agent step k (the last one repeats).
func fetchScript(t *testing.T, h *harness, roles []string, onRetry func(hd executor.Handle)) *int {
	steps := new(int)
	h.ex.run = func(kind string, j executor.Job, hd executor.Handle) int {
		if kind != "agent" {
			return 0
		}
		k := *steps
		*steps++
		if k > 0 && onRetry != nil {
			onRetry(hd)
		}
		if k >= len(roles) {
			k = len(roles) - 1
		}
		writeFile(t, hd.Worktree, "tool.bin", "hello")
		writeFile(t, hd.Worktree, fmt.Sprintf(".ard/%d/worker-engineer.md", j.Issue), roles[k])
		return 0
	}
	return steps
}

func TestFetchedMalformedRetriedOnce(t *testing.T) {
	h := newHarness(t, noTests)
	n := h.issue("Fetch")
	sawErr := false
	steps := fetchScript(t, h, []string{fetchedRole(helloSHA, "see notes"), fetchedRole("", "none")}, func(hd executor.Handle) {
		b, err := os.ReadFile(filepath.Join(hd.Worktree, fmt.Sprintf(".ard-input/%d/fetched-error.md", n)))
		sawErr = err == nil && strings.Contains(string(b), "verified_by")
	})
	h.mustTick()
	if *steps != 2 || !sawErr {
		t.Fatalf("steps = %d, saw error input = %v", *steps, sawErr)
	}
	fc := h.only()
	if fc.Opts.Cause.Kind != "" || h.code.n() != 1 || len(h.prs()) != 1 {
		t.Errorf("cause %+v, commits %d", fc.Opts.Cause, h.code.n())
	}
	if body := h.prs()[0].Body; !strings.Contains(body, helloSHA) {
		t.Errorf("PR body lacks the computed sha256:\n%s", body)
	}
	if ids := h.ex.ids(); len(ids) != 2 || ids[1] != ids[0]+"r1" || h.ex.jobs[1].Ref != h.ex.jobs[0].Ref {
		t.Errorf("steps = %v", ids)
	}
}

func TestFetchedMalformedTwiceFails(t *testing.T) {
	h := newHarness(t, noTests)
	h.issue("Fetch")
	steps := fetchScript(t, h, []string{fetchedRole("", "see notes")}, nil)
	h.mustTick()
	if *steps != 2 {
		t.Fatalf("agent steps = %d, want 2", *steps)
	}
	if h.code.n() != 0 || len(h.prs()) != 0 {
		t.Errorf("commits %d, prs %d", h.code.n(), len(h.prs()))
	}
}

func TestFetchedMismatchFailsClosed(t *testing.T) {
	h := newHarness(t, noTests)
	h.issue("Fetch")
	steps := fetchScript(t, h, []string{fetchedRole(strings.Repeat("ab", 32), "none")}, nil)
	h.mustTick()
	if *steps != 1 {
		t.Fatalf("agent steps = %d, want 1", *steps)
	}
	if fc := h.only(); fc.Opts.Cause.Kind == "" || h.code.n() != 0 {
		t.Errorf("cause %+v, commits %d", fc.Opts.Cause, h.code.n())
	}
}

func TestFetchedMatchingPasses(t *testing.T) {
	h := newHarness(t, noTests)
	h.issue("Fetch")
	steps := fetchScript(t, h, []string{fetchedRole(helloSHA, "none")}, nil)
	h.mustTick()
	if *steps != 1 || h.code.n() != 1 {
		t.Fatalf("steps %d, commits %d", *steps, h.code.n())
	}
}
