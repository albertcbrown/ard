---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three exported HTTP client methods the docs scanner reported as undocumented. Comments only; no behaviour change.

## Changes
- internal/github/http.go: doc comments for HTTP.ListPRs, HTTP.ListReviewComments and HTTP.ListReviews, each starting with the method name and placed directly above the declaration.

## Testing
gofmt reports nothing; go build, go vet and go test for ./internal/github pass. The full `make lint test` timed out in this environment (2 minute limit), so it was not run to completion.

## Open issues
- The plan's wording "oldest first" for ListReviews was left out, because the code does not sort and I could not confirm the ordering. The ListPRs comment says Head is prefixed with the owner, which matches the code.
