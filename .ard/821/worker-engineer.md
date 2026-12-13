---
role: engineer
status: done
attempt: 1
---
Adds unit tests for three exported methods in internal/state that no test called: Tokens.Counted, Store.CloseoutsOf and Store.ScannerJobs. No production code changes.

## Changes
- internal/state/usage_test.go: TestTokensCounted (sum of input, output and cache write; cache read excluded; zero value).
- internal/state/store_test.go: TestCloseoutsOf (matches by issue and stage, only jobs with a close-out plan, oldest first, empty result, cancelled context error) and TestScannerJobs (role and stage filter, newest first, limit, unknown role).

## Testing
Ran `go vet` and `go test ./internal/state/`: pass. `make lint test` did not finish within the tool's 2 minute limit, so it was not run to completion. Test jobs are completed after creation because the store allows only one running job per stage, role and issue.

## Open issues
- Issue #822 covers the same package and may touch the same test files, so a trivial merge conflict is possible.
