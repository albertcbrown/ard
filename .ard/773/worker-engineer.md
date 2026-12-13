---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a dedicated footer for the Calm view (view 5), listing only the keys that work there, instead of the shared help.

## Changes
- `internal/ui/help.go`: `helpFor(5)` returns a new `calmHelp()` (Move, Look, Change the issue, Run, Other); selection-dependent keys are marked.
- `internal/ui/calm.go`, `view.go`: `calmFooter()` used for view 5; toast, status and confirm prompts still override it.
- `internal/ui/help_test.go`: calm help groups, key-consistency, selection, footer width and override tests, and golden tests for the calm help.
- Goldens under `internal/ui/testdata/` and `docs/proposal.md` updated.

## Testing
`go test ./internal/ui` passes after the merge.

## Conflicts
- `internal/ui/help_test.go`: both sides added tests (calm tests here, job page help tests from main) at the same places; kept both sets and removed all markers.

## Open issues
None.
