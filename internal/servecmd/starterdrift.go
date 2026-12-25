package servecmd

import (
	"context"
	"log/slog"
	"path"
	"strings"
	"sync"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/snapshot"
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
	// proposed is the number of the ard-init PR proposed from the command
	// center; cleared when a new snapshot shows no drift (the PR merged).
	proposed int
	// commentedSHA is the snapshot SHA whose drift set the status comment covered.
	commentedSHA string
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
	if r.Drifted() == 0 {
		w.proposed = 0
	}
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

// View is the drift as the command center shows it.
func (w *driftWatch) View() snapshot.StarterView {
	if w == nil {
		return snapshot.StarterView{}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	r := w.latest
	v := snapshot.StarterView{BinaryOlder: r.BinaryOlder, Proposed: w.proposed}
	if r.BinaryOlder {
		return v
	}
	v.Drifted, v.Warnings = r.Drifted(), r.Warnings()
	for _, f := range r.Files {
		if f.Severity == starterdrift.Warning {
			v.Warn = append(v.Warn, warnLine(f))
		}
	}
	return v
}

// warnLine names the role and the file: "scanners/cve: scan is behind the starter".
func warnLine(f starterdrift.FileDrift) string {
	parts := strings.Split(f.Path, "/")
	role := f.Path
	if len(parts) >= 4 && parts[0] == ".ard" {
		role = parts[1] + "/" + parts[2]
	}
	return role + ": " + path.Base(f.Path) + " is behind the starter"
}

// markProposed records the PR the command center opened.
func (w *driftWatch) markProposed(n int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.proposed = n
}

// claimComment reports whether the status comment for the current drift set
// is still to be posted, and marks it posted.
func (w *driftWatch) claimComment() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.lastSHA == "" || w.commentedSHA == w.lastSHA {
		return false
	}
	w.commentedSHA = w.lastSHA
	return true
}
