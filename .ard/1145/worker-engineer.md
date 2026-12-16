---
role: engineer
status: done
attempt: 1
---
Replaces the raw zero-width space (U+200B) in two test string literals with the `\u200b` escape, clearing the staticcheck ST1018 findings. String values are unchanged.

## Changes
- internal/closeout/comment_test.go: "mention" case uses `\u200b`.
- internal/closeout/review_test.go: "Whole file @\u200bbob" literal uses `\u200b`.

## Testing
Ran `go test ./internal/closeout/`: passes. The diff shows only those two lines changed. Did not run `make lint`.

## Open issues
None.
