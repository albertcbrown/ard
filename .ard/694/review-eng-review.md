---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/committer/merge.go"
    line: 54
    severity: low
    blocking: false
    message: |
      An error from IsAncestor is folded into ErrMergeParent, so a transient git failure looks like a malformed merge parent.
      Return the error when err != nil and only use ErrMergeParent when anc is false. No test covers the IsAncestor error path.
---
The committer merges onto a newer main when no declared path changed, and returns ErrMainMoved (an ErrConflict) otherwise. The worker turns that into a hold so the merger starts a new conflict round. The change matches the issue and is tested. Approved; the one low finding from the last round is still open and does not block.

## Checks
- `go build ./...` passed. `go test ./internal/committer ./internal/worker` passed.
- Lint: not re-run this round. Last round `make lint` failed only on a testdata file the change did not touch.
- Diff coverage: no profile measured. The tests cover the clean-advance, conflicting-advance and non-ancestor cases, and the worker hold. The IsAncestor and ChangedPaths error returns are not exercised.

## Previous findings
- internal/committer/merge.go: still present (low, non-blocking).
