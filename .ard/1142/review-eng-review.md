---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces both `first.Sub(time.Now())` calls in `TestNextAtCountsDown` with `time.Until(first)`. That is what S1024 asks for, and the behavior is the same. Approved.

## Checks
- Lint: I did not run the full golangci-lint. I grepped the repository and found no other `Sub(time.Now())` calls, so the two lines the issue lists were the only S1024 hits.
- Diff coverage: skipped. The change edits two lines in a test file and adds no logic.
