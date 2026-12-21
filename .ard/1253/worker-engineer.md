---
role: engineer
status: done
attempt: 1
---
Keeps a live summary section in the pinned status issue body between `ard:summary` markers, rewritten by a new `summary` loop only when it changed and at most every 5 minutes. It shows liveness and the stale rule, start, checkpoint, pause source, loops, scanner health, job slots and 24-hour closed counts, with no host name.

## Changes
- `internal/statussummary/`: pure `Render` and `Splice` with name sanitising, plus tests.
- `internal/servecmd/statussummary.go`: the `summary` loop (1-minute tick, claims nothing, runs while paused), registered in `serve.go`. The change check compares renders without refreshed time or closed counts, and the write re-reads the body under the body lock.
- `internal/servecmd/statussummary_test.go`: create, update, no-op, rate limit, dry run, closed counts, unknown issue, write retry, and no-op with non-zero closed counts.
- `docs/proposal.md`, `docs/site/operations.md`: describe the block, the stale rule and the change-only and rate-limit behaviour.

## Testing
Ran `go test ./internal/servecmd ./internal/statussummary`; both pass. `TestSummaryNoopWithClosedCounts` covers the reviewed bug.

## Review findings
- `internal/servecmd/statussummary.go` line 89 (blocking): fixed in the current code. `cmp` is rendered before the closed counts are filled in and is the value stored in `lastBody`, so both sides of the comparison omit closed counts. The test above confirms a later tick makes no write.
- `internal/statussummary/summary.go` line 29: not changed. The vocabulary is `pause label`, and the docs name it as the `ard:pause` label, so the code and docs agree. The plan's wording is the outlier.

## Open issues
- `make lint` reportedly fails on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change did not touch that file, and I did not run lint.
