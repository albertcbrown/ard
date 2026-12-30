---
role: engineer
status: done
attempt: 1
---
In the starter update dialog, `space` now toggles an edited file to "replace with starter". `ard init --pr --replace <path>` does the same from the CLI. A replaced file is written as the starter and its lock hash is updated. The PR still goes through the `ard-init` branch.

## Changes
- `internal/initcmd`: new `actReplace` and `ReplaceAllowed`. `plan` takes a replace set; `changed` and `withLock` handle replaced files. `prepare` rejects `config.yaml`, the context docs and non-starter paths with an error, and ignores a path that is not edited with a note. `Preview` gains `Replace` and `LeftFile.Locked`. `UpgradeDeps.Replace` is new. The PR body lists replaced files with their diffs.
- `internal/cli`: repeatable `--replace`, which errors without `--pr`.
- `internal/keymap`: dashboard action `starter_toggle`, default `space`.
- `internal/ui/starter.go`: toggle, `[replace]` row in the warning style, a "yours" row for locked files, an `Apply: N files, replacing K edited files with the starter` line, and a footer hint. `StarterConfirm` now takes the toggled paths.
- `internal/servecmd/starterupdate.go`: passes the paths through and logs the replaced count.
- Docs: `command-center.md`, `keys.md`, `operations.md`.

## Testing
`make lint test` was run. Lint was clean. After one fix all tests pass. The first full run failed in `internal/configcmd` because its fixture bound the global `open` action to `space`, which conflicts with the new dashboard default. I changed that fixture key to `E`.

Tests added:
- `initcmd` plan and lock unit tests.
- `initcmd` end-to-end tests with the GitHub fake: replace one of two edited files, the same path twice, `config.yaml` and context docs refused with nothing pushed, dry-run ledger, and a path that is not edited.
- A CLI flag test.
- A keymap test for the default and for remapping.
- A UI test covering toggle on and off, the locked row, the count line, `enter` still showing the diff, and the confirm sending the paths.
- A servecmd test that the paths reach `UpgradeDeps.Replace`.

## Open issues
- The UI test is not a golden file, because the existing UI tests assert on rendered text. It covers the marked row and the count line the same way.
- The count line is "replacing K edited files" even when K is 1, as in the issue's example.
