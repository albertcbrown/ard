# Plan for #872

## Implementation

### Steps

1. `internal/keymap/keymap.go` (add): `func (k *KeyMap) Actions(screen Screen) []Action` returning the effective rows for a scope in registry order (Keys copied), and `func AllScreens() []Screen` returning a copy of `allScreens`. Reason: the command needs to read the effective map; `rows` and `allScreens` are unexported.
2. `internal/config/keyboard.go` (add): `type KeySource string` with `KeySourceDefault`, `KeySourceRepo`, `KeySourceLocal` ("default", "repo", "local"), and `func (r *Resolved) KeySource(screen keymap.Screen, action string) KeySource`. Local wins if `localKeys[screen][action]` exists, then `repoKeys`, else default. `Resolved` (`internal/config/types.go:237`) has `repoKeys` but not the local overrides: add an unexported `localKeys keyOverrides` field and set it in `buildKeyboard` (called from `load.go:44` and `ApplyLocalKeyboard`). Reason: sources must survive the merge in `mergeKeyboard`.
3. `internal/configcmd/keys.go` (new): `func Keys(ctx context.Context, e *cli.Env, o cli.ConfigKeysOpts) error`. Load like `Check` (`config.RepoRoot(e.ConfigPath)`, then `config.Load(root)`). Return the `*config.Error`s if the key map is invalid. Print to stdout a `keyboard:` block in config syntax: scopes in `keymap.AllScreens()` order, then actions, one `<action>: '<key>'` (or `['a', 'b']` for several keys) per line. Put the source in a trailing comment, `# default|repo|local`, so the output stays valid YAML to paste into a file. Quote with single quotes, doubling any `'`. Print every action, including defaults.
4. `internal/cli/app.go` and `internal/cli/cmd_config.go`: add `ConfigKeysOpts struct{}`, a `Handlers.ConfigKeys func(ctx, *Env, ConfigKeysOpts) error` field and a `keys` cobra subcommand (`cobra.NoArgs`, `notImpl(cmd.CommandPath(), "#872")` when nil) added to `cfg`. Wire `ConfigKeys: configcmd.Keys` in `cmd/ard/main.go` `handlers()`. Update any command-list expectation in `internal/cli/commands_test.go`.
5. `internal/ui/keyliterals_test.go` (new, package `ui`): parse every non-test `internal/ui/*.go` with `go/parser`. Find each `*ast.SwitchStmt` whose tag is an expression of `k.String()`, `msg.String()` or a variable named `key`/`k`, and each `case` list containing a basic string literal that `keymap.NormalizeKey` accepts, or one that equals a named key (enter, esc, space, tab, backspace, and so on). Fail with file:line. Do not flag switches over action names, such as `case "move_down":` (they are not key names). Allowlist by function plus literal with a reason for each: `issueListKey` search input (`enter`, `esc`, `backspace`), the filter bar block in `issueListKey` (`j`, `k`, `up`, `down`, `x`, `c`, `esc`, `l`, `q`, `enter`, `space`), the y/N prompt handlers (`enter` means cancel, `esc`), and `helpKey` in `help.go:125` (display names, not a handler). Reason: the issue allows only fixed input-mode and prompt keys. First run it on main, then move any other literal onto an action or add it to the allowlist with a reason. Prefer `go/parser` over `x/tools` so it stays a plain unit test.
6. `internal/ui/keyliterals_test.go` self-test: run the same checker on an in-memory source string with a planted `case "h":` in a handler and assert it reports a hit. Run it on a source that uses only actions and assert no hit.
7. `docs/site/configuration.md`: after the existing keyboard paragraph (line 46) add `ard config keys` with a sample output, and a table of every action: scope, name, default keys, description. Generate the table by running the new command and the registry (`keymap` `actionTable`), not by hand. Mention that the local file may hold only `keyboard:` and is never checked in. State that `esc`, `ctrl+c` and `?` cannot be unbound, and that `enter` on a prompt always cancels.
8. `docs/proposal.md`: at the `keyboard:` entry (line 487) and in the command center section, document `ard config keys`, the same action list (or a link to the table), `.ard/config.local.yaml`, its `keyboard:`-only rule, and that it is never checked in. Name any action that #903 or #904 add if they land first.

### Network inputs
None.

### Test plan
Test command: `make lint test` (or `go test ./internal/...`).
- `internal/configcmd/keys_test.go` `TestKeysSources`: a temp repo with `.ard/config.yaml` setting `keyboard.agents.hold: 'H'` and `.ard/config.local.yaml` setting `keyboard.global.quit: 'x'`. Expect `quit` with `# local`, `hold` with `# repo` and an untouched action with `# default`.
- `TestKeysRoundTrip`: parse the output as YAML (comments dropped), write it as a local file, load it and assert the effective map is identical.
- `TestKeysNoKeyboardBlock`: all entries are `default`.
- `TestKeysList`: a list-valued key prints as `['enter', 'l']`.
- `TestKeysInvalidMap`: a conflicting map returns `*config.Error` with the key path and prints nothing to stdout.
- `TestKeysLocalOtherTopLevelKey`: `budgets:` in the local file fails with an error naming the file.
- `internal/cli/commands_test.go`: `ard config keys` appears in help and an unwired handler gives not-implemented.
- `internal/config`: `TestKeySource` for each of the three sources and for a local override of a repo override.
- `internal/ui/keyliterals_test.go`: passes on the current tree; the planted-literal self-test fails as intended.
- Edge cases: keys that need quoting (`'`, `?`, `[`), `space`, empty `.ard/config.yaml`.

### Risk
Low. Adds a read-only subcommand, tests and docs. Public interfaces touched: `cli.Handlers` and the config `Resolved` type (additive). No protected paths (`.ard/config.yaml`, `.github/`) are changed. The arch test could go red if #903 or #904 land a key literal in `internal/ui`; whichever lands later must use actions.

### Size
M to L (about 400 to 600 changed lines, most of it the action table in the docs and tests). Files: `internal/keymap/keymap.go`, `internal/config/keyboard.go`, `internal/config/types.go`, `internal/configcmd/keys.go` (new), `internal/configcmd/keys_test.go` (new), `internal/cli/app.go`, `internal/cli/cmd_config.go`, `cmd/ard/main.go`, `internal/ui/keyliterals_test.go` (new), `docs/site/configuration.md`, `docs/proposal.md`, plus test files for config and cli.
