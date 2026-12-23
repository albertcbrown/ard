package servecmd

import (
	"context"
	"testing"

	"github.com/albertcbrown/ard/internal/limits"
)

func TestLazyGateOpen(t *testing.T) {
	tests := []struct {
		name    string
		five    float64
		limited bool
	}{
		{"not-limited", 10, false},
		{"limited", 95, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := gateWiring(t, &fakeClock{t: limitT0}, tc.five, 10)
			g := lazyGate{w}
			if err := g.Ready(); err != nil {
				t.Fatalf("Ready: %v", err)
			}
			s, ok := g.Summarize(policyOf(w.cfg.Load().Limits))
			if ok != tc.limited {
				t.Fatalf("ok = %v, want %v (%+v)", ok, tc.limited, s)
			}
			if !tc.limited {
				return
			}
			if s.Window != "five_hour" || s.Percent != 95 || s.Episode == "" {
				t.Errorf("summary = %+v", s)
			}
		})
	}
}

func TestLazyGateMissedCount(t *testing.T) {
	w := limitWiring(t, &fakeClock{t: limitT0})
	g := lazyGate{w}
	if got := g.MissedCount(); got != 0 {
		t.Errorf("fresh MissedCount = %d, want 0", got)
	}
	for range 2 {
		if err := w.lim.Missed(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if got := g.MissedCount(); got != 2 {
		t.Errorf("MissedCount = %d, want 2", got)
	}
}

func TestLazyGateBookUnavailable(t *testing.T) {
	w := newTestWiring(t)
	if err := w.Store.Close(); err != nil {
		t.Fatal(err)
	}
	g := lazyGate{w}
	if err := g.Ready(); err == nil {
		t.Error("Ready = nil, want error")
	}
	if s, ok := g.Summarize(limits.Policy{}); ok || s != (limits.Summary{}) {
		t.Errorf("Summarize = %+v, %v", s, ok)
	}
	if got := g.MissedCount(); got != 0 {
		t.Errorf("MissedCount = %d, want 0", got)
	}
	if w.lim != nil {
		t.Error("failed open was cached")
	}
}
