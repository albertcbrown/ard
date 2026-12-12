package hoststat

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Thresholds of the low-disk gate, in GiB free. The pool stops starting jobs
// below DiskPauseGiB and starts again above DiskResumeGiB.
const (
	DiskPauseGiB  = 2.0
	DiskResumeGiB = 3.0

	diskRefresh = 10 * time.Second
	diskTimeout = 2 * time.Second
)

// DiskGate tells the pool whether free disk is too low to start jobs. It has
// hysteresis: it pauses below 2 GiB and resumes above 3 GiB. Readings are
// cached for diskRefresh, so the pool, which asks per candidate under its
// lock, rarely waits on I/O. A nil *DiskGate never gates.
type DiskGate struct {
	probe Probe
	paths []string
	now   func() time.Time
	log   *slog.Logger

	mu       sync.Mutex
	paused   bool
	free     uint64
	path     string
	readAt   time.Time
	warned   bool
	episodes int
}

// NewDiskGate builds a gate over the volumes holding paths. now nil means
// time.Now; log nil means slog.Default.
func NewDiskGate(p Probe, paths []string, now func() time.Time, log *slog.Logger) *DiskGate {
	if now == nil {
		now = time.Now
	}
	if log == nil {
		log = slog.Default()
	}
	return &DiskGate{probe: p, paths: paths, now: now, log: log}
}

// refreshLocked re-reads the volumes when the cached reading is old.
func (g *DiskGate) refreshLocked() {
	now := g.now()
	if !g.readAt.IsZero() && now.Sub(g.readAt) < diskRefresh {
		return
	}
	g.readAt = now
	ctx, cancel := context.WithTimeout(context.Background(), diskTimeout)
	defer cancel()
	var (
		min  uint64
		at   string
		have bool
	)
	for _, p := range g.paths {
		free, _, _, err := g.probe.Disk(ctx, p)
		if err != nil {
			if !g.warned {
				g.warned = true
				g.log.Warn("hoststat.disk_gate_probe_failed", "path", p, "err", err.Error())
			}
			continue
		}
		if !have || free < min {
			min, at, have = free, p, true
		}
	}
	if !have {
		return // keep the current state
	}
	g.warned = false
	g.free, g.path = min, at
	switch {
	case !g.paused && float64(min) < DiskPauseGiB*GiB:
		g.paused = true
		g.episodes++
		g.log.Warn("pool.disk_low", "path", at, "free_bytes", min)
	case g.paused && float64(min) > DiskResumeGiB*GiB:
		g.paused = false
		g.log.Info("pool.disk_resumed", "path", at, "free_bytes", min)
	}
}

// Low reports whether new jobs must not start, with a reason for the pool's
// decision log.
func (g *DiskGate) Low() (bool, string) {
	if g == nil || g.probe == nil {
		return false, ""
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refreshLocked()
	if !g.paused {
		return false, ""
	}
	return true, fmt.Sprintf("disk low: %.1f GiB free on %s", float64(g.free)/GiB, g.path)
}

// DiskPaused reports the gate state for the command center and the status
// notice: whether it is paused, the lowest free bytes and that volume's path.
func (g *DiskGate) DiskPaused() (bool, uint64, string) {
	if g == nil || g.probe == nil {
		return false, 0, ""
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refreshLocked()
	return g.paused, g.free, g.path
}

// Episode counts how many low-disk episodes have begun in this process.
func (g *DiskGate) Episode() int {
	if g == nil {
		return 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.episodes
}
