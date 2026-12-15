---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change applies De Morgan's law to one test condition, as the QF1001 finding asks. The new condition is logically equivalent to the old one, and nothing else changes. Approved.

## Checks
- Lint: staticcheck is installed here but fails on this toolchain with an export data version error, so its result is unavailable. I checked the transformation by hand: `!(A && B)` became `!A || !B` with `!A` written as `!=`, which is correct.
- `go vet ./internal/committer/`: printed only dependency download lines, no vet problems.
- Diff coverage: skipped. The change is a rewrite of a condition in a test that already runs.
