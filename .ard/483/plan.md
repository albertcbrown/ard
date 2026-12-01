# Plan for #483

## Implementation

### Steps
1. Add `internal/closeout/commit_test.go` (new, package `closeout`) with `TestNewCommitter`. Calls `NewCommitter(nil, nil)` by name, which executes its one statement. Then calls `.Commit(ctx, "", committer.Request{})` and `.Commit(ctx, "worker/engineer-x", committer.Request{})` and asserts `errors.Is(err, committer.ErrInvalid)` plus the messages "no main committer" and "no branch committer". This covers both nil branches of `adapter.Commit` in `internal/closeout/commit.go` without git. Optionally add a case where `branches` is non-nil (`committer.NewBranches` with a bad branch name such as "x") that returns `ErrInvalid`. Do this only if constructing it needs no git repo; otherwise skip it.
2. In `internal/closeout/network_test.go` add `TestNetworkRound`, a table test in the style of `TestBuildNetworkBounce`. It calls `NetworkRound(j, rs)` directly with `testRoles` and `noEngineer`-style `roles{...}`. Cases and expected (bounce, why substring):
   - off (`Network` nil) -> false, "".
   - branch set -> false, "branch".
   - PR set -> false, "pull request".
   - `Worker.Pushed` -> false, "pushed".
   - `Network.Prior` 1 -> false, "second".
   - no triage engineer role -> false, "no triage engineer".
   - bounce -> true, "".
   - Worker nil and not pushed -> true.
   Reuse the helper variables; define locals if they are scoped inside another test.
3. In `internal/closeout/review_test.go` (or `closer_test.go`) add `TestReviewChanged`. Build `state.Job` records with `json.Marshal(Record{Version: recordVersion, Phase, Job: Job{ID, Role, Stage: StageReview, PR}, Plan: Plan{Outcome, Review: &ReviewPlan{CommitSHA: ...}}})` through a small new helper, since `closeoutJob` has no PR or review fields. Use `fakeCloseouts` from `leadworker_test.go`. Cases:
   - newest closed changes with a review plan -> ("sha", true).
   - no records -> ("", false).
   - a different role or PR is skipped, and the older matching record is found.
   - matching record not closed (`PhaseCommented`) -> false.
   - outcome done -> false.
   - outcome changes with `Review` nil -> false.
   - newest matching record decides (an older changes record behind a newer done record -> false).
   - bad JSON or a wrong record version in `CloseoutPlan` -> error containing "review of issue".
   - a store whose `CloseoutsOf` errors (small new type) -> wrapped error.
   These run the 4 statements that are currently unrun (the two error returns and the early not-ok return).
4. Run `go test ./internal/closeout/ -run 'NewCommitter|NetworkRound|ReviewChanged' -v`, then `make lint test`.

### Network inputs
None.

### Test plan
- Files: `internal/closeout/commit_test.go` (new), `network_test.go`, `review_test.go`. Test names: `TestNewCommitter`, `TestNetworkRound`, `TestReviewChanged`. Cases are as in the steps above.
- Command: `make lint test`. Table-driven, no network.
- Failure cases: ErrInvalid for nil committers, decode and store errors in `ReviewChanged`.
- Check afterwards that `go test -coverpkg=./... ./internal/closeout/` shows `NewCommitter` and `ReviewChanged` fully covered.

### Risk
Low. Test-only change, no production code, no protected paths, no public interface, no migrations. The tests have no concurrency or network.

### Size
S to M (about 150 changed lines). Files: `internal/closeout/commit_test.go` (new), `internal/closeout/network_test.go`, `internal/closeout/review_test.go`.
