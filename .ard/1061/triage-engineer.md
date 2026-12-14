---
role: engineer
status: done
attempt: 1
---
Fixes every reported errcheck finding in internal/setupcmd by explicitly discarding the write and close errors (`_ =` and `defer func() { _ = x.Close() }()`), matching the idiom already used elsewhere in the repo. Output text is unchanged. Size S, risk low.

## Open issues
None.
