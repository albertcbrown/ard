package local

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
)

// scriptDocker writes a fake docker that logs argv to calls and runs body.
func scriptDocker(t *testing.T, body string) (bin, calls string) {
	t.Helper()
	dir := t.TempDir()
	bin, calls = filepath.Join(dir, "docker"), filepath.Join(dir, "calls")
	script := "#!/bin/sh\necho \"$@\" >> " + calls + "\n" + body
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, calls
}

func countCalls(t *testing.T, calls, verb string) int {
	t.Helper()
	b, _ := os.ReadFile(calls)
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, verb) {
			n++
		}
	}
	return n
}

const downBody = `if [ "$1" = version ]; then echo "noise" >&2; echo "failed to connect to the docker API at unix:///x.sock" >&2; exit 1; fi
`

func newDockerLocal(t *testing.T, bin string, clock *time.Time) *Local {
	t.Helper()
	l, err := New(Options{Root: t.TempDir(), DockerBin: bin, Now: func() time.Time { return *clock }})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestCheckDocker(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		wantDown   bool
	}{
		{"down", downBody, true},
		{"up", "exit 0\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin, calls := scriptDocker(t, tc.body)
			now := time.Unix(1000, 0)
			l := newDockerLocal(t, bin, &now)
			err := l.checkDocker(context.Background())
			if tc.wantDown {
				var de *executor.DockerUnavailableError
				if !errors.Is(err, executor.ErrDockerUnavailable) || !errors.As(err, &de) || !strings.Contains(de.Reason, "failed to connect") {
					t.Fatalf("err = %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if l.DockerUp() == tc.wantDown {
				t.Errorf("DockerUp = %v", l.DockerUp())
			}
			_ = l.checkDocker(context.Background())
			if n := countCalls(t, calls, "version"); n != 1 {
				t.Errorf("cached verdict re-ran docker: %d calls", n)
			}
			now = now.Add(31 * time.Second)
			_ = l.checkDocker(context.Background())
			if n := countCalls(t, calls, "version"); n != 2 {
				t.Errorf("expired verdict not re-checked: %d calls", n)
			}
		})
	}
}

func TestEnsureImageDaemonDown(t *testing.T) {
	f := newFixture(t)
	bin, calls := scriptDocker(t, downBody+"exit 0\n")
	now := time.Now()
	f.l = newDockerLocal(t, bin, &now)
	mustOK(t, os.WriteFile(filepath.Join(f.roleDir, "Dockerfile"), []byte("FROM scratch\n"), 0o644))
	j := f.job(time.Minute)
	j.Dockerfile = filepath.Join(f.roleDir, "Dockerfile")
	_, err := f.l.Prepare(context.Background(), j)
	if !errors.Is(err, executor.ErrDockerUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if n := countCalls(t, calls, "build"); n != 0 {
		t.Errorf("build ran %d times", n)
	}
}

func TestEnsureImageBuildTail(t *testing.T) {
	f := newFixture(t)
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	body := `if [ "$1" = image ]; then exit 1; fi
if [ "$1" = build ]; then
  for i in 1 2 3 4 5 6 7 8 9 10; do echo "step $i"; done
  echo "token ` + secret + `"
  exit 1
fi
exit 0
`
	bin, _ := scriptDocker(t, body)
	now := time.Now()
	f.l = newDockerLocal(t, bin, &now)
	mustOK(t, os.WriteFile(filepath.Join(f.roleDir, "Dockerfile"), []byte("FROM scratch\n"), 0o644))
	j := f.job(time.Minute)
	j.Dockerfile = filepath.Join(f.roleDir, "Dockerfile")
	_, err := f.l.Prepare(context.Background(), j)
	if err == nil || errors.Is(err, executor.ErrDockerUnavailable) {
		t.Fatalf("err = %v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "step 10") || strings.Contains(msg, "step 1 ") || strings.Contains(msg, "step 5") {
		t.Errorf("tail wrong: %s", msg)
	}
	if strings.Contains(msg, secret) {
		t.Errorf("secret leaked: %s", msg)
	}
}

func TestEnsureImageDaemonDiesMidBuild(t *testing.T) {
	f := newFixture(t)
	// version works once, then fails; build fails.
	body := `if [ "$1" = version ]; then
  if [ -e "$0.seen" ]; then echo "Cannot connect to the Docker daemon" >&2; exit 1; fi
  touch "$0.seen"; exit 0
fi
if [ "$1" = image ]; then exit 1; fi
if [ "$1" = build ]; then echo "error during connect"; exit 1; fi
exit 0
`
	bin, _ := scriptDocker(t, body)
	now := time.Now()
	f.l = newDockerLocal(t, bin, &now)
	mustOK(t, os.WriteFile(filepath.Join(f.roleDir, "Dockerfile"), []byte("FROM scratch\n"), 0o644))
	j := f.job(time.Minute)
	j.Dockerfile = filepath.Join(f.roleDir, "Dockerfile")
	if _, err := f.l.Prepare(context.Background(), j); !errors.Is(err, executor.ErrDockerUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestCleanupDaemonDown(t *testing.T) {
	f := newFixture(t)
	bin, calls := scriptDocker(t, downBody+"exit 0\n")
	now := time.Now()
	f.l = newDockerLocal(t, bin, &now)
	h := executor.Handle{JobID: "J1", Kind: "docker", Container: "ard-J1"}
	err := f.l.Cleanup(context.Background(), h, executor.CleanupOptions{KeepWorktree: true})
	if !errors.Is(err, executor.ErrDockerUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if n := countCalls(t, calls, "rm"); n != 0 {
		t.Errorf("rm ran %d times", n)
	}
}

func TestCleanupNoSuchContainer(t *testing.T) {
	f := newFixture(t)
	bin, _ := scriptDocker(t, `if [ "$1" = rm ]; then echo "Error: No such container: x"; exit 1; fi
exit 0
`)
	now := time.Now()
	f.l = newDockerLocal(t, bin, &now)
	h := executor.Handle{JobID: "J2", Kind: "docker", Container: "ard-J2"}
	if err := f.l.Cleanup(context.Background(), h, executor.CleanupOptions{KeepWorktree: true}); err != nil {
		t.Fatal(err)
	}
}

func TestDockerUpRecovers(t *testing.T) {
	dir := t.TempDir()
	flag := filepath.Join(dir, "up")
	bin, _ := scriptDocker(t, `[ -e `+flag+` ] || { echo "cannot connect" >&2; exit 1; }
`)
	clock := time.Now()
	l := newDockerLocal(t, bin, &clock)
	if err := l.checkDocker(context.Background()); err == nil {
		t.Fatal("want down")
	}
	if l.DockerUp() {
		t.Fatal("want DockerUp false")
	}
	if err := os.WriteFile(flag, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	clock = clock.Add(31 * time.Second)
	l.DockerUp() // triggers the background probe
	deadline := time.Now().Add(5 * time.Second)
	for !l.DockerUp() {
		if time.Now().After(deadline) {
			t.Fatal("DockerUp never recovered")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
