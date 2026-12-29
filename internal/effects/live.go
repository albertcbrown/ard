package effects

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
)

// Live performs effects for real.
type Live struct {
	w   github.Writer
	g   *gitx.Git
	log *slog.Logger

	operatorToken func(ctx context.Context) (string, error)
	ghCfg         github.Config // base URL and transport for operator-token calls
}

var _ Effects = (*Live)(nil)

// NewLive wraps a writer and git runner. A nil log uses slog.Default().
func NewLive(w github.Writer, g *gitx.Git, log *slog.Logger) *Live {
	if log == nil {
		log = slog.Default()
	}
	return &Live{w: w, g: g, log: log}
}

// WithOperator sets how SetRepoVariable gets the operator's token and the
// client settings (base URL) it uses. It returns l.
func (l *Live) WithOperator(tok func(ctx context.Context) (string, error), cfg github.Config) *Live {
	l.operatorToken, l.ghCfg = tok, cfg
	return l
}

// DryRun reports false: Live performs effects for real.
func (l *Live) DryRun() bool { return false }

// done logs one effect record and wraps err with the op and target.
func (l *Live) done(ctx context.Context, op string, n int, err error, attrs ...any) error {
	a := append([]any{"op", op, "dry_run", false}, attrs...)
	if n != 0 {
		a = append(a, "target", n)
	}
	if err != nil {
		l.log.WarnContext(ctx, "effect", append(a, "error", err.Error())...)
		if n != 0 {
			return fmt.Errorf("effects: %s #%d: %w", op, n, err)
		}
		return fmt.Errorf("effects: %s: %w", op, err)
	}
	l.log.InfoContext(ctx, "effect", a...)
	return nil
}

// bad rejects synthetic or zero targets before anything is sent.
func bad(op string, n int) error {
	if n <= 0 {
		return fmt.Errorf("effects: %s #%d: %w", op, n, ErrSyntheticTarget)
	}
	return nil
}

// CreateIssue creates an issue through the wrapped writer and logs the effect
// with the new issue number.
func (l *Live) CreateIssue(ctx context.Context, in github.NewIssue) (github.Issue, error) {
	is, err := l.w.CreateIssue(ctx, in)
	return is, l.done(ctx, "CreateIssue", is.Number, err, "title_len", len(in.Title), "body_len", len(in.Body), "labels", in.Labels)
}

// UpdateIssue applies u to issue n after rejecting a zero or synthetic number (ErrSyntheticTarget), then logs the effect.
func (l *Live) UpdateIssue(ctx context.Context, n int, u github.IssueUpdate) error {
	if err := bad("UpdateIssue", n); err != nil {
		return err
	}
	return l.done(ctx, "UpdateIssue", n, l.w.UpdateIssue(ctx, n, u),
		"body_set", u.Body != nil, "state", ptrStr(u.State), "reason", ptrStr(u.StateReason))
}

// UpdateIssueBody replaces the body of issue n with body; it calls UpdateIssue, so it gets the same target check and logging.
func (l *Live) UpdateIssueBody(ctx context.Context, n int, body string) error {
	return l.UpdateIssue(ctx, n, github.IssueUpdate{Body: &body})
}

// PinIssue pins issue n through the GitHub writer and logs the effect.
// It rejects an invalid issue number before any call.
func (l *Live) PinIssue(ctx context.Context, n int) error {
	if err := bad("PinIssue", n); err != nil {
		return err
	}
	return l.done(ctx, "PinIssue", n, l.w.PinIssue(ctx, n))
}

// DeleteBlockedBy removes the link that makes n blocked by blocker through the
// GitHub writer and logs the effect. An invalid number is rejected before any call.
func (l *Live) DeleteBlockedBy(ctx context.Context, n, blocker int) error {
	if err := bad("DeleteBlockedBy", n); err != nil {
		return err
	}
	if err := bad("DeleteBlockedBy", blocker); err != nil {
		return err
	}
	return l.done(ctx, "DeleteBlockedBy", n, l.w.DeleteBlockedBy(ctx, n, blocker), "blocker", blocker)
}

// AddBlockedBy marks issue n as blocked by blocker through the GitHub writer
// and logs the effect. An invalid number is rejected before any call.
func (l *Live) AddBlockedBy(ctx context.Context, n, blocker int) error {
	if err := bad("AddBlockedBy", n); err != nil {
		return err
	}
	if err := bad("AddBlockedBy", blocker); err != nil {
		return err
	}
	return l.done(ctx, "AddBlockedBy", n, l.w.AddBlockedBy(ctx, n, blocker), "blocker", blocker)
}

// AddLabels adds labels to issue or PR n through the wrapped writer and logs the effect.
// An invalid n is rejected before any call is made.
func (l *Live) AddLabels(ctx context.Context, n int, labels ...string) error {
	if err := bad("AddLabels", n); err != nil {
		return err
	}
	return l.done(ctx, "AddLabels", n, l.w.AddLabels(ctx, n, labels...), "labels", labels)
}

// RemoveLabel removes label from issue n through the GitHub writer and logs
// the effect. It rejects an invalid issue number before any call.
func (l *Live) RemoveLabel(ctx context.Context, n int, label string) error {
	if err := bad("RemoveLabel", n); err != nil {
		return err
	}
	return l.done(ctx, "RemoveLabel", n, l.w.RemoveLabel(ctx, n, label), "label", label)
}

