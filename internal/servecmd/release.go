package servecmd

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/state"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

// releaseEffects is the part of effects.Effects releaseWaiting uses.
type releaseEffects interface {
	AddLabels(ctx context.Context, n int, labels ...string) error
	RemoveLabel(ctx context.Context, n int, label string) error
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
}

// engineerRole is the triage role that writes the plan.
const engineerRole = "engineer"

// releaseWaiting is the approvals watch's release of an ard:waiting issue
// whose blockers all closed as completed: the old approval and the stale
// engineer :done are cleared, the engineer triage is requested again so the
// plan is refreshed against main, and ard:waiting is removed last. Removals
// treat a missing label as success, so after a crash the watch simply finds
// the issue still waiting and repeats the steps. Every call goes through the
// effect layer, so a dry run only logs.
func releaseWaiting(ctx context.Context, e releaseEffects, n int) error {
	steps := []struct {
		what string
		do   func() error
	}{
		{"remove " + labels.Approved, func() error { return e.RemoveLabel(ctx, n, labels.Approved) }},
		{"remove engineer done", func() error { return e.RemoveLabel(ctx, n, labels.Done(labels.StageTriage, engineerRole)) }},
		{"request engineer", func() error { return e.AddLabels(ctx, n, labels.Request(labels.StageTriage, engineerRole)) }},
		{"comment", func() error {
			_, err := e.CreateComment(ctx, n, "**ard · triage · unblocked**\n\nEvery issue this one was blocked by has closed. "+
				"The approval is cleared because the plan is being refreshed against `main`; add `"+labels.Approved+"` again once triage finishes.")
			return err
		}},
		{"remove " + labels.Waiting, func() error { return e.RemoveLabel(ctx, n, labels.Waiting) }},
	}
	for _, s := range steps {
		if err := s.do(); err != nil {
			return fmt.Errorf("release issue %d: %s: %w", n, s.what, err)
		}
	}
	return nil
}

// blockedByReader returns the reader's live BlockedBy, or nil without a reader.
func blockedByReader(r github.Reader) func(context.Context, int) ([]github.IssueRef, error) {
	if r == nil {
		return nil
	}
	return r.BlockedBy
}

// appendEventFn returns the store's AppendEvent, or nil without a store.
func appendEventFn(s *state.Store) func(context.Context, state.Event) error {
	if s == nil {
		return nil
	}
	return s.AppendEvent
}

// approvalRelease picks the release for an ard:waiting issue: the triage
// kind when its labels say a triage role is outstanding, else the gate kind.
// Without a live blocker reader a triage-waiting issue is left waiting.
func approvalRelease(e releaseEffects, blockedBy func(context.Context, int) ([]github.IssueRef, error), labelsOf func(int) ([]string, bool)) func(context.Context, int) error {
	return func(ctx context.Context, n int) error {
		if ls, ok := labelsOf(n); ok && labels.TriageWaiting(ls) {
			if blockedBy == nil {
				return nil
			}
			return releaseTriageWaiting(ctx, e, blockedBy, n, ls)
		}
		return releaseWaiting(ctx, e, n)
	}
}

// releaseTriageWaiting releases a triage-waiting issue (a triage role ended
// blocked on open links). A live read must show no open blocker; a stale
// mirror or a failed read does nothing. The approval is cleared, the
// engineer :done is removed when present so the plan is refreshed, the
// outstanding request labels are added again, and ard:waiting goes last.
func releaseTriageWaiting(ctx context.Context, e releaseEffects, blockedBy func(context.Context, int) ([]github.IssueRef, error), n int, ls []string) error {
	refs, err := blockedBy(ctx, n)
	if err != nil {
		return fmt.Errorf("release issue %d: read blockers: %w", n, err)
	}
	for _, r := range refs {
		if r.Repo == "" && r.State != github.StateClosed {
			return nil
		}
	}
	roles := labels.OutstandingTriage(ls)
	engineerDone := slices.Contains(ls, labels.Done(labels.StageTriage, engineerRole))
	if engineerDone && !slices.Contains(roles, engineerRole) {
		roles = append(roles, engineerRole)
	}
	approved := slices.Contains(ls, labels.Approved)
	var names []string
	for _, r := range roles {
		names = append(names, "`triage:"+r+"`")
	}
	body := "**ard · triage · unblocked**\n\nEvery issue this one was blocked by has closed. ard re-runs " + strings.Join(names, ", ") + "."
	if approved {
		body += " The approval is cleared; add `" + labels.Approved + "` again once triage finishes."
	}
	do := func(what string, f func() error) error {
		if err := f(); err != nil {
			return fmt.Errorf("release issue %d: %s: %w", n, what, err)
		}
		return nil
	}
	if err := do("remove "+labels.Approved, func() error { return e.RemoveLabel(ctx, n, labels.Approved) }); err != nil {
		return err
	}
	if engineerDone {
		if err := do("remove engineer done", func() error { return e.RemoveLabel(ctx, n, labels.Done(labels.StageTriage, engineerRole)) }); err != nil {
			return err
		}
	}
	for _, r := range roles {
		l := labels.Request(labels.StageTriage, r)
		if r == "lead" {
			l = labels.Pending
		}
		if err := do("request "+r, func() error { return e.AddLabels(ctx, n, l) }); err != nil {
			return err
		}
	}
	if err := do("comment", func() error { _, err := e.CreateComment(ctx, n, body); return err }); err != nil {
		return err
	}
	return do("remove "+labels.Waiting, func() error { return e.RemoveLabel(ctx, n, labels.Waiting) })
}

// dropTriageWaiting escalates a triage-waiting issue whose blocker closed as
// not planned or a duplicate: one comment per blocker, ard:needs-human, and
// ard:waiting removed last.
func dropTriageWaiting(ctx context.Context, e releaseEffects, n int, drops []controller.Drop) error {
	for _, d := range drops {
		why := "as not planned"
		if d.Reason == github.ReasonDuplicate {
			why = "as duplicate"
		}
		body := fmt.Sprintf("**ard · triage · needs a human**\n\n#%d was closed %s, so ard will not wait for it. "+
			"A maintainer can remove it from \"Blocked by\" and remove `%s`; triage then runs again.", d.Number, why, labels.NeedsHuman)
		if _, err := e.CreateComment(ctx, n, body); err != nil {
			return fmt.Errorf("escalate issue %d: comment: %w", n, err)
		}
	}
	if err := e.AddLabels(ctx, n, labels.NeedsHuman); err != nil {
		return fmt.Errorf("escalate issue %d: add %s: %w", n, labels.NeedsHuman, err)
	}
	if err := e.RemoveLabel(ctx, n, labels.Waiting); err != nil {
		return fmt.Errorf("escalate issue %d: remove %s: %w", n, labels.Waiting, err)
	}
	return nil
}
