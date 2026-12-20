package servecmd

import (
	"context"
	"log/slog"
	"sync"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/starterdrift"
)

// driftWatch checks the config snapshot against the built-in starters
// whenever the snapshot SHA changes, logs one starter.drift event per check
// and keeps the latest result for the command center. It is safe for
// concurrent use and cheap when the SHA has not changed.
type driftWatch struct {
	log     *slog.Logger
	version string

	mu      sync.Mutex
	lastSHA string
	latest  starterdrift.Result
}

// Observe runs the check when res is a snapshot not seen before. A config
// read from the working tree (empty SHA) is skipped.
func (w *driftWatch) Observe(res *config.Resolved) {
	if w == nil || res == nil || res.SHA == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if res.SHA == w.lastSHA {
		return
	}
	w.lastSHA = res.SHA
	r := starterdrift.CheckSnapshot(res, w.version)
	w.latest = r
	if w.log == nil {
		return
	}
	counts := r.Counts()
	w.log.Info("starter.drift",
		"sha", res.SHA,
		"binary_older", r.BinaryOlder,
		"current", counts[starterdrift.StateCurrent],
		"starter_updated", counts[starterdrift.StateStarterUpdated],
		"edited_and_starter_changed", counts[starterdrift.StateEditedAndStarterChanged],
		"missing", counts[starterdrift.StateMissing],
		"dropped", counts[starterdrift.StateDropped],
		"warnings", r.Warnings(),
		"notices", r.Drifted()-r.Warnings(),
	)
	if w.log.Enabled(context.Background(), slog.LevelDebug) {
		for _, f := range r.Files {
			if f.State != starterdrift.StateCurrent {
				w.log.Debug("starter.drift_file", "sha", res.SHA, "path", f.Path, "state", f.State, "severity", f.Severity)
			}
		}
	}
}

// Latest returns the most recent result; the zero Result before the first check.
func (w *driftWatch) Latest() starterdrift.Result {
	if w == nil {
		return starterdrift.Result{}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.latest
}
