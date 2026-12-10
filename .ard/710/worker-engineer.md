---
role: engineer
status: done
attempt: 1
---
A conflict round is no longer capped as unresolved when ard commits its own close-out on top of the merge. `mergeIncludes` now searches the first-parent path from the PR head back to the round's head for the merge.

## Changes
- `internal/reviewfix/loop.go`: `mergeIncludes` takes the issue number and walks first-parent commits (capped at 64 steps) to find a merge that has the round head as ancestor and a second parent on main. Main is fetched lazily, once. If the merge is not the head, the commits after it may only touch `.ard/<issue>/`; otherwise the result is false.
- `internal/reviewfix/harness_test.go`: `stubGit` gets an optional per-rev `parentsOf` map.
- `internal/reviewfix/loop_test.go`: table cases added for a merge followed by an `.ard/<n>/`-only commit, a merge followed by a code commit, no merge, a non-main merge followed by a close-out commit, and a merge not descended from the base.

## Testing
`go vet` and `go test ./internal/reviewfix/...` pass. `make lint test` timed out in my shell at 2 minutes, so I did not run the full suite.

## Open issues
- A code commit after the merge keeps the cap, as the plan says.
- PRs already capped as needing a human must be re-queued by hand.
- No separate landing-level test was added; coverage is at the `mergeIncludes` level.
