---
role: engineer
status: done
attempt: 1
---
The worker diff guard now rejects added or modified files whose base name ends in `-e`, `.bak`, `.orig` or `~`, with a hold reason that names the path and the fix. Deleting such a file is still allowed.

## Changes
- internal/worker/guard.go: new `backupName` helper; `checkOne` adds a reject after the deletion early return.
- internal/worker/unit_test.go: `TestCheckBackupNames` covers rejects, deletions, nested paths, a directory named `x.bak/`, and near-misses.
- docs/proposal.md: step 5 "Guard the diff" lists the backup-file rule.

## Testing
`go test ./internal/worker/` passes; gofmt is clean. I did not run `make lint`.

## Open issues
- The worker prompt line in `.ard/workers/engineer/prompt.txt` is human-owned and was not changed. A maintainer must add it.
- A legitimate fixture named like a backup (for example `foo.orig`) will now be held, as the issue accepts.
