package initcmd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

// TestInitLocalMode calls Init on the local path. An unparsable --repo makes
// the permission check fail before any network call, which local mode only
// reports as a warning.
func TestInitLocalMode(t *testing.T) {
	h := newHarness(t)
	e, o, out := h.env(false)
	e.Repo = "not-a-repo"
	if err := Init(context.Background(), e, o); err != nil {
		t.Fatal(err)
	}
	for _, p := range append(append([]string{}, starterTree...), LockPath) {
		if _, err := os.Stat(filepath.Join(h.clone, filepath.FromSlash(p))); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	if !strings.Contains(out.String(), "warning: permissions not checked") {
		t.Errorf("stdout lacks the permission warning:\n%s", out)
	}
}

// TestInitPRResolveRepoFails calls Init with --pr and an invalid --repo: it
// fails in resolveRepo, before any auth or GitHub call.
func TestInitPRResolveRepoFails(t *testing.T) {
	h := newHarness(t)
	e, o, _ := h.env(false)
	e.Repo = "not-a-repo"
	o.PR = true
	err := Init(context.Background(), e, o)
	if err == nil || !strings.Contains(err.Error(), "ard init:") {
		t.Fatalf("err = %v, want an ard init error", err)
	}
	if _, serr := os.Stat(e.ConfigPath); serr == nil {
		t.Error("config written despite the error")
	}
	if got := strings.TrimSpace(gittest.Run(t, h.bare, "branch", "--list", "ard-init")); got != "" {
		t.Errorf("branch pushed: %s", got)
	}
}

// TestInitPRNotGitRepo calls Init with --pr outside a git repository root.
func TestInitPRNotGitRepo(t *testing.T) {
	h := newHarness(t)
	e, o, _ := h.env(false)
	e.ConfigPath = filepath.Join(t.TempDir(), ".ard", "config.yaml")
	o.PR = true
	err := Init(context.Background(), e, o)
	if err == nil || !strings.Contains(err.Error(), "is not the root of a git repository") {
		t.Fatalf("err = %v, want not-the-root error", err)
	}
}
