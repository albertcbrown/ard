---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a table-driven TestQuoteEach covering every case in plan.md's test plan. It makes no production changes, and the test passes. Approved.

## Checks
- `make lint` (go vet plus a gofmt check): exit 0, nothing reported.
- `go test ./internal/worker -run TestQuoteEach -cover`: passes.
- Diff coverage: quoteEach has 4 statements and the test runs all of them. The inputs are nil, empty, plain, several paths, backquotes, whitespace and blank strings.
