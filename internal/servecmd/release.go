package servecmd

import (
	"context"
	"fmt"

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
