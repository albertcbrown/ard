---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/workers/engineer/prompt.txt"
    line: 296
    severity: low
    blocking: false
    message: |
      The change rewords the unrelated fix-round example (the "Retries webhook deliveries" report) and shortens other prompt text.
      This is not part of issue #893. It is harmless, but it is unrequested churn in a prompt file; keep such edits out of a focused change.
---
The change covers all four points of the issue: the prompt documents the format, the controller computes or verifies `sha256`, a malformed `fetched` list gets one retry with the error, and `docs/proposal.md` is updated. The tests cover the missing, matching and mismatching values and both retry outcomes. Approved.

## Checks
- Lint: `make lint` printed a parse error for `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately broken fixture that this change does not touch. The output I read was only the tail, so I did not see a clean exit. I found no problems on the changed lines.
- Tests: `go test -cover ./internal/closeout ./internal/worker ./internal/roles` passes. Coverage is 92.2% for closeout and 82.4% for worker.
- Diff coverage: I did not run a per-line profile. The new `VerifyFetched`, the `fetchRetry` paths (parse error retried once, retry failing twice, mismatch failing closed, match passing) and `IsFetchedError` each have a test.
- Fetched files: the change itself fetches none.
