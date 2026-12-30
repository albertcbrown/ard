---
role: engineer
status: done
attempt: 1
---
Adds the operator dock: a placeholder pane under every command center screen with zoom (`z`) and focus (`:`) keys and a `ui.operator: on|off` switch. There is no agent yet and nothing is sent.

## Changes
- `internal/keymap`: global actions `operator_zoom` (`z`) and `operator_focus` (`:`).
- `internal/config`: `ui.operator` (default `on`, other values are an error), `Resolved.OperatorPersona` (`.ard/agents/main` is a directory), `.ard/agents` added to `SourcePaths()` but not `SharedSourcePaths()`. Golden and tests updated.
- `internal/ui/operator.go` (new): dock sizing, `relayout`, focused input, paste, pane rendering, footer hint. `model.go`, `keys.go`, `view.go`, `help.go` and `config.go` wire it in: `Render` draws the screen over `m.height` (rows above the dock) and appends the pane, or draws the zoomed pane; every help page gets an Operator section; the config screen has an `operator` row.
- `internal/servecmd`: reads `ui.operator` and the persona once and calls `WithOperator` or `WithOperatorOff`.
- Existing tests that bound `z` (`keys_remap_test`, `help_remap_test`, `keyboard_test`) now use other keys; `committer` init-path test skips the agents path (ard init writes nothing there yet).
- Docs: `command-center.md`, `keys.md`, `configuration.md`, `proposal.md`.

## Testing
Ran `go vet ./...`, gofmt and `go test ./...`; all pass. New `operator_test.go` covers goldens at 80x24, 120x40, 160x40 and 80x16, dock sizes, persona hint, focus, input editing, paste, zoom on every view, collapse and resize, bars, off, footer hint, help, remap and ASCII. Config tests cover `ui.operator` and the persona check.

## Open issues
- `ui.New` alone has no dock, so existing goldens are unchanged. `ctrl+c` while focused quits at once, as elsewhere.
- Rows of a screen that call the non-method `helpLines` now use the effective key map for the config and job page help.
- The z/`:` unfocused handler sits after the starter dialog branch and before the config screen branch, as planned.
