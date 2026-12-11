---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds `cardRole`, `stageLabel` and `queuedStageOf`, and uses them in both card loops. It matches plan.md and the issue. The tests and goldens are updated, and the docs sentence is correct. Approved.

## Checks
- `go test ./internal/ui`: passes.
- Lint: `make lint` not rerun. It failed in the previous round in testdata the change does not touch.
- Diff coverage: `cardRole`, `stageLabel` and `queuedStageOf` are executed by `TestCardRole` and `TestBuildStagesRolePrefix`.
- Queued class names: `pool.Class.String()` returns "review", "worker", "triage" or "scanner". They line up with the stage labels, so queued cards show the bare role in their own column.

## Previous findings
- docs/proposal.md-e: resolved (no longer in the diff)
- docs/proposal.md: resolved (the sentence reads correctly)
