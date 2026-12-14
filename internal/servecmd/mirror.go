package servecmd

import (
	"context"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/mirror"
)

// mirrorName is the loop's name; the UI's R key wakes it by this name.
const mirrorName = "mirror"

// mirrorFloor is the fastest the mirror loop may poll (below the 1m floor of
// the other loops).
const mirrorFloor = 5 * time.Second

// mirrorTicker runs the mirror poller. It only reads, so it needs no effect
// layer, behaves the same under --dry-run and is not gated by the kill
// switch or pause. Like every loop it runs only in the leader process.
type mirrorTicker struct {
	poller *mirror.Poller
}

func mirrorLoop(w *wiring) controller.Loop {
	return &mirrorTicker{poller: &mirror.Poller{Reader: w.Reader, M: w.mirror, Now: time.Now, Log: w.Log}}
}

func (l *mirrorTicker) Name() string { return mirrorName }
func (l *mirrorTicker) Claims() bool { return false }
func (l *mirrorTicker) Interval(cfg *config.Resolved) time.Duration {
	return time.Duration(cfg.Intervals.Mirror)
}

// MinInterval lowers the scheduler floor to 5s for this loop.
func (l *mirrorTicker) MinInterval() time.Duration { return mirrorFloor }

// NoBackoff keeps the poller retrying every interval after errors: claims
// stay paused until a poll succeeds.
func (l *mirrorTicker) NoBackoff() bool { return true }

func (l *mirrorTicker) Tick(ctx context.Context, env controller.Env) error {
	if l.poller.M == nil || l.poller.Reader == nil {
		return nil
	}
	if err := l.poller.Poll(ctx); err != nil {
		return err
	}
	if env.Log != nil {
		c := l.poller.M.Counts()
		env.Log.Debug("mirror.polled", "open", len(l.poller.M.Open()), "rest", c.REST, "not_modified", c.NotModified, "resyncs", c.Resyncs)
	}
	return nil
}
