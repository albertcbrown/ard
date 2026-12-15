---
role: engineer
status: done
attempt: 1
---
Rewrites three negated boolean conditions in the redact package using De Morgan's law, clearing the staticcheck QF1001 findings. Behaviour is unchanged.

## Changes
- internal/redact/rules.go: segment-length condition rewritten.
- internal/redact/truncate.go: `capReader` EOF condition rewritten.
- internal/redact/truncate_test.go: head-prefix check rewritten, keeping `i > 0` short-circuit before `hd[i-1]`.

## Testing
`go test ./internal/redact/` passes; `golangci-lint run ./internal/redact/...` reports 0 issues; gofmt clean. No new tests (pure rewrites, covered by existing ones).

## Open issues
None.
