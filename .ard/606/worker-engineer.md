---
role: engineer
status: done
attempt: 1
---
Keeps git's scrubbed rejection reason in failed-push errors and classifies GitHub's server-side pack, unpack and ref-lock failures as transient, so close-out retries them instead of failing the job.

## Changes
- `internal/gitx/write.go`: `Push` scrubs stdout with the push secrets and appends `(git said: ...)` (new `pushReason`, capped at 1 KiB) to every failure; typed errors still match with `errors.Is`. New `pushTransientMarkers` (unable to write file, unable to rename temporary, remote unpack failed, unpacker error, failed to update ref, cannot lock ref), checked in `classifyPush` after stale, non-fast-forward and protected. Fetch's marker list is unchanged.
- `internal/gitx/gitx_test.go`: new `TestClassifyPush` cases, `TestPushReason`, a scrub test.
- `docs/proposal.md`: "Retries are explicit" names server-side push failures as a transient cause.

## Testing
Ran `go test` for internal/gitx, internal/committer and internal/closeout: all pass. gofmt clean. `make lint` was not run.

## Open issues
- No end-to-end test with a local bare repo and a rejecting pre-receive hook; the scrub test covers `scrub` plus `pushReason`, not `Push` itself.
- No new committer lane test; the existing transient path was not changed. `docs/layout.md` and `CLAUDE.md` were not checked for matching text.
