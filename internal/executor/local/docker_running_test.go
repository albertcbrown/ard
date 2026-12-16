package local

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
)

// inspectDocker writes a docker stand-in that records its argv and runs body.
func inspectDocker(t *testing.T, body string) (bin, argsFile string) {
	t.Helper()
	dir := t.TempDir()
	bin = filepath.Join(dir, "docker")
	argsFile = filepath.Join(dir, "args")
	script := "#!/bin/sh\necho \"$@\" > " + argsFile + "\n" + body + "\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, argsFile
}

func TestDockerRunning(t *testing.T) {
	cases := []struct {
		name, body string
		want       bool
	}{
		{"running", "echo true", true},
		{"stopped", "echo false", false},
		{"error", "exit 1", false},
		{"garbage", "echo maybe", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bin, argsFile := inspectDocker(t, c.body)
			l, err := New(Options{Root: t.TempDir(), DockerBin: bin})
			if err != nil {
				t.Fatal(err)
			}
			got := l.dockerRunning(context.Background(), executor.Handle{Container: "ard-x"})
			if got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
			args, _ := os.ReadFile(argsFile)
			if strings.TrimSpace(string(args)) != "inspect -f {{.State.Running}} ard-x" {
				t.Fatalf("args %q", args)
			}
		})
	}
}

func TestStatusOrphanedDockerContainer(t *testing.T) {
	for _, c := range []struct {
		out   string
		state executor.State
		alive bool
	}{
		{"true", executor.Orphaned, true},
		{"false", executor.Gone, false},
	} {
		t.Run(c.out, func(t *testing.T) {
			bin, _ := inspectDocker(t, "echo "+c.out)
			l, err := New(Options{Root: t.TempDir(), DockerBin: bin})
			if err != nil {
				t.Fatal(err)
			}
			h := executor.Handle{JobID: "j1", Kind: "docker", PID: 999999, Container: "ard-x", Worktree: t.TempDir()}
			st, err := l.Status(context.Background(), h)
			if err != nil {
				t.Fatal(err)
			}
			if st.State != c.state || st.Alive != c.alive {
				t.Fatalf("state %v alive %v", st.State, st.Alive)
			}
		})
	}
}
