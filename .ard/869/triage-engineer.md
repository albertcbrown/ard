---
role: engineer
status: blocked
attempt: 1
---
The plan would move the issue list handler (`issueListKey` in internal/ui/issuelist.go) and the issue detail arms in `handleKey` (internal/ui/keys.go) onto actions from the `internal/keymap` registry. It is not written yet, because the UI has no way to reach the loaded key map. Expected size is M and risk medium.

## Open issues
- The `Model` has no key map field, and nothing in internal/ui or internal/servecmd imports `internal/keymap`. Stage 3a (#867) adds the field, a `WithKeyMap` method, an `act` helper and the passing of `cfg.Keyboard` from serve. That work is only planned, not merged. This issue should wait for #867 to land on main, then be triaged again.
- The registry is in internal/keymap/keymap.go, not internal/ui/keymap.go as the issue says. The action names for this stage already exist there: the `issue_list` and `issue_detail` screens, plus the global `open`, `back`, `help`, `config`, `quit`, `needs_human`, `hold`, `retry` and `open_browser`.
- Issue detail has no registry rows for its own `help`, `config`, `quit` or `back`. The plan will use the global rows, and the `?` and `esc` keys stay fixed.
- The filter bar (`m.il.bar`) uses its own keys: `x`, space, `c`, `l`, `q`, `esc` and `enter`. No actions are registered for them. The plan should treat the bar as input mode and keep those keys fixed, unless a maintainer wants new `filter_bar` actions added to the registry.
- Siblings #867 and #868 both edit internal/ui/keys.go. #868 also edits internal/ui/issuelist_test.go. Merge conflicts are likely, so land them one at a time.
