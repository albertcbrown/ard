---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment above the exported `(*Error).Error` method in internal/tarball, so the docs scanner finding is cleared. No behaviour change.

## Changes
- internal/tarball/errors.go: doc comment starting with `Error`, describing the message format.

## Testing
The previous `make lint test` run failed only in internal/controller (`TestLockDiesWithProcess`, a process-lock test unrelated to this comment-only change). Rerunning that test alone passes, so it was flaky. internal/tarball tests passed in the failing run.

## Open issues
- `TestLockDiesWithProcess` is timing-sensitive and can fail intermittently under load; not touched here.
