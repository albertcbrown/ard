---
role: engineer
status: done
attempt: 1
---
Adds the operator dock: a placeholder pane under every command center screen, with `z` zoom and `:` focus keys and a `ui.operator on|off` switch. This round fixes the quit prompt when the zoomed pane covers the config screen.

## Changes
- `internal/keymap`: `operator_zoom` and `operator_focus` actions.
- `internal/config`: `ui.operator` key, `Resolved.OperatorPersona`, `.ard/agents` in `SourcePaths()` and not in the shared paths.
- `internal/ui`: dock layout, focused input, zoom, paste, footer hint, help section and config row. The old `z` bindings in the remap tests moved to other keys.
- `internal/servecmd`: reads both values at start and calls `WithOperator`.
- Docs: `command-center.md`, `keys.md`, `configuration.md`, `proposal.md`.
- Review fix in `internal/ui/keys.go`: a pending quit prompt is now answered before the config screen's keys.

## Testing
Ran `go test ./internal/ui`, which passes, and `gofmt -l`, which is clean. I did not rerun `make lint test` this round. Added `TestOperatorQuitPromptOverConfigScreen`. It zooms over the config screen, presses `q`, and then checks that `y` quits and that `esc` cancels without touching the config screen or the zoom.

## Review findings
- `internal/ui/operator.go:147` (blocking): fixed. `handleKey` now handles the quit prompt, where `y` quits and any other key cancels, before the config branch. Test added.
- `internal/ui/help.go:131`: not changed. The plan puts the section directly under the intro. A human should check small terminals.
- `internal/ui/operator.go:243`: not changed. The hint text is what the issue asks for, and `ard init` support is issue 1395.
- `internal/ui/operator_test.go` (AC15): only the `internal/ui` package tests were run this round. CI should run the full `make lint test`.

## Open issues
- The full `make lint test` was not run this round.
