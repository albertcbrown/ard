---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The one-line change replaces the `//nolint:errcheck` directive with an explicit `_, _ =` discard, exactly as plan.md step 1 says. The discard is correct because the first tick may legitimately error in the wantErr cases. Approved.

## Checks
- Lint: `golangci-lint run ./internal/merger/...` reports 2 issues, both on lines the change did not touch (QF1008 at loop_test.go:526 and an unused type in candidates.go). The nolint finding is gone.
- Diff coverage: skipped; the change is a test-only edit with no new logic.
