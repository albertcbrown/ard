---
role: engineer
status: done
attempt: 1
---
In a conflict round, close-out's write guard no longer treats paths that only main changed as worker writes. The worker result now records the merged main tip, and a path under `.ard/<n>/` whose content equals main's at that tip is skipped.

## Changes
- `internal/closeout/worker.go`, `closeout.go`: new optional `WorkerResult.MainTip`, persisted in the record, so a resumed close-out uses the same tip. No version bump.
- `internal/closeout/prepare.go`: `collect` drops a changed path equal to its content at a valid `MainTip`, or a deletion of a path absent at the tip. It never skips the role file. A read error at the tip fails closed. It logs `closeout.main_paths_skipped` (job, count). Skipped paths do not count toward the max-files limit. `allow.go` is unchanged, so real edits (including plan.md) are judged as before.
- `internal/worker/run.go`: `finish` sets `MainTip` from the controller's own fetch.
- `docs/proposal.md`: the conflict-round paragraph states what the guard compares against.
- Tests: `internal/closeout/prepare_mainpaths_test.go` (table test, read-error and many-paths cases) and `TestConflictRoundRecordsMainTip` in `internal/worker/conflict_round_test.go`.

## Testing
`make lint test` passes. The closeout table covers: main-only changes are done; a worker edit to a costs file, plan.md or another role's file is denied; a deletion of a path main changed is denied; a non-conflict job and a malformed tip are denied as before.

## Open issues
- The worker test checks that `MainTip` reaches the finish options in a conflict round. It does not run the full close-out after main edited plan.md, because the worker harness uses a fake finisher. The closeout tests cover that scenario against real git.
- The `closeout.main_paths_skipped` log is not asserted in a test.
- `go vet` prints a parse error for `internal/roles/testdata/docs/skips/src/_x.go`. That file is untouched by this change.
- Other issues also edit `docs/proposal.md`, so a merge conflict there is possible.
