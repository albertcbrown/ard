---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/pool/stats.go"
    line: 125
    severity: medium
    blocking: false
    message: |
      The new per-item list for refused candidates (refusalsLocked: cands/firsts, Refusal.Items) has no test.
      Only the slot-wait path (waitingRolesLocked) is tested in TestWaitingItemsOrder. Add a case that
      triggers a limited or budget refusal and checks that Items come back in start order with Since set to the first refusal.
  - file: "internal/ui/stages.go"
    line: 360
    severity: low
    blocking: false
    message: |
      The limit reason and the default (disk) reason branches of the pending card are not exercised.
      Only slot and budget appear in TestStagesPendingCards. Add `limit` and `disk` rows to the fixture.
---
The change gives each waiting item its own card in pool order, keeps the `Waiting` and `Queued` counts, and adds the `+N more` cap and the running/pending counts in the titles. It matches the issue and its tests pass. The only gaps are tests for the refusal path and two reasons.

## Checks
- Lint: `make lint` runs `go vet ./...`, which reports one parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is an existing test fixture the change did not touch, so I ignored it. Nothing was reported on the changed files.
- Tests: `go test ./internal/pool ./internal/snapshot ./internal/ui` passes.
- Coverage: ui 93.2%, snapshot 93.1%, pool 98.3%. I did not map it to the added lines. The refusal-path items and the limit/disk card branches are untested (see findings).
