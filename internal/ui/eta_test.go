package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func TestRemaining(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "0s"}, {time.Second, "1s"}, {59 * time.Second, "59s"}, {60 * time.Second, "1m 0s"},
		{64 * time.Second, "1m 4s"}, {59*time.Minute + 59*time.Second, "59m 59s"},
		{time.Hour, "1h 0m"}, {2*time.Hour + 5*time.Minute, "2h 5m"},
		{23*time.Hour + 59*time.Minute, "23h 59m"}, {24 * time.Hour, "1d 0h"},
		{27 * time.Hour, "1d 3h"}, {-5 * time.Second, "0s"},
	}
	for _, c := range cases {
		if got := remaining(c.d); got != c.want {
			t.Errorf("remaining(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestETARemainingTicksAndOverdue(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	e := snapshot.ETA{At: t0.Add(64 * time.Second), Known: true}
	if got := etaRemaining(e, t0); got != "~1m 4s" {
		t.Errorf("got %q", got)
	}
	if got := etaRemaining(e, t0.Add(time.Second)); got != "~1m 3s" {
		t.Errorf("got %q", got)
	}
	if got := etaRemaining(e, t0.Add(time.Hour)); got != "~0s" {
		t.Errorf("late, not overdue: got %q", got)
	}
	o := snapshot.RunningETA(t0, time.Minute, true, 3*time.Minute+10*time.Second)
	if got := etaRemaining(o, t0); got != "overdue 2m 10s" {
		t.Errorf("got %q", got)
	}
	if got := etaRemaining(o, t0.Add(time.Second)); got != "overdue 2m 11s" {
		t.Errorf("got %q", got)
	}
}

func TestMasterDetailETATicks(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	s := snapshot.Snapshot{TakenAt: t0, Running: []snapshot.RunningJob{
		{Issue: 7, ETA: snapshot.ETA{At: t0.Add(64 * time.Second), Known: true}}}}
	if got := etaText(s, 7, t0); got != "running, ends in ~1m 4s" {
		t.Errorf("got %q", got)
	}
	if got := etaText(s, 7, t0.Add(time.Second)); got != "running, ends in ~1m 3s" {
		t.Errorf("got %q", got)
	}
	s.Running[0].ETA = snapshot.RunningETA(t0, time.Minute, true, 3*time.Minute+10*time.Second)
	if got := etaText(s, 7, t0); got != "running, overdue 2m 10s" {
		t.Errorf("got %q", got)
	}
	s.Running[0].ETA = snapshot.ETA{}
	if got := etaText(s, 7, t0); !strings.Contains(got, "unknown") {
		t.Errorf("got %q", got)
	}
}
