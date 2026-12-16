package controller

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/config"
)

type reportingLoop struct {
	name string
	rec  OutcomeRecorder
}

func (l *reportingLoop) Name() string                            { return l.name }
func (l *reportingLoop) Interval(*config.Resolved) time.Duration { return time.Minute }
func (l *reportingLoop) Claims() bool                            { return true }
func (l *reportingLoop) Outcome() TickOutcome                    { return l.rec.Outcome() }
func (l *reportingLoop) Tick(context.Context, Env) (err error) {
	defer l.rec.Begin()(&err)
	l.rec.SetCandidates(3)
	l.rec.Claim()
	l.rec.Skip(7, SkipBusy)
	l.rec.Skip(8, SkipBusy)
	return errors.New("boom")
}

type plainLoop struct{ name string }

func (l plainLoop) Name() string                            { return l.name }
func (l plainLoop) Interval(*config.Resolved) time.Duration { return time.Minute }
func (l plainLoop) Claims() bool                            { return false }
func (l plainLoop) Tick(context.Context, Env) error         { return nil }

func newOutcomeController(t *testing.T, loops ...Loop) *Controller {
	t.Helper()
	log, _ := newLog()
	c, err := New(Deps{Log: log, Config: func(context.Context) (*config.Resolved, error) { return nil, nil },
		Pause: noPause{}}, loops...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestOutcomesReportsLoopsAndSkipsOthers(t *testing.T) {
	rl := &reportingLoop{name: "workers"}
	c := newOutcomeController(t, rl, plainLoop{"reaper"})
	if got := c.Outcomes(); len(got) != 0 {
		t.Fatalf("before any tick: %+v", got)
	}
	_ = rl.Tick(context.Background(), Env{})
	got := c.Outcomes()
	o, ok := got["workers"]
	if !ok || len(got) != 1 {
		t.Fatalf("Outcomes = %+v", got)
	}
	if o.Candidates != 3 || o.Claims != 1 || o.Skips[SkipBusy] != 2 || len(o.Items) != 2 || o.Err != "boom" || o.At.IsZero() {
		t.Fatalf("outcome = %+v", o)
	}
	o.Skips[SkipBusy] = 99 // a copy: the loop's own record is untouched
	if rl.Outcome().Skips[SkipBusy] != 2 {
		t.Fatal("Outcome shares its map")
	}
}

func TestOutcomeBounded(t *testing.T) {
	var r OutcomeRecorder
	end := r.Begin()
	for i := 0; i < maxOutcomeItems+20; i++ {
		r.Skip(i, SkipHeld)
	}
	end(nil)
	o := r.Outcome()
	if len(o.Items) != maxOutcomeItems || o.Skips[SkipHeld] != maxOutcomeItems+20 {
		t.Fatalf("items %d skips %d", len(o.Items), o.Skips[SkipHeld])
	}
}

func TestOutcomeRace(t *testing.T) {
	rl := &reportingLoop{name: "workers"}
	c := newOutcomeController(t, rl)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = rl.Tick(context.Background(), Env{})
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = c.Outcomes()
			}
		}()
	}
	wg.Wait()
}

type noPause struct{}

func (noPause) Check(context.Context, *config.Resolved) PauseState { return PauseState{} }

func TestOutcomeSetQueue(t *testing.T) {
	var r OutcomeRecorder
	in := []QueueItem{{Number: 7, Position: 1}, {Number: 9, Position: 2}}
	end := r.Begin()
	r.SetQueue(in)
	in[0].Number = 99 // the recorder must hold a copy
	end(nil)
	got := r.Outcome().Queue
	if len(got) != 2 || got[0].Number != 7 || got[0].Position != 1 || got[1].Number != 9 || got[1].Position != 2 {
		t.Fatalf("Queue = %+v", got)
	}
	end = r.Begin()
	r.SetQueue(nil)
	end(nil)
	if got := r.Outcome().Queue; len(got) != 0 {
		t.Fatalf("Queue after nil = %+v, want empty", got)
	}
}
