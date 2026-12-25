package reaper

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
)

type probeExec struct {
	*fakeExec
	up bool
}

func (p *probeExec) DockerUp() bool { return p.up }

func TestDockerOutageWarnsOnce(t *testing.T) {
	h := newHarness(t)
	var buf bytes.Buffer
	h.r.d.Log = slog.New(slog.NewTextHandler(&buf, nil))
	pe := &probeExec{fakeExec: h.ex}
	h.r.d.Executor = pe

	sj, _ := h.startJob(205)
	if err := h.store.Complete(context.Background(), sj.ID, nil); err != nil {
		t.Fatal(err)
	}
	h.clk.add(24 * time.Hour)
	h.ex.err = &executor.DockerUnavailableError{Reason: "cannot connect"}
	for i := 0; i < 3; i++ {
		h.mustTick()
	}
	if n := strings.Count(buf.String(), "reaper.docker_unavailable"); n != 1 {
		t.Errorf("warned %d times, want 1:\n%s", n, buf.String())
	}
	if strings.Contains(buf.String(), "level=ERROR") {
		t.Errorf("error logged during outage:\n%s", buf.String())
	}
	if !h.job(sj.ID).CleanedAt.IsZero() {
		t.Fatal("cleaned during outage")
	}
	h.ex.err = nil
	h.mustTick()
	if h.job(sj.ID).CleanedAt.IsZero() {
		t.Error("not cleaned after the outage")
	}
}

func TestDockerSkipUntilProbeUp(t *testing.T) {
	h := newHarness(t)
	var buf bytes.Buffer
	h.r.d.Log = slog.New(slog.NewTextHandler(&buf, nil))
	pe := &probeExec{fakeExec: h.ex}
	h.r.d.Executor = pe
	dh := executor.Handle{JobID: "j", Kind: "docker"}
	host := executor.Handle{JobID: "k", Kind: "host"}

	if h.r.dockerSkip(dh) {
		t.Fatal("skipped before any outage")
	}
	if err := h.r.noteDocker(dh, true, &executor.DockerUnavailableError{}); err != nil {
		t.Fatalf("typed error leaked: %v", err)
	}
	if !h.r.dockerSkip(dh) {
		t.Error("docker job not skipped while down")
	}
	if h.r.dockerSkip(host) {
		t.Error("host job skipped during a docker outage")
	}
	pe.up = true
	if h.r.dockerSkip(dh) {
		t.Error("still skipped after the probe reports up")
	}
	if !strings.Contains(buf.String(), "reaper.docker_recovered") {
		t.Errorf("no recovery log:\n%s", buf.String())
	}
}
