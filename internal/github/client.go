package github

import (
	"context"
	"time"
)

// Reader is the read side of the GitHub client. Hand this (or a narrower
// interface declared at the consumer) to everything except the effect layer.
type Reader interface {
	Identity(ctx context.Context) (Identity, error) // cached after first success
	GetIssue(ctx context.Context, n int) (Issue, error)
	ListIssues(ctx context.Context, o ListIssuesOpts) ([]Issue, error)
	SearchIssues(ctx context.Context, q string, o SearchOpts) ([]Issue, error) // client prepends "repo:owner/name "
	ListComments(ctx context.Context, n int, since time.Time) ([]Comment, error)
	ListTimeline(ctx context.Context, n int) ([]TimelineEvent, error) // oldest first, all pages
	ListLabels(ctx context.Context) ([]Label, error)                  // all pages
	// BlockedBy lists the issues that block n (GitHub's native "Blocked by"
	// dependency), all pages, with number, state and state_reason.
	BlockedBy(ctx context.Context, n int) ([]IssueRef, error)
	// Blocking lists the issues n blocks, SubIssues its sub-issues and
	// ParentIssue its parent (nil when none), with state and title.
	Blocking(ctx context.Context, n int) ([]IssueRef, error)
	SubIssues(ctx context.Context, n int) ([]IssueRef, error)
	ParentIssue(ctx context.Context, n int) (*IssueRef, error)
	GetPermission(ctx context.Context, login string) (Permission, error)
	GetPR(ctx context.Context, n int) (PullRequest, error)
	ListPRs(ctx context.Context, o ListPRsOpts) ([]PullRequest, error)
	// ListPRsETag lists open pull requests (all pages) with ETag support: when
	// etag is the one a previous call returned and nothing changed, the result
	// has NotModified set and no PRs.
	ListPRsETag(ctx context.Context, etag string) (PRList, error)
	// ListIssuesDelta lists issues and pull requests of every state updated at
	// or after since, newest update first, all pages. A non-empty etag from an
	// earlier call is sent as If-None-Match; a 304 gives NotModified.
	ListIssuesDelta(ctx context.Context, since time.Time, etag string) (IssuesDelta, error)
	ListPRFiles(ctx context.Context, n int) ([]PRFile, error)
	ListReviewComments(ctx context.Context, n int) ([]ReviewComment, error)
	ListReviews(ctx context.Context, n int) ([]Review, error) // all pages, oldest first
	// RequiredChecks reads the required status checks of the rules that apply
	// to branch. See RequiredChecksResult for the "no rules API" result versus
	// an error.
	RequiredChecks(ctx context.Context, branch string) (RequiredChecksResult, error)
	ListCheckRuns(ctx context.Context, sha string) ([]CheckRun, error) // filter=latest, all pages
	// ListCommitStatuses returns the latest status per context on sha (all
	// pages). A missing permission is an error (ErrForbidden), never "none".
	ListCommitStatuses(ctx context.Context, sha string) ([]CommitStatus, error)
	// AppID resolves an App's numeric id from its slug (GET /apps/{slug}). A
	// private App resolves only for its own installations' tokens.
	AppID(ctx context.Context, slug string) (int64, error)
	// ListRulesets returns the active branch rulesets of the repository with
	// their bypass actors, all pages. Bypass actors need admin read: without
	// it the error is ErrForbidden.
	ListRulesets(ctx context.Context) ([]Ruleset, error)
	// GetMergeSettings reads the repository's allowed merge methods.
	GetMergeSettings(ctx context.Context) (MergeSettings, error)
	// GetApp reads an App's public data (GET /apps/{slug}), including the
	// permissions it requests.
	GetApp(ctx context.Context, slug string) (AppInfo, error)
	// GetVariable reads an Actions repository variable. found is false when it
	// does not exist; a missing permission is ErrForbidden.
	GetVariable(ctx context.Context, name string) (value string, found bool, err error)
}

// Writer is the write side. Only the effect layer (#13) may hold one.
type Writer interface {
	CreateIssue(ctx context.Context, in NewIssue) (Issue, error)
	UpdateIssue(ctx context.Context, n int, u IssueUpdate) error // title, body, close with reason, reopen
	PinIssue(ctx context.Context, n int) error                   // GraphQL pinIssue
	AddBlockedBy(ctx context.Context, n, blocker int) error      // n becomes blocked by the issue blocker
	DeleteBlockedBy(ctx context.Context, n, blocker int) error   // removes the link; nil when it is absent (404)
	AddLabels(ctx context.Context, n int, labels ...string) error
	RemoveLabel(ctx context.Context, n int, label string) error // nil when the label is absent (404); ErrNotFound if the issue moved
	CreateLabel(ctx context.Context, l Label) error             // ErrConflict if it exists
	UpdateLabel(ctx context.Context, name string, l Label) error
	CreateComment(ctx context.Context, n int, body string) (Comment, error)
	CreatePR(ctx context.Context, in NewPR) (PullRequest, error)
	UpdatePR(ctx context.Context, n int, u PRUpdate) error
	MarkReady(ctx context.Context, n int) error                             // GraphQL markPullRequestReadyForReview
	CreateReview(ctx context.Context, n int, in ReviewInput) (int64, error) // returns the review id
	UpdateBranch(ctx context.Context, n int, expectedHeadSHA string) error
	MergePR(ctx context.Context, n int, in MergeInput) (MergeResult, error)
	DeleteBranch(ctx context.Context, branch string) error // nil if already gone
}

// Client is the full surface.
type Client interface {
	Reader
	Writer
}
