# Plan for #544

## Implementation

### Steps
1. `internal/redact/redact.go` (const block at ~line 18): add a comment directly above `const (` starting with the names, e.g. `// DefaultMaxBytes and DefaultHeadBytes are the default total and head byte caps of a Redactor (1 MiB and 32 KiB); defaultFindings is the default cap on stored findings.` A block comment documents every name in it. No code change.
2. `internal/redact/gitleaks.go` (~lines 34-40): the existing `// Gitleaks returns a Scanner ...` comment is detached from `func Gitleaks` by the `gitleaksWaitDelay` comment and const between them. Move the `gitleaksWaitDelay` comment and const (`const gitleaksWaitDelay = time.Second`) above the Gitleaks comment (after `type gitleaks struct{...}`), so the Gitleaks doc comment sits directly above `func Gitleaks(o GitleaksOptions) Scanner`. Text unchanged; keep a blank line between the const and the doc comment. No behaviour change.
3. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
- No new tests: comments only. Run `make lint test` (existing `internal/redact` tests must still pass).
- Check: `go doc ./internal/redact Gitleaks` and `go doc ./internal/redact DefaultMaxBytes` show the comments.
- Failure case: if the docs scanner still reports either finding, the comment is not directly adjacent to the declaration.

### Risk
Low. Comment-only and a const reorder in an unexported-const position; no protected paths, interfaces, migrations or concurrency touched. The redact package is security-related, so confirm the diff changes no code semantics.

### Size
S. Files: `internal/redact/redact.go`, `internal/redact/gitleaks.go`.
