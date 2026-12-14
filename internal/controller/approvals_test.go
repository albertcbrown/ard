package controller

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
)

type wakeRec struct {
	mu   sync.Mutex
	got  []string
	call int
}

func (w *wakeRec) wake(reason string, names ...string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.got = append(w.got, reason+":"+join(names))
	w.call++
}

func join(ns []string) string {
	s := ""
	for i, n := range ns {
		if i > 0 {
			s += ","
		}
		s += n
	}
	return s
}

func watchTick(t *testing.T, w *ApprovalWatch) error {
	t.Helper()
	log, _ := newLog()
	return w.Tick(context.Background(), Env{Log: log, Cfg: &config.Resolved{}})
}

var (
	closedDone = BlockerState{Closed: true, Reason: github.ReasonCompleted}
	openBlock  = BlockerState{}
)

func TestApprovalWatchLoopContract(t *testing.T) {
	w := &ApprovalWatch{}
	cfg := &config.Resolved{Intervals: config.Intervals{Approvals: config.Duration(time.Minute)}}
	if w.Name() != "approvals" || w.Claims() || w.Interval(cfg) != time.Minute {
		t.Error("loop contract")
	}
}

func TestApprovalWatchReleasesWaiting(t *testing.T) {
	cases := []struct {
		name     string
		blockers []BlockerState
		release  bool
		wake     string
	}{
		{"all-completed", []BlockerState{closedDone}, true, "unblocked-deps:triage"},
		{"one-still-open", []BlockerState{closedDone, openBlock}, false, ""},
		{"not-planned-left-to-gate", []BlockerState{{Closed: true, Reason: github.ReasonNotPlanned}}, false, "unblocked-deps:triage"},
		{"duplicate-left-to-gate", []BlockerState{{Closed: true, Reason: github.ReasonDuplicate}}, false, "unblocked-deps:triage"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := &wakeRec{}
			var released []int
			w := &ApprovalWatch{Wake: rec.wake,
				Waiting: func() []WaitingItem { return []WaitingItem{{Number: 7, Blockers: c.blockers}} },
				Release: func(_ context.Context, n int) error { released = append(released, n); return nil }}
			if err := watchTick(t, w); err != nil {
				t.Fatal(err)
			}
			if got := len(released) == 1; got != c.release {
				t.Errorf("released = %v, want %v", released, c.release)
			}
			if c.wake == "" && len(rec.got) != 0 || c.wake != "" && !reflect.DeepEqual(rec.got, []string{c.wake}) {
				t.Errorf("wakes = %v, want %q", rec.got, c.wake)
			}
		})
	}
}

func TestApprovalWatchReleaseErrorRetries(t *testing.T) {
	rec := &wakeRec{}
	fail := true
	calls := 0
	w := &ApprovalWatch{Wake: rec.wake,
		Waiting: func() []WaitingItem { return []WaitingItem{{Number: 7, Blockers: []BlockerState{closedDone}}} },
		Release: func(context.Context, int) error {
			calls++
			if fail {
				return errors.New("boom")
			}
			return nil
		}}
	if err := watchTick(t, w); err == nil {
		t.Fatal("want the release error")
	}
	fail = false
	if err := watchTick(t, w); err != nil || calls != 2 || rec.call != 1 {
		t.Errorf("err %v calls %d wakes %v", err, calls, rec.got)
	}
}

func TestApprovalWatchPausedDoesNothing(t *testing.T) {
	rec := &wakeRec{}
	read := 0
	w := &ApprovalWatch{Wake: rec.wake, Paused: func(context.Context) bool { return true },
		Waiting: func() []WaitingItem { read++; return nil },
		Release: func(context.Context, int) error { return nil }}
	_ = watchTick(t, w)
	if rec.call != 0 || read != 0 {
		t.Errorf("paused watch read %d and woke %v", read, rec.got)
	}
}
