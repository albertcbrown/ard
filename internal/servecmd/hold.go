package servecmd

import (
	"context"
	"fmt"
	"slices"

	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/prgate"
)

// prLister is the part of the GitHub reader holdFn needs.
type prLister interface {
	ListPRs(ctx context.Context, o github.ListPRsOpts) ([]github.PullRequest, error)
}

// holdFn returns the UI's hold/release action. Hold adds ard:needs-human to
// the issue only. Release removes it from the issue and from its open ard PR.
// Other hold labels are never touched. Every write goes through the effect
// layer, so a dry-run only logs it.
func holdFn(fx effects.Effects, gh prLister, wake func(reason string, names ...string)) func(n int, release bool) (string, error) {
	return func(n int, release bool) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), approveTimeout)
		defer cancel()
		dry := fx.DryRun()
		if !release {
			if err := fx.AddLabels(ctx, n, labels.NeedsHuman); err != nil {
				return "", fmt.Errorf("add %s to #%d: %w", labels.NeedsHuman, n, err)
			}
			if dry {
				return fmt.Sprintf("dry-run: would hold #%d", n), nil
			}
			return fmt.Sprintf("held #%d", n), nil
		}
		if err := fx.RemoveLabel(ctx, n, labels.NeedsHuman); err != nil {
			return "", fmt.Errorf("remove %s from #%d: %w", labels.NeedsHuman, n, err)
		}
		prs, err := gh.ListPRs(ctx, github.ListPRsOpts{State: github.StateOpen})
		if err != nil {
			return "", fmt.Errorf("released #%d but listing its PR failed: %w", n, err)
		}
		var cleared []int
		for _, pr := range prs {
			if _, issue, ok := prgate.ParseWorkerBranch(pr.HeadRef); !ok || issue != n {
				continue
			}
			if !slices.Contains(pr.Labels, labels.NeedsHuman) {
				continue
			}
			if err := fx.RemoveLabel(ctx, pr.Number, labels.NeedsHuman); err != nil {
				return "", fmt.Errorf("released #%d but removing %s from PR #%d failed: %w", n, labels.NeedsHuman, pr.Number, err)
			}
			cleared = append(cleared, pr.Number)
		}
		if wake != nil && !dry {
			wake("ui-hold", "triage")
		}
		prefix, suffix := "released", ""
		if dry {
			prefix = "dry-run: would release"
		}
		for _, p := range cleared {
			suffix += fmt.Sprintf(" (and PR #%d)", p)
		}
		return fmt.Sprintf("%s #%d%s", prefix, n, suffix), nil
	}
}
