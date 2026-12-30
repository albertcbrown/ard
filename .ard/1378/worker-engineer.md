---
role: engineer
status: done
attempt: 1
---
Makes the starter update dialog say plainly how to apply the update, stops stray keys from cancelling it, and makes `U` work (with drift summary, hint and help) on the config screen. Adds a test that every screen binding appears in its help.

## Changes
- keymap: `starter_update` bound on `ScreenConfig`; reason text says "apply".
- ui/keys.go, view.go: the dialog gets keys and is drawn over the config screen; `esc` returns to config.
- ui/starter.go: title "Apply the starter update"; action line (`y  apply: open the ard-init PR (N files)   enter  view diff   space  replace   esc  cancel`) at top (wrapped when narrow) and as footer. Only `esc`, `n`, `q` cancel; other keys toast "press y to apply or esc to cancel". Loading/error/Existing still close on any key. After `y`: status "opening the starter update PR...", and the toast adds "Merge it to apply. Nothing changes until it's merged."
- ui/config.go: "Starter roles" section (drift summary and warnings) when there is drift, a binary older or a proposal; footer hint `U starter update` only with a starter source, drift and no older binary.
- ui/help.go: config help "Starter" section and "Read-only except U"; dashboard help says "apply" and now lists `starter_toggle`.
- Tests: starter_test.go (cancel keys, stray key, action line, confirm toast, from-config, remap on config, goldens), helpcomplete_test.go (new), keymap_test.go, keyliterals_test.go (allowlist `n`), new and regenerated goldens.
- Docs: keys.md and command-center.md.

## Testing
`go test ./internal/...` passes. Goldens regenerated with `-update`: config-help-80x24, dashboard-help-80x24/120x40 and help-remap-* changed only by the wording and new rows; new starter-dialog and config-starter goldens at 80x24 and 160x45.

## Open issues
- The snapshot's starter view has no edited-file names, so the config screen shows counts and warnings only; the edited files are named in the dialog.
- The help-completeness check matches key labels in help text (or an allowlist), so it is a loose match. It found one gap, `starter_toggle` on the dashboard, now listed. The allowlist is empty.
- `make lint` was not run; `go test` and `go vet` on the changed packages pass.
