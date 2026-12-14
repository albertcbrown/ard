# Plan for #945

## Implementation

### Steps
1. Add `docs/site/keys.md` (new), titled "Keys reference and remapping", in the house style of `docs/site/configuration.md`. Sections, each checked against `internal/keymap/keymap.go` before writing:
   - Where remaps live: `keyboard:` in `.ard/config.yaml` (team) and `.ard/config.local.yaml` (personal, gitignored, only `keyboard:` allowed, other top-level key is an error naming the file); precedence local, then repo, then defaults, merged per action. Source: `docs/site/configuration.md` "Keyboard", `internal/config/keyboard_test.go`.
   - Key-name syntax, from `NormalizeKey`/`ParseKeys`: a single character as written (uppercase letter is Shift+letter; `shift+h` is rejected with a hint to write `H`); named keys `enter esc tab shift+tab space backspace delete up down left right pgup pgdown home end`; `f1`-`f12` (not `f13`, `f01`); `ctrl+` and `alt+` prefixes on a base key; names are case-insensitive, single characters are not; one key or a list; duplicates dropped.
   - Keys that cannot be remapped (`fixedKeys`): `esc` (back), `ctrl+c` (force_quit), `?` (help); error text for rebinding or unbinding them. Also: `enter` on a y/N prompt always cancels (only `confirm` is remappable); search box and filter bar input is not mapped.
   - Per-screen overrides: a screen entry of a global action's name rebinds it for that screen only; a screen key that collides with a global key it does not override is an error ("hides the global action").
   - Conflict and error formats, copied verbatim from `Validate`/`newKeyMap`: `keyboard.<screen>: key "<k>" is bound to both <a> and <b>`, `keyboard.<screen>.<action>: "<k>" can't be rebound: it always means <owner>`, `... can't be unbound`, `... key "<k>" hides the global action <g>`, `keyboard.<s>.<a>: unknown action`, `keyboard.<s>: unknown screen`.
   - `ard config keys`: DOCUMENT IT. It has merged: `internal/configcmd/keys.go` (`configcmd.Keys`, added by #960) is wired in `cmd/ard/main.go:50` and `docs/site/configuration.md` already describes it. The audit and the lead's "still a stub" note are wrong; the stub text in `internal/cli/cli_test.go:39` only exercises the default nil handler. Say so in the PR. Verify the output format against `internal/configcmd/keys.go` before copying the example.
   - The full table: every scope (global, dashboard, agents, master_detail, timeline, calm, issue_list, issue_detail, job, scanner, config, log) with columns Scope | Action | Default keys | Does, in registry order (`keymap.AllScreens()`, `KeyMap.Actions`). Moved from `configuration.md`, where it already exists and matches the registry. Do not retype it by hand differently: copy that table and let the test below guard it. Note the `log` scope explanation already in configuration.md.
2. Edit `docs/site/configuration.md` "Keyboard": keep the syntax example and the key-path table row, remove the long action table and the repeated unremappable-keys paragraph, and link to `keys.md` instead. Keep `### ard config keys` text or shorten it with a link. Reason: one source of truth, no drift. Keep `docs/site/configuration.md` valid for `TestRealDocsConfigKeysMatch` (only config keys in first-column backticks of its tables; the `keyboard.<screen>.<action>` row stays as now).
3. Update `docs/proposal.md` line ~487: "the action names are listed in docs/site/configuration.md" becomes docs/site/keys.md (proposal is the source of truth; it names the old location).
4. Link `keys.md` from: `docs/site/command-center.md:5` (replace the `configuration.md#keyboard` pointer), `docs/site/configuration.md`, and `docs/site/security.md:13` (local config bullet, alongside Configuration).
5. `mkdocs.yml` nav: add `- Keys and remapping: keys.md` under "The command center" after `command-center.md` (that group's list). #952 also edits `mkdocs.yml`; rebase conflicts should be small.
6. New test `internal/docscheck/keys_test.go` (new; package `docscheck`, plus a helper `CheckKeymap(fsys fs.FS, page string, actions []keymap.Action) ([]string, error)` in new `internal/docscheck/keymap.go`, or kept in the test file if the architecture test forbids docscheck importing keymap; run `go test ./internal/arch...` or the repo's architecture test to confirm). It parses table rows `| scope | \`action\` | \`k1\`, \`k2\` | desc |` in `keys.md` and compares, for every screen in `keymap.AllScreens()` and every action from `keymap.NewKeyMap(nil)` then `.Actions(screen)`, scope, name, keys and description. Reports each missing, extra or differing row. Hand-written page plus a failing test was the issue's fallback; a generator is larger and no existing `go generate` precedent was found.
7. Run `make lint test`; if `mkdocs` is available locally run `mkdocs build --strict`, else note it was not run.

### Network inputs
None.

### Test plan
- `TestRealKeysPageMatchesRegistry` (`internal/docscheck/keys_test.go`): real `docs/site/keys.md` against the registry; expects no problems.
- `TestCheckKeymapFixtures` (same file): a fixture page missing an action, with a wrong key, an extra row and a wrong scope each yield one problem naming the row; a matching fixture yields none.
- Existing `TestRealDocsCommandsExist` and `TestRealDocsConfigKeysMatch` must still pass after the configuration.md edit (commands in keys.md such as `ard config keys` are checked against the CLI).
- Command: `make test` (or `go test ./internal/docscheck/...`), then `make lint`.
- Edge cases: keys containing pipes or backticks (none today; parser should split on the `` `, ` `` separator, not on commas inside backticks, `,` is not a default key); `+`, `=`, `[`, `]` in a table cell.

### Risk
Low. Docs plus one test; no runtime code. Not a protected path as far as the plan can see (`mkdocs.yml` and `docs/` are not under `.ard/` or `.github/`; the worker should check `merge.protected_paths` in `.ard/config.yaml`). `docs/proposal.md` is a design document: edit only the one pointer. Medium-low chance of a merge conflict with #952 in `mkdocs.yml`.

### Size
M. Files: `docs/site/keys.md` (new), `docs/site/configuration.md`, `docs/site/command-center.md`, `docs/site/security.md`, `docs/proposal.md`, `mkdocs.yml`, `internal/docscheck/keymap.go` (new, optional), `internal/docscheck/keys_test.go` (new).
