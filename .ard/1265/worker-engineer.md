---
role: engineer
status: done
attempt: 1
---
The command center now shows a notice when the starter `.ard/` role files are behind the built-in starters, and a remappable `starter_update` key (default `U`) opens a confirm dialog and then the `ard-init` PR. The action runs the same code as `ard init --pr`, through the effect layer, so `--dry-run` only records ledger entries.

## Changes
- `internal/initcmd`: the fetch, plan and validate steps are a shared `prepare`. New `upgrade.go` has `Plan` (preview, no writes) and `Propose` (push `ard-init`, open the PR, or return `ErrBranchExists`). `body.go` shows each edited file's diff collapsed.
- `internal/keymap`, `docs/site/keys.md`: dashboard action `starter_update`, default `U`.
- `internal/snapshot`, `internal/servecmd`, `internal/ui`: starter view data, drift watching, notice, confirm dialog, help and footer.
- `docs/proposal.md`, `docs/site/command-center.md`.

## Conflicts
- `internal/initcmd/initcmd.go`: kept the shared `prepare`. Main's detection (test command, skipped Go-only roles, marker files) now runs inside it. `prepared` carries a `prep` field for the PR body and summary. Main's detection function is renamed `prepareFiles` to avoid the name clash; `local.go`, `detect_test.go` and `upgrade.go` updated.
- `internal/initcmd/body.go`: kept main's Detected and Skipped sections and the `[]op` edited list.
- `docs/proposal.md`: kept both paragraphs, the Detection text and the command center update text.

## Testing
`go build ./...`, `go vet ./internal/initcmd` and `go test ./internal/initcmd` pass after the merge. No conflict markers remain. I did not rerun the other packages.

## Open issues
- `Plan` and `Propose` skip the permission pre-check that `ard init --pr` runs.
- The status comment is skipped when the status issue number is not yet known.
