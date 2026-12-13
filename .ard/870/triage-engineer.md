---
role: engineer
status: blocked
attempt: 1
---
No plan was written because the work waits on #867. It adds the Model key map field, the WithKeyMap method and the act helper in internal/ui, none of which are on main yet (internal/ui does not import internal/keymap). Once that lands, the change is small (size S to M, risk low).

## Open issues
- Waiting on #867 (key map plumbing in Model, servecmd wiring). #868 touches the same helpers, so reuse them rather than adding a second set.
- Findings for the later plan: only `jobKey` in internal/ui/jobpage.go and `scannerKey` in internal/ui/scannerpage.go have key literals; the registry already has job and scanner rows (move_down, move_up, page_down, page_up) plus the global open, quit, help and back actions. `esc` and `?` are fixed keys and may stay literal.
- internal/ui/runnow.go has no key switch: `runNowKey` is called from keys.go, so its `n` arm (action run_now on the dashboard screen) and the prompt `y`/`enter` handling belong to #867's keys.go work. internal/ui/dashboard_limits.go has no key handler: its `case` arms match API field names, not keys, and need no change.
- The footer hints in jobpage.go and scannerpage.go ("esc back  ↑/↓ file  enter view") should read the effective keys, with default output unchanged so goldens stay identical.
- #900 also edits internal/ui/jobpage.go; land one after the other.
