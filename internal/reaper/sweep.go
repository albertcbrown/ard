package reaper

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/executor/workspace"
	"github.com/albertcbrown/ard/internal/state"
)

// sweepGrace protects an entry a job is still preparing: its row may not be
// written yet.
const sweepGrace = time.Hour

// Sweeper is the optional part of an executor that keeps a shared work
// directory (*local.Local). The kube executor does not implement it.
type Sweeper interface {
	WorkEntries(ctx context.Context) ([]executor.WorkEntry, error)
	RemoveWorkEntry(ctx context.Context, e executor.WorkEntry) error
}

// sweepOrphans removes work-directory entries no job owns: the job id (after
// the step suffix and .home are stripped) has no row, or the job ended, is past
// its keep time and is already marked cleaned. Running jobs, jobs holding a
// pool slot, jobs not yet cleaned or kept (keep_until in the future, which
// retention extends for ard:keep), entries newer than sweepGrace and names
// that are not job entries (lanes) are never touched. Dry-run only logs.
func (r *Reaper) sweepOrphans(ctx context.Context) []error {
	sw, ok := r.d.Executor.(Sweeper)
	if !ok {
		return nil
	}
	ents, err := sw.WorkEntries(ctx)
	if err != nil {
		return []error{fmt.Errorf("reaper: list work entries: %w", err)}
	}
	now := r.now()
	dry := r.d.Effects != nil && r.d.Effects.DryRun()
	var errs []error
	for _, e := range ents {
		id, ok := workspace.EntryJobID(e.Name)
		if !ok || now.Sub(e.ModTime) < sweepGrace {
			continue
		}
		reason, remove := r.orphanReason(ctx, id, now)
		if !remove {
			continue
		}
		if dry {
			r.log().Info("reaper.sweep_would_remove", "entry", e.Path, "job", id, "reason", reason)
			continue
		}
		if err := sw.RemoveWorkEntry(ctx, e); err != nil {
			r.log().Error("executor.cleanup_failed", "job", id, "path", e.Path, "error", err)
			errs = append(errs, fmt.Errorf("reaper: sweep %s: %w", e.Path, err))
			continue
		}
		r.log().Info("reaper.sweep_removed", "entry", e.Path, "job", id, "reason", reason)
	}
	return errs
}

func (r *Reaper) orphanReason(ctx context.Context, id string, now time.Time) (string, bool) {
	sj, err := r.d.Store.Job(ctx, id)
	switch {
	case errors.Is(err, state.ErrNotFound):
		return "no job row", true
	case err != nil:
		return "", false
	}
	if sj.Status == state.StatusRunning || r.slot(sj) != nil ||
		sj.EndedAt.IsZero() || sj.CleanedAt.IsZero() || sj.KeepUntil.After(now) {
		return "", false
	}
	return "cleaned and past retention", true
}
