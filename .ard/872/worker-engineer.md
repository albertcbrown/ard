---
role: engineer
status: done
attempt: 1
---
Adds `ard config keys`, which prints the effective key map in config syntax with each entry's source (default, repo or local) as a trailing comment, so it can be pasted back into a file. Documents every action and the local config file, and adds a test that fails when a key handler in `internal/ui` switches on a key string literal.

## Changes
- `internal/keymap/keymap.go`: `AllScreens()` and `(*KeyMap).Actions(screen)` expose the effective rows.
- `internal/config`: `KeySource` type and `Resolved.KeySource(screen, action)`; `buildKeyboard` now records the local overrides.
- `internal/configcmd/keys.go`: the `Keys` handler. Invalid map: nothing on stdout, errors returned.
- `internal/cli` and `cmd/ard/main.go`: `config keys` subcommand, `ConfigKeysOpts`, handler wiring.
- `internal/ui/keyliterals_test.go`: go/parser check of key switches and `==` comparisons, with an allowlist where each entry has a reason (search input, filter bar, ctrl+c, help display names), plus a self-test with a planted literal.
- `docs/site/configuration.md`: `ard config keys` section, the rules for fixed keys and the local file, and a table of all actions generated from the registry. `docs/proposal.md`: pointer, and action names by scope.

## Testing
`go test ./...` passes after one fix: the docs key checker read the scope cells of the new table as config keys, so the scope column is now plain text. Added tests for sources, round trip, no keyboard block, list values and quoting, invalid map, a non-keyboard key in the local file, `KeySource`, the CLI stub and help listing, and the key-literal check (passes on the tree, fails on a planted literal). I did not run the linter (`make lint`); `gofmt` and `go vet` on the changed packages are clean.

## Open issues
- Issue 948 also edits `docs/site/configuration.md`; a small merge may be needed.
- The docs table is a snapshot of the registry; a later action needs a manual doc update.
