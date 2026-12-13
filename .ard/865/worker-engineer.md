---
role: engineer
status: done
attempt: 1
---
Adds the stage-1 key map foundation in `internal/ui`: an action registry with defaults equal to today's keys, key-name parsing and validation, a resolver and conflict detection. No handler, config or golden changes.

## Changes
- `internal/ui/keymap.go` (new): `Screen` constants, `Action` and `actionTable` (name, scope, default keys, description); `NormalizeKey` and `ParseKeys` (string or list, uppercase = Shift, `shift+h` rejected with a hint, names case-insensitive, `" "` becomes `space`); `NewKeyMap`, `Resolve` (screen, then global), `Keys` and `Validate` (same key twice in a scope, screen key hiding a global action, `esc`/`ctrl+c`/`?` rebound or unbound).
- `internal/ui/keymap_test.go` (new): table tests for every key-table row, case rules, rejects, string vs list, lookup order, each conflict kind, can't-unbind keys, registry sanity and a handler spot-check.

## Testing
`go vet ./internal/ui` and `go test ./internal/ui` pass. `git status` shows only the two new files, so no goldens changed. I did not run `make lint`.

## Open issues
- Context-dependent arms share action names. Global: `hold`, `needs_human`, `retry`, `approve`, `open_browser`, `open`. Per screen: `move_down`/`move_up`, `page_*`, `move_left`/`move_right`. On the issue page, `j`/`k` are `next_blocked`/`prev_blocked` and the arrows are `move_down`/`move_up`.
- On timeline and calm, enter is the global `open`. It currently toggles "why" or the calm panel, so stage 3 must map `open` to that.
- Not registered as rows: the issue-list filter bar keys, search text input and the y/N prompt's enter = cancel. These are modal input modes. The filter bar's own keys (`x`, `c`, `space`) could become actions later.
- A screen may override a global action's name to rebind it for that screen only. The global key stops resolving on that screen.
- `NewKeyMap` returns the first conflict. `Validate()` returns all of them.
