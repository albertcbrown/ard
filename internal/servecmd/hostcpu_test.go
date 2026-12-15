package servecmd

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/executor/local"
	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/state"
)

// ownStart is this process's start time as the local executor records it.
func ownStart(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("ps", "-o", "lstart=", "-p", strconv.Itoa(os.Getpid())).Output()
	if err != nil {
		t.Skipf("ps: %v", err)
	}
	return strings.TrimSpace(string(out))
}

func hostCPUWiring(t *testing.T, dockerBin string) (*wiring, *state.Store) {
	t.Helper()
	st, err := state.Open(context.Background(), t.TempDir(), state.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	l, err := local.New(local.Options{Root: t.TempDir(), DockerBin: dockerBin, StatsTimeout: 30 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return &wiring{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Store: st, exec: l}, st
}

func TestJobTargetsFromStoredHandles(t *testing.T) {
	ctx := context.Background()
	w, st := hostCPUWiring(t, "")
	pid := os.Getpid()
	cases := []struct {
		name   string
		handle any // nil: no handle stored
		want   *hoststat.JobTarget
	}{
		{"docker", executor.Handle{Kind: "docker", Container: "ard-1"}, &hoststat.JobTarget{Container: "ard-1"}},
		{"docker without container", executor.Handle{Kind: "docker"}, nil},
		{"host verified", executor.Handle{Kind: "host", PID: pid, ProcStart: ownStart(t)}, &hoststat.JobTarget{PID: pid}},
		{"host reused pid", executor.Handle{Kind: "host", PID: pid, ProcStart: "Thu Jan  1 00:00:00 1970"}, nil},
		{"host pid 1", executor.Handle{Kind: "host", PID: 1, ProcStart: "x"}, nil},
		{"bad handle", []int{1}, nil},
		{"no handle", nil, nil},
	}
	var want []hoststat.JobTarget
	for i, c := range cases {
		j, err := st.CreateJob(ctx, state.NewJob{Stage: "worker", Role: "eng", Issue: i + 1})
		if err != nil {
			t.Fatal(err)
		}
		if c.handle != nil {
			b, err := json.Marshal(c.handle)
			if err != nil {
				t.Fatal(err)
			}
			if err := st.SetHandle(ctx, j.ID, b); err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
		}
		if c.want != nil {
			tg := *c.want
			tg.ID = j.ID
			want = append(want, tg)
		}
	}
	if got := w.jobTargets(ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("targets\n got %+v\nwant %+v", got, want)
	}
}

func TestJobTargetsNeedLocalExecutorAndStore(t *testing.T) {
	ctx := context.Background()
	w, _ := hostCPUWiring(t, "")
	for _, c := range []struct {
		name string
		w    *wiring
	}{
		{"no executor (k8s or not built yet)", &wiring{Log: w.Log, Store: w.Store}},
		{"no store", &wiring{Log: w.Log, exec: w.exec}},
	} {
		if got := c.w.jobTargets(ctx); got != nil {
			t.Errorf("%s: got %+v", c.name, got)
		}
		if m, err := c.w.containerCPU(ctx, []string{"ard-1"}); c.w.exec == nil && (m != nil || err != nil) {
			t.Errorf("%s: containerCPU = %v, %v", c.name, m, err)
		}
	}
}

func TestContainerCPUGoesThroughExecutor(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "docker")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho 'ard-1 40.00%'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	w, _ := hostCPUWiring(t, bin)
	m, err := w.containerCPU(context.Background(), []string{"ard-1"})
	if err != nil || m["ard-1"] != 40 {
		t.Fatalf("containerCPU = %v, %v", m, err)
	}
	bad, _ := hostCPUWiring(t, "/bin/false")
	if _, err := bad.containerCPU(context.Background(), []string{"ard-1"}); err == nil {
		t.Fatal("docker failure must be an error")
	}
}
