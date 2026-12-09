---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comments in internal/redact so the docs scanner's two findings are resolved. Comments only; no behaviour change.

## Changes
- internal/redact/redact.go: doc comment on the DefaultMaxBytes/DefaultHeadBytes const block.
- internal/redact/gitleaks.go: moved the gitleaksWaitDelay comment and const above the Gitleaks doc comment, so that comment sits directly above func Gitleaks.

## Testing
Ran gofmt -l (clean) and go test ./internal/redact (pass). Did not run the full make lint test. No new tests, as the change is comments and a const reorder.

## Open issues
None.
