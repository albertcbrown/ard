---
role: engineer
status: done
attempt: 1
size: M
risk: low
files: [internal/operator/feed.go]
---
Stops the operator feed from logging a feed error when the only cause is its own context ending at shutdown. Real store errors with a live context still log once per op. Unit tests use a blocking store fake. Size M, risk low.

## Open issues
None.
