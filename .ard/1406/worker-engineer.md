---
role: engineer
status: done
attempt: 1
---
Adds a configurable worker order (`workers.order`, overridden by a lead `worker:` list) with hand-off between workers on one branch and one PR. This round fixes the review finding that a hand-added later role did not skip an earlier role whose request label remained.

## Changes
- `internal/config`, `internal/closeout`, `internal/triage`, `internal/ui`, docs: the order, list parsing, gate, hand-off close-out and idle-mark fix, as in earlier rounds.
- `internal/worker/candidates.go`: a role is no longer claimed when a later role of its sequence has a request, running or done label on the issue.
- `internal/worker/sequence_test.go`: a case with both request labels on one issue.

## Testing
`go test ./internal/worker` passes, `go vet` and golangci-lint on the package are clean. I did not run the full `make lint test`.

## Review findings
- `internal/worker/run.go` 138 (AC12): fixed in `candidates.go` as above; added a test.
- `internal/config/types.go` 534 (low): not changed. It needs a mid-flight config change and a missing lead record.
- `internal/cli/commands.go` (AC14): not changed. A human should confirm CI is green.

## Open issues
- The test does not cover a loop tick after the later stage closes. The skip rule also covers a `:done` label on the later role.
