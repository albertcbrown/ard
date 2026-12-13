---
role: engineer
status: done
attempt: 1
---
Moves the global, dashboard and calm key handlers in internal/ui from key-string arms to actions resolved through the internal/keymap registry. `ard serve` now passes the loaded keyboard map into the UI, so remapped keys work and old keys stop working.

## Changes
- `internal/ui/model.go`: `Model.keys`, `WithKeyMap`, `km()` (defaults when nil, built once) and `keyLabel` for footers.
- `internal/ui/keys.go`: `handleKey` resolves actions per view screen (redraw, help, config, view_*, next/prev_view, pause, slots, needs_human, hold, retry, approve, open_browser, tab and move actions, open, back, quit, confirm). Input mode still returns before any resolution; `ctrl+c` stays fixed. Prompts accept only `confirm`; `enter` and every other key cancel.
- `internal/ui/dashfocus.go`, `internal/ui/calm.go`: `dashKey` switches on actions; dashboard and calm footers and the calm card hint show the effective keys (default text unchanged).
- `internal/servecmd/ui.go`, `serve.go`: new `keys *keymap.KeyMap` parameter on `runWithUI`/`runUI`, taken from `cfg.Keyboard` (nil-safe). Test fakes updated.
- `internal/ui/keys_remap_test.go` (new): remap tests for quit, views, next_view, pause, dashboard move, open on calm, confirm/enter, search suspending the map, defaults, footers.

## Testing
Ran `go test ./internal/ui ./internal/servecmd ./internal/keymap`: all pass, goldens unchanged. `go vet` clean on the changed packages.

## Open issues
- Behaviour change per the design: `enter` no longer confirms the quit and unpause prompts. No existing test depended on it.
- Arms inside issue detail, job, scanner pages and the views 2, 3, 4, 6 handlers keep literals (siblings #868-#870). The global switch resolves keys through the current view's screen.
- `header.go` has no key handlers, so it is untouched. `helpFor` was not changed.
- No servecmd test was added for `cfg.Keyboard` reaching the model; only the signature fakes were updated.
