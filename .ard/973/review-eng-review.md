---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/mirror/stale.go"
    line: 49
    severity: low
    blocking: false
    message: |
      Staleness.LastPoll is never called outside tests and has no test (0% coverage).
      Remove it, or use it where the snapshot computes MirrorStale so both share the start-up grace.
---
The change matches plan.md: mirror change events, the stale-claim gate, the mirror dispatcher, the in-memory approvals watch, and the UI and docs updates. Tests pass and the new logic is well covered, so this is approved with one low finding.

## Checks
- Lint: `make lint` runs `go vet ./...`. Its only output is a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change did not touch.
- Tests with coverage: `go test -cover` on mirror, controller, servecmd, ui, snapshot and docscheck all pass. Coverage on the changed code is high: `tick` and `nextWait` 100%, `staleTransition` 100%, `Staleness.Check` 100%, `note` and `flush` 100%, the dispatcher 87-100%. The uncovered added code is `LastPoll` (see finding), part of `sameEdges` and the nil case in `Subscribe`.
- The tests the plan lists exist, including `TestStalePausesClaims` and `TestApprovalsReleaseFromMirror`. I did not check each plan test name against the code.
- The diff changes no `.ard/*.md` file.
