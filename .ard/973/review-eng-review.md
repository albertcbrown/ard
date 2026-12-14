---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/dispatch.go"
    line: 87
    severity: low
    message: |
      A waiting issue whose blockers were all removed (a legitimately empty edge set) is now also skipped by the approvals watch, the same as an unread one. It stays waiting until a person or the next edge read changes it. This is a safe failure direction and matches the fix for the earlier finding, so no action is needed beyond being aware of it.
---
The previous blocking finding is fixed: a waiting issue with no stored blocked-by edges is no longer released, and a test covers it. The rest still matches plan.md. Approved.

## Checks
- Lint: the repository's `make lint` was not run in full. `gofmt -l` on internal/servecmd, internal/controller and internal/mirror is clean.
- Tests: `go test ./internal/servecmd ./internal/controller ./internal/mirror` passes.
- Diff coverage: no per-line profile written. `TestWaitingWithoutEdgesIsUnknown` exercises the new branch.

## Previous findings
- internal/servecmd/dispatch.go (empty edges released): resolved.
- internal/controller/approvals.go (release while stale): still present as a low point. The worker kept it on purpose, since the proposal says the approvals loop keeps running during a stale pause. Not blocking.
- internal/servecmd/dispatch.go (cross-repo blocker close seen late): still present. The proposal accepts it. Not blocking.
- internal/snapshot/open.go (no start-up grace in MirrorStale): still present, low and not blocking. The import order is fixed.
