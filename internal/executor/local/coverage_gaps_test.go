//go:build unix

package local

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
)

func TestExecGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	repo := t.TempDir()
	env := append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "one")
	want := run("rev-parse", "HEAD")

	for _, bin := range []string{"", "git"} {
		g := ExecGit(bin)
		if g == nil {
			t.Fatalf("bin %q: nil", bin)
		}
		got, err := g.RevParse(context.Background(), repo, "HEAD")
		if err != nil || got != want {
			t.Fatalf("bin %q: got %q, %v; want %q", bin, got, err, want)
		}
		if _, err := g.RevParse(context.Background(), repo, "no-such-rev"); err == nil {
			t.Fatalf("bin %q: unknown rev must fail", bin)
		}
	}
	if g, ok := ExecGit("/custom/git").(execGit); !ok || g.bin != "/custom/git" {
		t.Fatalf("custom bin not kept: %#v", g)
	}
}

func TestHostReach(t *testing.T) {
	got := HostReach()
	if len(got) == 0 {
		t.Fatal("empty")
	}
	if !slices.Contains(got, "~/.config/gh") {
		t.Fatalf("missing ~/.config/gh: %v", got)
	}
	found := false
	for _, s := range got {
		if strings.Contains(s, "ARD_GITHUB_PRIVATE_KEY_FILE") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing private key entry: %v", got)
	}
	got[0] = "mutated"
	if HostReach()[0] == "mutated" {
		t.Fatal("HostReach must return a fresh slice")
	}
}

func TestDockerKill(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	bin := filepath.Join(dir, "docker")
	script := "#!/bin/sh\necho \"$@\" >> " + argsFile + "\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	l, err := New(Options{Root: t.TempDir(), DockerBin: bin})
	if err != nil {
		t.Fatal(err)
	}
	l.dockerKill("TERM", executor.Handle{Container: "ard-x"})
	args, _ := os.ReadFile(argsFile)
	if got := strings.TrimSpace(string(args)); got != "kill --signal TERM ard-x" {
		t.Fatalf("args %q", got)
	}

	bad, err := New(Options{Root: t.TempDir(), DockerBin: "/bin/false"})
	if err != nil {
		t.Fatal(err)
	}
	bad.dockerKill("KILL", executor.Handle{Container: "ard-x"}) // best-effort: no panic
}
