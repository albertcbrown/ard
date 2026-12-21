---
role: engineer
status: done
attempt: 1
---
The command center now shows a notice when the starter `.ard/` role files are behind the built-in starters, and a remappable `starter_update` key (default `U`) opens a confirm dialog and then the `ard-init` PR. The action runs the same code as `ard init --pr`, through the effect layer, so `--dry-run` only records ledger entries.

## Changes
- `internal/initcmd`: `run`'s fetch, plan and validate steps are now a shared `prepare`. New `upgrade.go` has `Plan` (a preview, no writes) and `Propose` (push `ard-init`, open the PR). When `ard-init` exists, `Propose` pushes nothing and returns `ErrBranchExists` with the open PR number and link, or the "no open PR" message. `body.go` shows each edited file's diff collapsed in `<details>`.
- `internal/keymap`, `docs/site/keys.md`: new dashboard action `starter_update`, default `U`.
- `internal/snapshot`: `StarterView` and `Snapshot.Starter`, plain data.
- `internal/servecmd`: `driftWatch.View` and `markProposed`. `proposed` clears when a new snapshot has no drift, and the status comment is claimed once per drift set. New `starterSource` logs `starter.update_proposed` and posts one status-issue comment. It is wired through `uiSources`, so `runUI`'s signature is unchanged.
- `internal/ui/starter.go` and its wiring in `model.go`, `keys.go`, `view.go`, `dashfocus.go` and `help.go`: the notice (warnings in the warning style, `binary older` with no action, `update proposed in PR #n`), the confirm dialog with a starter-diff view, a double-run guard, and the key in help and the footer. Help goldens were regenerated.
- `docs/proposal.md` (`ard init` drift paragraph, key list) and `docs/site/command-center.md`.

## Testing
`make lint test` passes. `go vet` prints a gofmt parse error for `internal/roles/testdata/docs/skips/src/_x.go`; I did not touch that file. New tests:
- `initcmd/upgrade_test.go`: preview, PR opened, edited file never overwritten, existing branch with and without a PR, dry-run ledger.
- `keymap`: default and remap.
- `ui/starter_test.go`: notice variants, confirm flow, cancel, existing branch, no drift, busy, remap in notice and footer.
- `servecmd/starterupdate_test.go`: end to end on a file remote with the fake GitHub, dry-run, existing branch, and `proposed` clearing.
The existing initcmd tests pass unchanged after the refactor, and the no-key-literals test is green.

## Open issues
- `Plan` and `Propose` skip the permission pre-check that `ard init --pr` runs; a failure shows up as the push or PR error.
- The status comment is skipped when the status issue number is not yet known.
