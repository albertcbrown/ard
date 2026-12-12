package servecmd

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
)

type fakeDisk struct{ paused bool }

func (f *fakeDisk) DiskPaused() (bool, uint64, string) { return f.paused, 1 << 30, "/x" }

type fakeFx struct{ bodies []string }

func (f *fakeFx) CreateComment(_ context.Context, _ int, b string) (github.Comment, error) {
	f.bodies = append(f.bodies, b)
	return github.Comment{}, nil
}

func TestDiskNoticeOncePerEpisode(t *testing.T) {
	d, fx := &fakeDisk{}, &fakeFx{}
	n := &diskNotice{g: d, fx: fx, statusIssue: func() int { return 7 }, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	tick := func() {
		if err := n.Tick(context.Background(), controller.Env{}); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	d.paused = true
	tick()
	tick()
	d.paused = false
	tick()
	tick()
	if len(fx.bodies) != 2 {
		t.Fatalf("comments = %d, want 2: %q", len(fx.bodies), fx.bodies)
	}
}

func TestDiskNoticeWaitsForStatusIssue(t *testing.T) {
	fx := &fakeFx{}
	n := &diskNotice{g: &fakeDisk{paused: true}, fx: fx, statusIssue: func() int { return 0 }}
	_ = n.Tick(context.Background(), controller.Env{})
	if len(fx.bodies) != 0 {
		t.Error("posted without a status issue")
	}
}
