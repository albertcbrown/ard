package controller

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

// ApprovalsName is the name of the approval watch loop.
const ApprovalsName = "approvals"

// Wake reasons logged as controller.wake reason=....
const (
	WakeCloseout  = "closeout"
	WakeApproval  = "approval"
	WakeUnblocked = "unblocked"
	WakeStart     = "start" // the triage gate started a worker

	WakeUnblockedDeps = "unblocked-deps" // the last blocker of an ard:waiting issue closed
	WakeReviewDone    = "review-done"    // a review finished: the merger may act
	WakeChecksGreen   = "checks-green"   // a PR's checks turned green: the merger may act
	WakeMirrorFresh   = "mirror_fresh"   // the mirror recovered from a stale pause
)

// BlockerState is what the mirror knows of one blocker of a waiting issue.
type BlockerState struct {
	Number int
	Closed bool
	Reason github.StateReason
}

// WaitingItem is an open ard:waiting issue and the state of its blockers.
type WaitingItem struct {
	Number   int
	Labels   []string
	Blockers []BlockerState
}

// Drop is a blocker that closed as not planned or as a duplicate.
type Drop struct {
	Number int
	Reason github.StateReason
}

// ApprovalWatch releases ard:waiting issues whose blockers have all closed.
// It runs no agent, takes no slot and makes no GitHub call: it reads the
// mirror. Human hand-offs (ard:approved added, ard:needs-human or
// ard:executor:failed removed) wake loops from the mirror's change events,
// so the tick is only an in-memory backstop for the release (#973).
type ApprovalWatch struct {
	// Waiting lists the open ard:waiting issues from the mirror, nil until
	// the mirror has loaded.
	Waiting func() []WaitingItem
	// Wake is Controller.WakeLoops. A nil Wake makes the watch do nothing.
	Wake func(reason string, names ...string)
	// Release re-arms the engineer triage of an issue whose blockers all
	// closed as completed, clears its approval and removes ard:waiting. It
	// must be safe to call again after a partial failure.
	Release func(ctx context.Context, n int) error
	// Dropped escalates a triage-waiting issue (see labels.TriageWaiting) one
	// of whose blockers closed as not planned or a duplicate: it comments per
	// blocker, adds ard:needs-human and removes ard:waiting. nil leaves such
	// an issue alone. Gate-waiting issues are left to the triage gate.
	Dropped func(ctx context.Context, n int, drops []Drop) error
	// Paused, when non-nil and true, skips the poll (the kill switch).
	Paused func(ctx context.Context) bool
}

// Name implements Loop.
func (*ApprovalWatch) Name() string { return ApprovalsName }

// Claims is false: the watch checks the kill switch itself.
func (*ApprovalWatch) Claims() bool { return false }

// Interval implements Loop.
func (*ApprovalWatch) Interval(cfg *config.Resolved) time.Duration {
	return time.Duration(cfg.Intervals.Approvals)
}

// Tick implements Loop. When all blockers of a waiting issue closed as
// completed it releases the issue and wakes triage. A blocker closed as not
// planned or a duplicate is left to the triage gate, which is woken to send
// the issue to a human.
func (w *ApprovalWatch) Tick(ctx context.Context, env Env) error {
	if w.Waiting == nil || w.Release == nil || w.Wake == nil {
		return nil
	}
	if w.Paused != nil && w.Paused(ctx) {
		return nil
	}
	var wake bool
	for _, it := range w.Waiting() {
		open, dropped := false, false
		var drops []Drop
		for _, b := range it.Blockers {
			switch {
			case !b.Closed:
				open = true
			case b.Reason == github.ReasonNotPlanned || b.Reason == github.ReasonDuplicate:
				dropped = true
				drops = append(drops, Drop{b.Number, b.Reason})
			}
		}
		switch {
		case dropped && labels.TriageWaiting(it.Labels):
			// The triage gate never sees this issue, so the watch escalates it.
			if w.Dropped != nil {
				if err := w.Dropped(ctx, it.Number, drops); err != nil {
					return fmt.Errorf("approval watch: dropped blocker of %d: %w", it.Number, err)
				}
			}
		case open:
		case dropped:
			wake = true // the gate escalates it
		default:
			if err := w.Release(ctx, it.Number); err != nil {
				return fmt.Errorf("approval watch: release %d: %w", it.Number, err)
			}
			wake = true
		}
	}
	if wake {
		w.Wake(WakeUnblockedDeps, "triage")
	}
	return nil
}

// Owners names the loops that act on an item, from its labels.
func Owners(it github.Issue) []string {
	var out []string
	add := func(n string) {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	for _, l := range it.Labels {
		if l == labels.Pending {
			add("triage")
		}
		p, ok := labels.Parse(l)
		if !ok || p.Kind != labels.KindRole {
			continue
		}
		switch p.Stage {
		case labels.StageTriage:
			add("triage")
		case labels.StageWorker:
			add("workers")
		case labels.StageReview:
			add("reviewers")
			if p.State == labels.StateChanges {
				add("reviewfix")
			}
		}
	}
	if len(out) == 0 {
		if it.IsPR {
			add("reviewers")
		} else {
			add("triage")
		}
	}
	return out
}
