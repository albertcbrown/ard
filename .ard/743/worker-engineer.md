---
role: engineer
status: done
attempt: 1
---
Adds page-specific help, a clearer footer, plain-words hold prompts and fixed `o`/`a`/`n` behaviour to the command center's Issues view (view 2). Other views keep the shared help.

## Changes
- `internal/ui/help.go` (new): `helpFor(view)`; view 2 gets Move, Look, Change the issue, Choose what you see and Everywhere. The shared `helpText` stays for other views.
- `internal/ui/view.go`, `stages.go`, `keys.go`, `model.go`: help rendering, view-2 footer, hold prompts drawn over the visible board, `o` on PR cards, `n` wakes the column's loop, `a` toast when no plan waits, and new hold/release toasts.
- `internal/ui/testdata/*.golden`, `*_test.go`: updated and new tests.
- `docs/proposal.md`: view-2 key map and prompt wording.

## Testing
Ran `go test ./internal/...` after the merge: all pass. Goldens regenerated with `-update` after the merge and checked.

## Conflicts
- `docs/proposal.md`: kept this branch's observability paragraph and added main's new `t` retry sentence.
- `internal/ui/view.go`: footer uses `stagesFooter()`. The old `helpText` block is dropped because it lives in `help.go`. `holdPromptLine` keeps the new wording plus a case for main's `Retry #N?` prompt.
- Follow-on edits for main's `t` retry: `helpText` and the view-2 help gain a `t` row, and `model.go` no longer rewrites the retry toast to "released".

## Open issues
None.
