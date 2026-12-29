package servecmd

import (
	"context"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/mirror"
)

func TestMirrorLoopIdentityAndFloor(t *testing.T) {
	l := mirrorLoop(&wiring{mirror: mirror.New(nil), Reader: fake.New()})
	cfg := &config.Resolved{}
	cfg.Intervals.Mirror = config.Duration(30 * time.Second)
	if l.Claims() || l.Name() != "mirror" || l.Interval(cfg) != 30*time.Second {
		t.Fatalf("claims=%v name=%q interval=%v", l.Claims(), l.Name(), l.Interval(cfg))
	}
	f, ok := l.(controller.IntervalFloorer)
	if !ok || f.MinInterval() != 5*time.Second {
		t.Fatalf("floor = %v, %v", f, ok)
	}
}

func TestMirrorLoopNoBackoff(t *testing.T) {
	l := mirrorLoop(&wiring{mirror: mirror.New(nil), Reader: fake.New()})
	nb, ok := l.(controller.NoBackoffer)
	if !ok || !nb.NoBackoff() {
		t.Fatalf("NoBackoffer = %v, %v", nb, ok)
	}
}

func TestMirrorLoopFillsMirrorOverMoreThan200Issues(t *testing.T) {
	f := fake.New()
	for i := 0; i < 250; i++ {
		f.SeedIssue(github.Issue{Title: "x", State: github.StateOpen})
	}
	m := mirror.New(time.Now)
	l := mirrorLoop(&wiring{mirror: m, Reader: f})
	if m.Loaded() {
		t.Fatal("loaded before the first tick")
	}
	if err := l.Tick(context.Background(), controller.Env{}); err != nil {
		t.Fatal(err)
	}
	if !m.Loaded() || len(m.Open()) != 250 || m.LastPoll().IsZero() {
		t.Fatalf("loaded=%v open=%d", m.Loaded(), len(m.Open()))
	}
}
