package servecmd

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// newDiskGate builds the low-disk gate. Under executor k8s only the
// controller's own volume (~/.ard) counts; the clone is where no job runs.
func (w *wiring) newDiskGate(cfg *config.Resolved, clone string, log *slog.Logger) *hoststat.DiskGate {
	paths := []string{w.ardRoot()}
	if cfg == nil || cfg.Executor != "k8s" {
		paths = append(paths, clone)
	}
	return hoststat.NewDiskGate(hoststat.NewProbe(), paths, nil, log)
}

// diskDenied is the pool's Options.Disk.
func (w *wiring) diskDenied(pool.Candidate) (bool, string) { return w.disk.Low() }

type diskSrc struct{ g *hoststat.DiskGate }

func (d diskSrc) DiskPaused() (bool, uint64, string) { return d.g.DiskPaused() }

// diskSource is nil-safe: no gate means no Sources.Disk.
func diskSource(g *hoststat.DiskGate) snapshot.DiskSource {
	if g == nil {
		return nil
	}
	return diskSrc{g}
}

// diskState is what the notice loop reads from the gate.
type diskState interface {
	DiskPaused() (paused bool, free uint64, path string)
}

// diskNoticeEffects is the part of effects.Effects the notice loop uses.
type diskNoticeEffects interface {
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
}

// diskNotice posts one status-issue comment when a low-disk episode begins
// and one when it ends. A restart mid-episode posts the first at most once
// more. Under dry-run the effect layer only records the comment.
type diskNotice struct {
	g           diskState
	fx          diskNoticeEffects
	statusIssue func() int
	log         *slog.Logger

	mu     sync.Mutex
	posted bool
}

func diskLoop(w *wiring) controller.Loop {
	return &diskNotice{g: diskSrc{w.disk}, fx: w.Effects,
		statusIssue: func() int { return int(w.statusIssue.Load()) }, log: w.Log}
}

func (*diskNotice) Name() string                            { return "disk" }
func (*diskNotice) Interval(*config.Resolved) time.Duration { return time.Minute }
func (*diskNotice) Claims() bool                            { return false }

// Tick posts the notice that is due.
func (n *diskNotice) Tick(ctx context.Context, _ controller.Env) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	issue := n.statusIssue()
	if issue == 0 {
		return nil
	}
	paused, free, path := n.g.DiskPaused()
	if paused == n.posted {
		return nil
	}
	body := "<!-- ard:disk -->\n**ard · disk recovered**\n\nFree disk is above 3 GiB again; new jobs resumed.\n"
	if paused {
		body = fmt.Sprintf("<!-- ard:disk -->\n**ard · disk low**\n\ndisk low: ard paused new jobs (%.1f GiB free on `%s`). Running jobs finish; new jobs resume above 3 GiB free.\n",
			float64(free)/hoststat.GiB, path)
	}
	if _, err := n.fx.CreateComment(ctx, issue, body); err != nil {
		n.log.Error("disk.notice_failed", "error", err)
		return nil
	}
	n.posted = paused
	return nil
}
