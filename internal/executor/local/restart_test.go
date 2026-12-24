//go:build unix

package local

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
)

func TestRestartExitedJob(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	h, st := f.run(t, f.job(time.Minute), agent(t, "ok"))
	if st.State != executor.Exited || st.ExitCode != 0 {
		t.Fatalf("first run %+v", st)
	}
	h2, err := f.l.Restart(ctx, h, agent(t, "ok"))
	if err != nil {
		t.Fatal(err)
	}
	if h2.Timeout > time.Minute || h2.Timeout <= 0 {
		t.Errorf("timeout %v is not what was left", h2.Timeout)
	}
	if h2.Deadline.After(h.Deadline.Add(time.Second)) {
		t.Errorf("deadline moved from %v to %v", h.Deadline, h2.Deadline)
	}
	wctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	st2, err := executor.WaitFor(wctx, f.l, h2, 20*time.Millisecond)
	if err != nil || st2.State != executor.Exited || st2.ExitCode != 0 {
		t.Fatalf("second run %+v %v", st2, err)
	}
	if got := readFile(t, h2.StdoutPath); got != "out\nout\n" {
		t.Errorf("stdout not appended: %q", got)
	}
	if got := strings.Count(readFile(t, h2.LogPath), "err"); got != 2 {
		t.Errorf("log not appended: %d err lines", got)
	}
}

func TestRestartTimedOutJobRefused(t *testing.T) {
	f := newFixture(t)
	h, st := f.run(t, f.job(time.Second), agent(t, "hang"))
	if st.State != executor.TimedOut {
		t.Fatalf("status %+v", st)
	}
	if _, err := f.l.Restart(context.Background(), h, agent(t, "ok")); !errors.Is(err, executor.ErrNoRestart) {
		t.Fatalf("err %v, want ErrNoRestart", err)
	}
}

func TestRestartUnknownJobRefused(t *testing.T) {
	f := newFixture(t)
	h := executor.Handle{JobID: "nope", Deadline: time.Now().Add(time.Hour)}
	if _, err := f.l.Restart(context.Background(), h, agent(t, "ok")); !errors.Is(err, executor.ErrNoRestart) {
		t.Fatalf("err %v, want ErrNoRestart", err)
	}
}

func TestRestartFailedStartRestoresTrack(t *testing.T) {
	f := newFixture(t)
	h, _ := f.run(t, f.job(time.Minute), agent(t, "ok"))
	_, err := f.l.Restart(context.Background(), h, executor.Command{Path: "/nonexistent/agent"})
	if err == nil || errors.Is(err, executor.ErrNoRestart) {
		t.Fatalf("err %v, want a start error", err)
	}
	st, err := f.l.Status(context.Background(), h)
	if err != nil || st.State != executor.Exited || st.ExitCode != 0 {
		t.Fatalf("status after failed restart %+v %v", st, err)
	}
	// The job can still be restarted.
	if _, err := f.l.Restart(context.Background(), h, agent(t, "ok")); err != nil {
		t.Fatalf("second restart: %v", err)
	}
}
