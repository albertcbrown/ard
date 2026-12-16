---
role: engineer
status: done
attempt: 1
---
Replaces the raw invisible Unicode characters (U+200B and U+202E) in one test literal with Go escape sequences, which clears the staticcheck ST1018 finding. The runtime string values are unchanged.

## Changes
- internal/committer/code_test.go line 56: title `a​b`, body `c‮d\x07e`.

## Testing
Ran `go test ./internal/committer/`; it passes. I did not run `make lint`. The diff is one line.

## Open issues
None.
