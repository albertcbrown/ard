package scanner

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
)

func TestDockerUnavailableSkipsOncePerOutage(t *testing.T) {
	h := newHarness(t, nil)
	var buf bytes.Buffer
	h.p.Log = slog.New(slog.NewTextHandler(&buf, nil))
	h.p.DockerOutages = &DockerOutages{}
	down := fmt.Errorf("scanner: prepare scan: %w", &executor.DockerUnavailableError{Reason: "cannot connect"})

	for i := 0; i < 3; i++ {
		h.eng.failNext(down)
		res, err := h.run()
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
		if res.Outcome != OutcomeSkipped {
			t.Fatalf("run %d outcome = %q", i, res.Outcome)
		}
	}
	if n := strings.Count(buf.String(), "reason=docker_unavailable"); n != 1 {
		t.Errorf("skip logged %d times, want 1:\n%s", n, buf.String())
	}
	if v, err := h.store.Meta(h.ctx, MetaFailCount); err == nil && v != "" && v != "0" {
		t.Errorf("fail count = %q", v)
	}

	// A success ends the outage; the next one logs again.
	h.mustRun()
	h.eng.failNext(down)
	if _, err := h.run(); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(buf.String(), "reason=docker_unavailable"); n != 2 {
		t.Errorf("skip logged %d times after second outage, want 2", n)
	}

	// A plain error still counts.
	h.eng.failNext(errors.New("boom"))
	res, _ := h.run()
	if res.Outcome != OutcomeError {
		t.Errorf("plain error outcome = %q", res.Outcome)
	}
}
