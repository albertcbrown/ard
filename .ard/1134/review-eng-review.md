---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces `c.env.live()` with the promoted `c.live()` in two tests, exactly as plan.md describes. Behaviour is unchanged. Approved.

## Checks
- Lint: `make lint` shows no QF1008 or other findings on protected_test.go or transient_test.go.
- Tests: `go vet ./internal/committer/` is clean, and the two affected tests (`TestProtectedBranchLaneNoRetry`, `TestTransientCodeLane`) pass.
- Diff coverage: skipped. The change only renames a selector in test code.
