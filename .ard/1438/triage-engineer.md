---
role: engineer
status: done
attempt: 1
size: M
risk: low
blocked_by: [{issue: 1431, kind: overlap, why: "both add tests to internal/operator/feed_test.go"}]
---
Makes the operator feed stop reporting a context cancellation as a feed error when its own context has ended. Real store errors with a live context still log once per op. Tests use a blocking store fake. Size M, risk low.

## Open issues
- Issue 1431 also edits internal/operator/feed_test.go, so the two should not run at the same time.
