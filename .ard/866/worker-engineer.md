---
role: engineer
status: done
attempt: 1
---
Adds a `keyboard:` config block and an optional, never-checked-in `.ard/config.local.yaml` (keyboard only). Keys merge per action: local, then repo, then defaults. Invalid maps fail `ard serve` and `ard config check`. With no block, behaviour is unchanged.

## Changes
- `internal/keymap` (new leaf package): the stage 1 parser and resolver moved out of `internal/ui` (which nothing used yet), plus `NewKeyMapAll`, which reports every problem. Without the move, `config` importing `ui` would be an import cycle.
- `internal/config`: `keyboard.go` (parse, local loader that refuses non-keyboard keys and symlinks, merge, `ApplyLocalKeyboard`), `Resolved.Keyboard` (never nil), the `keyboard` key in `raw.go` and `keys.go`, wiring in `load.go`. Errors are `*Error` with the file and key path, and conflicts name both actions.
- `internal/configsrc` and `servecmd`: `Options.LocalDir` is the operator checkout. The local file is applied on every load, including cached ones, and never enters snapshots. `configcmd` applies it on the `--ref` path.
- Guards: `CheckCodePath` has an explicit "never checked in" reason for `.ard/config.local.yaml`, case-insensitive. `CheckPath` and `CheckInitPath` still reject it.
- `ard init`: adds the file to the target's `.gitignore` in both PR and local modes. `CheckInitPath` now allows exactly the root `.gitignore`; the lock ignores it; the PR body gets one line.
- `internal/roles/config.yaml`: commented `keyboard:` example. `.gitignore`, `docs/site/configuration.md` and `docs/proposal.md` updated.

## Testing
Passing: `go test` for keymap, config, configsrc, configcmd, servecmd, committer, worker, initcmd, roles, ui and docscheck. New tests cover the error table, merge cases, symlink refusal, configsrc (local applied, never in snapshot, invalid fails), `config check` exit code, guards and the init `.gitignore` cases. Existing init tests were updated to expect `.gitignore`. `golangci-lint` reports 19 findings in files this change does not touch; I did not check them against main. I did not run `make lint test` as a whole.

## Open issues
- `docs/layout.md` has no imports table, so it was not changed. No code in jobpre, jobexec or agentjob reads `.ard/config*`, so no exclusion was needed.
- `internal/ui/keymap.go` was deleted rather than aliased, since nothing used it.
