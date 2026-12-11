---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages.go"
    line: 97
    severity: low
    message: |
      Queued `triage` cards are still placed in Work by queuedStageOf, so they now show `triage:lead` there.
      This matches the issue's "keep the prefix when it differs", but the card arguably belongs in Intake. That placement was already there; no action needed here.
---
The change drops the stage prefix when it matches the column and keeps it otherwise, as the issue asks. The queued-card class values ("review", "worker", "triage", "scanner") match the snapshot, and the table test and goldens cover the rule.

## Checks
- Tests: `go test ./internal/ui` passes.
- Lint: not run; I did not look for a repository lint entry point.
- Diff coverage: not measured. `cardRole` and `queuedStageOf` are both exercised by `TestCardRole` and `TestBuildStagesRolePrefix`.
