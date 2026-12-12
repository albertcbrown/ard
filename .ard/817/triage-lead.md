---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one errcheck finding: in internal/configsrc, a deferred cleanup of a temporary export directory ignores the error that the directory removal returns. The fix is one line in one file, with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: pick the idiomatic fix (for example, wrap the deferred cleanup so it discards the error explicitly, matching the line just above it) and confirm that make lint test passes.
- worker engineer: one-line code change in internal/configsrc/configsrc.go.

## Open issues
- Issues 816 and 818 are similar errcheck findings in other packages. They are independent and touch different files.
