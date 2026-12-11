---
role: engineer
status: done
attempt: 1
---
Adds four filters (`ard`, `workable`, `open`, `all`) and `/` search to the stage board (view 2), with shared `labels.HasArd` and `labels.Workable` helpers, so the board can show only what matters. This round merges main into the branch and resolves the conflicts.

## Changes
- `internal/labels`, `internal/snapshot`: `HasArd`, `Workable`, and `Snapshot.RequireApproval`.
- `internal/ui`: filter and search state, `stagesfilter.go`, key handling (search mode swallows all keys), header and help text.
- `docs/proposal.md`: view 2 filter and search text, now in the view 2 bullet.
- Goldens: regenerated, plus workable and search goldens.

## Conflicts
- `docs/proposal.md`: kept main's Observability bullet (it adds enter/esc/w on cards); moved the filter and search text into the view 2 bullet, renamed Pods to Issues.
- `internal/ui/stages.go`: kept both `reselect` (filter) and main's `selectCardIssue`; the latter now uses `m.stageCols()`.
- `internal/ui/testdata/*.golden` (9 files): took main's versions, then regenerated with `-update` and reviewed.

## Testing
`go test ./internal/ui ./internal/labels ./internal/snapshot` passes. After the merge I changed tests for main's rename to `[2 Issues`, gave two fixture issues in `TestStagesEscBlockedJump` an `ard:pending` label (the default filter hides unlabelled ones), and shortened the help section so the glossary still fits. `make lint` reports only the existing `internal/roles/testdata/docs/skips/src/_x.go` parse error.

## Open issues
None.
