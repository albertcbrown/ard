package reviewer

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
)

// candidate is a PR a reviewer role may claim, with the fresh re-read of the
// PR and its issue.
type candidate struct {
	role  config.Role
	pr    github.PullRequest
	issue github.Issue
	since time.Time
	// priority is the higher of the PR's and its issue's labels.Priority.
	priority int
}

// Skip reasons, fixed text for the review.skip log line.
const (
	skipNotAppPR      = "not_app_pr"
	skipNotWorkerRef  = "not_worker_branch"
	skipBaseNotMain   = "base_not_main"
	skipIssueClosed   = "issue_closed"
	skipIssueBlocked  = "issue_blocked"
	skipWorkerRunning = "worker_running"
)

// excludedLabels are the labels that keep a PR out of a reviewer role's
// queries: its own states and the guards.
func excludedLabels(role string) []string {
	return []string{
		labels.Running(labels.StageReview, role), labels.Done(labels.StageReview, role), labels.Changes(role),
		labels.ExecutorFailed, labels.NeedsHuman, labels.Hold, labels.TestsFailed,
	}
}

// candidates finds, per reviewer role, the PRs that request it and pass every
// check. A review job of another role on the same PR does not exclude it:
// reviewers run in parallel and their commits serialise on the branch lane.
func (t *tick) candidates(ctx context.Context) ([]candidate, []error) {
	l := t.l
	running, err := l.d.Store.RunningJobs(ctx)
	if err != nil {
		return nil, []error{fmt.Errorf("review: list running jobs: %w", err)}
	}
	workerBusy := map[int]bool{}
	for _, j := range running {
		if j.Stage == "worker" {
			workerBusy[j.Issue] = true
		}
	}
	if !l.d.Mirror.Loaded() {
		return nil, nil
	}
	var out []candidate
	var errs []error
	for _, role := range t.cfg.RolesOf(config.KindReviewer) {
		hits := l.d.Mirror.Candidates(mirror.Filter{
			PR:      true,
			Has:     []string{labels.Request(labels.StageReview, role.Name)},
			Without: excludedLabels(role.Name),
		})
		for _, hit := range hits {
			c, ok, err := t.consider(ctx, role, hit.Number, workerBusy)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			if ok {
				out = append(out, c)
			}
		}
	}
	return out, errs
}

func (t *tick) skip(pr int, role, reason string) {
	t.log.Info("review.skip", "pr", pr, "role", role, "reason", reason)
	t.l.out.Skip(pr, reason)
}

// consider re-reads PR n live (the mirror may be stale; a disagreement aborts the claim) and its
// issue, then applies the rules in the package comment.
func (t *tick) consider(ctx context.Context, role config.Role, n int, workerBusy map[int]bool) (candidate, bool, error) {
	l := t.l
	pr, err := l.d.Reader.GetPR(ctx, n)
	if err != nil {
		if errors.Is(err, github.ErrNotFound) {
			return candidate{}, false, nil
		}
		return candidate{}, false, fmt.Errorf("review PR %d: re-read: %w", n, err)
	}
	if pr.State != github.StateOpen || pr.Merged || !hasLabel(pr.Labels, labels.Request(labels.StageReview, role.Name)) ||
		hasAny(pr.Labels, excludedLabels(role.Name)) {
		return candidate{}, false, nil
	}
	if !strings.EqualFold(pr.Author, t.self) {
		t.skip(n, role.Name, skipNotAppPR)
		return candidate{}, false, nil
	}
	if pr.BaseRef != "main" {
		t.skip(n, role.Name, skipBaseNotMain)
		return candidate{}, false, nil
	}
	_, issueN, ok := parseWorkerBranch(pr.HeadRef)
	if !ok {
		t.skip(n, role.Name, skipNotWorkerRef)
		return candidate{}, false, nil
	}
	is, err := l.d.Reader.GetIssue(ctx, issueN)
	if err != nil {
		if errors.Is(err, github.ErrNotFound) {
			t.skip(n, role.Name, skipIssueClosed)
			return candidate{}, false, nil
		}
		return candidate{}, false, fmt.Errorf("review PR %d: read issue %d: %w", n, issueN, err)
	}
	switch {
	case is.State != github.StateOpen || is.IsPR:
		t.skip(n, role.Name, skipIssueClosed)
		return candidate{}, false, nil
	case hasLabel(is.Labels, labels.NeedsHuman) || hasLabel(is.Labels, labels.Hold):
		t.skip(n, role.Name, skipIssueBlocked)
		return candidate{}, false, nil
	case workerBusy[issueN]:
		t.skip(n, role.Name, skipWorkerRunning)
		return candidate{}, false, nil
	}
	ok, err = t.recheck().Admitted(ctx, is)
	if err != nil || !ok {
		return candidate{}, false, err
	}
	return candidate{role: role, pr: pr, issue: is, since: is.CreatedAt,
		priority: labels.Priority(append(append([]string(nil), is.Labels...), pr.Labels...))}, true, nil
}

func hasAny(have []string, want []string) bool {
	for _, w := range want {
		if hasLabel(have, w) {
			return true
		}
	}
	return false
}

func hasLabel(have []string, want string) bool {
	for _, h := range have {
		if strings.EqualFold(h, want) {
			return true
		}
	}
	return false
}
