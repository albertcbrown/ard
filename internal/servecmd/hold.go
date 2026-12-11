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
func holdFn(fx effects.Effects, gh prLister, wake func(reason string, names ...string)) func(n int, label string, release bool) (string, error) {
	return func(n int, label string, release bool) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), approveTimeout)
		defer cancel()
		dry := fx.DryRun()
		switch label {
		case labels.Hold:
			return holdIssueOnly(ctx, fx, wake, n, release)
		case labels.ExecutorFailed:
			return retryFailed(ctx, fx, wake, n, release)
		case labels.NeedsHuman:
		default:
			return "", fmt.Errorf("unsupported hold label %q", label)
		}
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

// holdIssueOnly toggles ard:hold on the issue. No PR is touched: every stage
// reads the hold from the issue.
func holdIssueOnly(ctx context.Context, fx effects.Effects, wake func(reason string, names ...string), n int, release bool) (string, error) {
	dry := fx.DryRun()
	if !release {
		if err := fx.AddLabels(ctx, n, labels.Hold); err != nil {
			return "", fmt.Errorf("add %s to #%d: %w", labels.Hold, n, err)
		}
		if dry {
			return fmt.Sprintf("dry-run: would hold #%d", n), nil
		}
		return fmt.Sprintf("held #%d", n), nil
	}
	if err := fx.RemoveLabel(ctx, n, labels.Hold); err != nil {
		return "", fmt.Errorf("remove %s from #%d: %w", labels.Hold, n, err)
	}
	if dry {
		return fmt.Sprintf("dry-run: would release hold on #%d", n), nil
	}
	if wake != nil {
		wake("ui-hold", "triage")
	}
	return fmt.Sprintf("released hold on #%d", n), nil
}

// retryFailed clears ard:executor:failed on the issue so the next worker tick
// picks it up. It is release-only: the controller sets the label itself.
func retryFailed(ctx context.Context, fx effects.Effects, wake func(reason string, names ...string), n int, release bool) (string, error) {
	if !release {
		return "", fmt.Errorf("%s can only be removed from #%d", labels.ExecutorFailed, n)
	}
	if err := fx.RemoveLabel(ctx, n, labels.ExecutorFailed); err != nil {
		return "", fmt.Errorf("remove %s from #%d: %w", labels.ExecutorFailed, n, err)
	}
	if fx.DryRun() {
		return fmt.Sprintf("dry-run: would retry #%d", n), nil
	}
	if wake != nil {
		wake("ui-retry", "triage", "workers")
	}
	return fmt.Sprintf("retried #%d; the next worker tick picks it up", n), nil
}
