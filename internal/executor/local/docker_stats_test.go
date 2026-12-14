package local

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
)

func TestParseDockerStats(t *testing.T) {
	got := ParseDockerStats("ard-A 12.34%\nard-B --\ngarbage\n\nard-C 0.00%\nx NaN%\ny -3%\nz 1 2%\n")
	want := map[string]float64{"ard-A": 12.34, "ard-C": 0}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if len(ParseDockerStats("")) != 0 {
		t.Fatal("empty")
	}
}

func TestContainerCPUThroughDocker(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "docker")
	script := "#!/bin/sh\necho \"$@\" > " + filepath.Join(dir, "args") + "\necho 'ard-A 25.50%'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	l, err := New(Options{Root: t.TempDir(), DockerBin: bin, StatsTimeout: 2 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	m, err := l.ContainerCPU(context.Background(), []string{"ard-A"})
	if err != nil || m["ard-A"] != 25.5 {
		t.Fatalf("%v %v", m, err)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if !strings.HasPrefix(string(args), "stats --no-stream") {
		t.Fatalf("args %q", args)
	}
	if m, err := l.ContainerCPU(context.Background(), nil); m != nil || err != nil {
		t.Fatal("no names, no call")
	}
	bad, _ := New(Options{Root: t.TempDir(), DockerBin: "/bin/false", StatsTimeout: 2 * time.Minute})
	if _, err := bad.ContainerCPU(context.Background(), []string{"x"}); err == nil {
		t.Fatal("docker failure must be an error")
	}
}

func TestContainerCPUTimeoutKillsHungDocker(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "docker")
	// exec so the kill hits sleep itself and no orphan holds the output pipe.
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	l, err := New(Options{Root: t.TempDir(), DockerBin: bin, StatsTimeout: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = l.ContainerCPU(context.Background(), []string{"x"})
	if err == nil || !strings.Contains(err.Error(), "docker stats") {
		t.Fatalf("hung docker must time out with an error, got %v", err)
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Fatalf("timeout did not kill the command: %v", d)
	}
}

func TestVerifiedPIDRejectsReusedAndDockerHandles(t *testing.T) {
	pid := os.Getpid()
	h := executor.Handle{Kind: "host", PID: pid, ProcStart: procStart(pid)}
	if !VerifiedPID(h) {
		t.Fatal("own process must verify")
	}
	h.ProcStart = "Thu Jan  1 00:00:00 1970"
	if VerifiedPID(h) {
		t.Fatal("start time mismatch (reused pid) must fail")
	}
	h.ProcStart = procStart(pid)
	h.Kind = "docker"
	if VerifiedPID(h) {
		t.Fatal("docker handle is read through docker")
	}
	if VerifiedPID(executor.Handle{Kind: "host", PID: 1, ProcStart: "x"}) || VerifiedPID(executor.Handle{}) {
		t.Fatal("pid <= 1 must fail")
	}
}
