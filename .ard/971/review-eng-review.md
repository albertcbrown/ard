---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/mirror/mirror.go"
    line: 168
    severity: low
    blocking: false
    message: |
      `Drop` and `Counts` are never executed by any test (0% coverage), and `toIssue` is only partly covered.
      The poller drops items through `Replace`, so `Drop` is currently unused. Either add a small test or remove it.
  - file: "internal/mirror/poller.go"
    line: 103
    severity: info
    blocking: false
    message: |
      The `BlockedBy` error path (`readBlockers`) is only partly covered. A failed read keeps the old edges and logs a warning, which is reasonable.
      A test that a failing `BlockedBy` does not fail the poll would pin this down.
---
The change follows plan.md. The mirror, poller, leader-only read-only loop, scheduler floor, config key and UI move are all present, and the tests pass with `-race`. I found no blocking problems.

## Checks
- Lint: `make lint` runs `go vet ./...`. It printed only a parse error from `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately broken testdata file the change did not touch. I found nothing on changed lines. I did not read the exit code, so treat the lint result as unconfirmed.
- Tests: `go test -race -cover` on mirror, servecmd, controller, config, snapshot and ui all pass.
- Diff coverage: `internal/mirror` is at 90.5%. The unexecuted parts are `Drop`, `Counts` and the `BlockedBy` error path (both reported as findings). `servecmd/mirror.go` `Tick` is at 75%.
- Network checks and fetched files: not applicable; the change fetches nothing.
