---
role: engineer
status: done
attempt: 1
---
Completes the operator operations page: all four pause sources, where logs go (serve.log with the UI, stderr only with --no-ui), the `+`/`-` job-slot override, the leader lock, the low-disk pause, the full `--loops` names, the daily digest and `ard labels sync`. Every claim was checked against the code.

## Changes
- docs/site/operations.md: the rewrite above. The `--loops` sentence no longer cites the command help with a code span, because the docs checker read `ard serve --help` as a flag the command does not have.

## Testing
The previous run failed in `TestRealDocsCommandsExist` (operations.md line 5: "ard serve" has no flag --help). I reworded that sentence to "The built-in command help lists fewer names". `go test ./internal/docscheck` now passes. The `go vet` line about `internal/roles/testdata/docs/skips/src/_x.go` is a deliberately broken fixture and is not from this change.

## Open issues
- The audit was right on every item. The only stale source is the `--loops` list in the CLI help and the proposal, which name fewer loops than the code accepts; the page follows the code.
- I ran only the docscheck package this round, not the full `make lint test`; the earlier full run had no other failures.
