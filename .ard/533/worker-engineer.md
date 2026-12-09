---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported fake GitHub client methods that the docs scanner reported as undocumented. No behaviour change.

## Changes
- internal/github/fake/fake.go: doc comments on Fake.ListReviewComments, Fake.ListReviews and Fake.ListRulesets, checked against the method bodies.

## Testing
gofmt clean; go build and go test for ./internal/github/fake pass. Did not run the full `make lint test`.

## Open issues
None.
