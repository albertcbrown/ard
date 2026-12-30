---
role: engineer
status: done
attempt: 1
---
Makes the starter update dialog say plainly how to apply the update (`y` opens the ard-init PR; only esc, n, q cancel), adds `U` on the config screen with help, hints and a drift summary, and adds a help-completeness test.

## Changes
- Keymap: `starter_update` is also bound on the config screen.
- UI (starter.go, keys.go, view.go, config.go, help.go): apply line at top and bottom of the dialog, stray keys toast instead of cancelling, "Merge it to apply" in the result toast, dialog opens over config, config "Starter roles" section, footer hint and help row.
- Tests: dialog and config goldens at 80x24 and 160x45, starter flow tests, keymap test, help-completeness test (`helpcomplete_test.go`).
- Docs: keys.md and command-center.md, including the Dialog bullet.

## Testing
Ran `go test ./internal/ui/ ./internal/keymap/`; both pass.

## Review findings
- docs/site/command-center.md:57 (blocking): fixed: the Dialog bullet now says `y` applies, esc/n/q cancel, other keys toast.
- internal/ui/config.go:239: fixed: a live toast now takes priority over a leftover status in the config border, so `U` toasts are visible.
- internal/ui/starter.go:417 and :460 (low): not changed: the truncation at 80 columns affects only the result toast and the bottom action line. The top action line wraps and shows the cancel key, and the apply key shows in both places.

## Open issues
None.