// CreateLabel creates a repository label and logs it. A label has no issue
// target (number 0), so it skips the synthetic-target check.
func (l *Live) CreateLabel(ctx context.Context, lb github.Label) error {
	return l.done(ctx, "CreateLabel", 0, l.w.CreateLabel(ctx, lb), "label", lb.Name)
}

// UpdateLabel updates the repository label called name to match lb, and logs the outcome.
func (l *Live) UpdateLabel(ctx context.Context, name string, lb github.Label) error {
	return l.done(ctx, "UpdateLabel", 0, l.w.UpdateLabel(ctx, name, lb), "label", name)
}

// CreateComment posts a comment on issue n. It rejects a non-positive n with
// ErrSyntheticTarget before anything is sent, and logs the body length.
func (l *Live) CreateComment(ctx context.Context, n int, body string) (github.Comment, error) {
	if err := bad("CreateComment", n); err != nil {
		return github.Comment{}, err
	}
	c, err := l.w.CreateComment(ctx, n, body)
	return c, l.done(ctx, "CreateComment", n, err, "body_len", len(body))
}

// CreatePR opens a pull request through the GitHub writer and logs the effect with the new PR number.
func (l *Live) CreatePR(ctx context.Context, in github.NewPR) (github.PullRequest, error) {
	pr, err := l.w.CreatePR(ctx, in)
	return pr, l.done(ctx, "CreatePR", pr.Number, err, "head", in.Head, "base", in.Base, "draft", in.Draft, "body_len", len(in.Body))
}

// UpdatePR applies the non-nil title and body in u to pull request n, and logs the outcome.
// It rejects a non-positive n.
func (l *Live) UpdatePR(ctx context.Context, n int, u github.PRUpdate) error {
	if err := bad("UpdatePR", n); err != nil {
		return err
	}
	return l.done(ctx, "UpdatePR", n, l.w.UpdatePR(ctx, n, u), "title_set", u.Title != nil, "body_set", u.Body != nil)
}

// MarkReady marks pull request n ready for review through the GitHub writer and logs the effect.
func (l *Live) MarkReady(ctx context.Context, n int) error {
	if err := bad("MarkReady", n); err != nil {
		return err
	}
	return l.done(ctx, "MarkReady", n, l.w.MarkReady(ctx, n))
}

// CreateReview posts a review on pull request n and returns its id; it rejects an invalid number before calling GitHub.
func (l *Live) CreateReview(ctx context.Context, n int, in github.ReviewInput) (int64, error) {
	if err := bad("CreateReview", n); err != nil {
		return 0, err
	}
	id, err := l.w.CreateReview(ctx, n, in)
	return id, l.done(ctx, "CreateReview", n, err,
		"commit", in.CommitSHA, "body_len", len(in.Body), "inline", len(in.Comments))
}

// UpdateBranch asks GitHub to merge the base branch into the head of pull request n, only if the head is still expectedHeadSHA. It rejects a zero or synthetic number.
func (l *Live) UpdateBranch(ctx context.Context, n int, expectedHeadSHA string) error {
	if err := bad("UpdateBranch", n); err != nil {
		return err
	}
	return l.done(ctx, "UpdateBranch", n, l.w.UpdateBranch(ctx, n, expectedHeadSHA), "expected_head", expectedHeadSHA)
}

// MergePR merges pull request n with the given input through the GitHub writer, logs the effect and returns the merge result.
func (l *Live) MergePR(ctx context.Context, n int, in github.MergeInput) (github.MergeResult, error) {
	if err := bad("MergePR", n); err != nil {
		return github.MergeResult{}, err
	}
	r, err := l.w.MergePR(ctx, n, in)
	return r, l.done(ctx, "MergePR", n, err, "sha", in.SHA, "merge_sha", r.SHA)
}

// DeleteBranch deletes the named branch from the repository and logs the effect.
func (l *Live) DeleteBranch(ctx context.Context, branch string) error {
	return l.done(ctx, "DeleteBranch", 0, l.w.DeleteBranch(ctx, branch), "branch", branch)
}

// Commit commits what is already staged in op.Dir through the git runner.
// It returns ErrNothingToCommit, logged at info level, when nothing is staged.
func (l *Live) Commit(ctx context.Context, op CommitOp) (CommitResult, error) {
	sha, err := l.g.Commit(ctx, op)
	if err != nil {
		// An unchanged tree is a normal outcome, not a warning.
		if isNothing(err) {
			l.log.InfoContext(ctx, "effect", "op", "Commit", "dry_run", false, "dir", op.Dir, "result", "nothing to commit")
			return CommitResult{}, err
		}
		return CommitResult{}, l.done(ctx, "Commit", 0, err, "dir", op.Dir)
	}
	return CommitResult{SHA: sha}, l.done(ctx, "Commit", 0, nil, "dir", op.Dir, "sha", sha, "message_len", len(op.Message))
}

// Push pushes op.Ref to op.Remote through the git client and logs the effect,
// including whether force-with-lease was used.
func (l *Live) Push(ctx context.Context, op PushOp) error {
	return l.done(ctx, "Push", 0, l.g.Push(ctx, op), "remote", op.Remote, "ref", op.Ref, "force_with_lease", op.ForceWithLease)
}

func ptrStr[T ~string](p *T) string {
	if p == nil {
		return ""
	}
	return string(*p)
}
