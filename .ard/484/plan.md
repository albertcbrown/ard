# Plan for #484

## Implementation

### Steps
1. New `internal/closeout/reviewpassed_test.go` (package `closeout`). Reuse `fakeCloseouts` (`leadworker_test.go`). Add a helper `reviewJob(t, id, role string, pr int, phase Phase, out Outcome, rp *ReviewPlan) state.Job` that marshals `Record{Version: recordVersion, Phase: phase, Job: Job{ID: id, Role: role, Stage: StageReview, PR: pr}, Plan: Plan{Outcome: out, Review: rp}}` into `state.Job{ID, CloseoutPlan}`, as `closeoutJob` does. Add table test `TestReviewPassed` calling `ReviewPassed(ctx, fakeCloseouts{jobs}, 7, pr, role)`. Check `ReviewPlan` field names (`CommitSHA`, `HeadMoved`) in `plan.go`.
2. Same file: `TestReviewPassedStoreError` with a small fake whose `CloseoutsOf` returns an error; expect err and ok false.
3. In `internal/closeout/comment_test.go` add `TestSanitize` (table) calling the exported `Sanitize`.
4. New `internal/closeout/commit_test.go`: `TestAdapterCommit` calling `NewCommitter(main, branches).Commit(...)` with no real git or network.

### Network inputs
None.

### Test plan
Command: `go test ./internal/closeout/` (full: `make lint test`).
- ReviewPassed: no jobs -> "", false. Done + review plan, matching role and PR, CommitSHA "abc" -> "abc", true. Newest matching job wins (older done, newer changes -> false). Other role or other PR is skipped, falling back to an older match. Phase not closed -> false. Outcome not done -> false. Review nil -> false. HeadMoved -> false. Empty CommitSHA -> false. Undecodable CloseoutPlan (`[]byte("{")`) -> error. Store error -> error.
- Sanitize: `<!-- ard:closeout` becomes `&lt;!-- ard:closeout` (no `<!--` left); `@user` gets a zero-width space after `@`; `@` at end of string, `@ ` and `a@` followed by nothing are unchanged; empty string -> empty; plain text unchanged; multibyte runes preserved. File: `comment_test.go`.
- adapter.Commit: `NewCommitter(nil, nil).Commit(ctx, "", committer.Request{})` -> `errors.Is(err, committer.ErrInvalid)`, message has "no main committer". Same with branch "worker/x" -> ErrInvalid, "no branch committer". Branch non-empty with `committer.NewBranches(committer.Config{}, nil, nil)` (zero config gives a stored config error wrapping ErrInvalid) and nil main -> error is ErrInvalid and not "no branch committer", showing the call reached Branches rather than the main committer. Confirm `newCore` really errors on a nil `Effects`/`*gitx.Git` without panicking before relying on it (`committer.go:88`); if it panics, drop this case. Routing to a real `*committer.Committer` needs a git repo and is out of scope, since `internal/committer` tests it.
- Do not use `t.Parallel` against shared state; tests are table-driven with no network.

### Risk
Low. Tests only, no behaviour change, no protected paths, no public interface change.

### Size
S (about 150 lines of tests, over 3 files). Files: `internal/closeout/reviewpassed_test.go` (new), `internal/closeout/commit_test.go` (new), `internal/closeout/comment_test.go`.
