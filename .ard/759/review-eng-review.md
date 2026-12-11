---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "docs/proposal.md-e"
    severity: high
    blocking: true
    message: |
      A stray 651-line backup file `docs/proposal.md-e` (a sed -i '' leftover) is added to the PR.
      It is a copy of the docs and is not in the plan's file list. Delete it from the branch.
  - file: "docs/proposal.md"
    line: 567
    severity: low
    message: |
      The new sentence puts the prefix rule before the parenthetical "(the role of the issue's last job for waiting, blocked and done cards ...)", so that parenthetical now hangs after the rule and reads oddly. Reorder so it follows "the role on the issue now".
  - file: "internal/ui/stages.go"
    line: 98
    severity: info
    message: |
      Queued class values are the pool's "review", "worker", "triage" and "scanner" (internal/pool/class.go), so the test fixture change from "reviewer" to "review" is correct. A queued triage card sits in Work and keeps `triage:lead`, which follows the rule.
---
The prefix logic, tests and goldens match plan.md and the tests pass. The PR must not merge with the stray `docs/proposal.md-e` file, so it needs changes.

## Checks
- `go test ./internal/ui`: passes.
- `make lint`: runs `go vet ./...`, which fails on `internal/roles/testdata/docs/skips/src/_x.go` (a testdata file the change did not touch). Nothing was reported in the changed files.
- Diff coverage: not run as a profile. `cardRole`, `stageLabel` and `queuedStageOf` are executed by `TestCardRole` and `TestBuildStagesRolePrefix`. The golden tests cover the running and queued paths.
