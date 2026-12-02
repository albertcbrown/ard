---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three exported HTTP client methods the docs scanner reported as undocumented. Comment-only; no behaviour change.

## Changes
- internal/github/http.go: doc comments on HTTP.SearchIssues, HTTP.RequiredChecks and HTTP.UpdateBranch, each starting with the method name and checked against the code.

## Testing
gofmt -l reports nothing; go vet and go test ./internal/github pass. `make lint test` timed out in my sandbox after 2 minutes, so I did not see it finish. No new tests, since the change is comment-only.

## Open issues
- The full `make lint test` did not complete here; CI should confirm.
- I did not re-run the docs scanner.
