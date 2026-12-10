# Plan for #668

## Implementation

### Steps
1. `internal/controller/loop.go`: add optional interface (new) `OutcomeReporter { Outcome() TickOutcome }` and types (new) `TickOutcome{Candidates, Claims int; Skips map[string]int; Err string; At time.Time}`. Optional, so existing loops still compile. Reason: the idle reason needs each claiming loop's per-tick candidates, claims and skip reasons.
2. `internal/controller/controller.go`: add `func (c *Controller) Outcomes() map[string]TickOutcome` (new), reading `Outcome()` after each tick under the existing tick-record mutex (next to `recordTickEnd`, `Ticks()`). Keep a copy; never block a tick.
3. Implement `Outcome()` on the claiming loops, recording what they already log as skips: `internal/worker/loop.go`, `internal/triage/loop.go` (candidates.go), `internal/reviewer/loop.go`, `internal/merger/loop.go` (the `tick.skip` reasons, `prgate.Reason*`). Keep a small mutex-guarded struct per loop; skip keys are fixed reason constants, not issue text.
4. New `internal/snapshot/issues.go`: bounded open-issues cache `IssueCache` (cap constant, e.g. 200; oldest-number dropped first) with `Set(issues []github.Issue, asOf time.Time)` and `View()`. Feed it from the loops' existing search results (triage/candidates.go and merger/loop.go SearchIssues calls) via a small consumer-side interface, so there is no new GitHub call. Store `ard:` labels only, and the raw title; the UI applies `Clean` when drawing. Add `AsOf` to the view.
5. New `internal/snapshot/blocking.go`: pure func `Blocking(issue IssueFacts) (BlockReason, bool)` with `BlockReason{Code, Text, Clear string}`. Codes: needs-human, not-approved (`triage.ApprovalQueue`), tests-failed, executor-failed, held, needs-approval, checks-pending, reviews-stale, reviews-pending, diff-guard. Take the labels from `internal/labels` constants; the merger reasons come from `prgate.Reason*`. Each carries the action that clears it. Also expose the last close-out comment (parse the `<!-- ard:closeout` marker from `internal/closeout/comment.go`) and a job timeline `[]TimelineEntry{Attempt, Cause, RetryOf, CostUSD}` built from `state.Job` (`Attempt`, `FailReason`, `RetryOf`, `CostUSD`). Add `StateSource` methods only if the needed read is missing (new read-only query in `internal/state/jobs.go`).
6. New `internal/snapshot/idle.go`: pure func `IdleReason(in IdleInputs) Idle` that returns the first applicable reason in the issue's order (paused with source via `controller.PauseState`, usage-limited until T or serial, budget capped from `Spend.CappedNow`, pool full/draining from `PoolView`, waiting on you with counts, waiting on GitHub, issue busy, held, config/tick errors from `TickView`, else nothing to do with next scan/triage times from `Ticks`).
7. `internal/snapshot/snapshot.go`: add `Issues`-adjacent fields `Open []OpenIssue`, `OpenAsOf`, `Idle Idle`, `NeedsYou []NeedsItem` to `Snapshot`; fill in `Take`. `NeedsYou` has approvals (`Queue`), needs-human, failed jobs, needs-approval PRs, and `executor.host_untrusted` once (dedupe by code). Add `Sources.Issues` and `Sources.Outcomes` (nil-safe).
8. `internal/servecmd/snapshot.go`: wire the cache and `Controller.Outcomes` into `Sources`.
9. `internal/ui/view.go`: render titles through `Clean`; add the blocking-reason glossary to the help block (line ~159; if the full-screen help from the sibling slice has landed, add it there). The UI reads only `Snapshot`; no `internal/github` import.
10. Docs: mention the glossary in `docs/site` only if a command-center page exists there.

### Network inputs
None.

### Test plan
Run `make lint test`.
- `internal/snapshot/blocking_test.go`: one table fixture per blocking reason (10 cases): labels or state in, code and clearing action out. Plus a no-block case, last close-out parse, and timeline order with `retry_of` and cost.
- `internal/snapshot/idle_test.go`: one fixture per idle reason (10), plus precedence (paused and budget both set gives paused).
- `internal/snapshot/issues_test.go`: the cache is bounded (insert cap+50, length is cap), the "as of" stamp, and a title with `\x1b[31m` is clean after `ui.Clean`.
- `internal/controller/outcome_test.go`: `Outcomes()` returns a loop's report; a loop without `Outcome()` is skipped; a race test with `-race`.
- Loop tests for each `Outcome()`: skip counts match the fake loop's scenario.
- `NeedsYou` dedupes `host_untrusted` to one entry.
- `internal/ui` test (or the architecture test) that `internal/ui` has no `internal/github` import; golden updates in `ui/testdata` for the help text.

### Risk
Medium. It touches the public `controller.Loop` surface (optional interface, so no break), concurrency (outcome recorded from tick goroutines, read by the UI), and several loops. No migrations if the existing state reads suffice. No protected paths: all changes are under `internal/` and `docs/`.

### Size
L. Files: `internal/controller/{loop,controller}.go`, `internal/{worker,triage,reviewer,merger}/loop.go`, new `internal/snapshot/{issues,blocking,idle}.go` and their tests, `internal/snapshot/snapshot.go`, `internal/servecmd/snapshot.go`, `internal/ui/view.go`, golden files. Probably 1,200 to 2,000 changed lines; if it goes past `diff_warn_lines`, split the loop `Outcome()` work from the derivations.
