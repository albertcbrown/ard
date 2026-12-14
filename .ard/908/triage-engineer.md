---
role: engineer
status: done
attempt: 1
---
Adds a session-wide wrap toggle (`w`) and sideways scrolling (`←`/`→`) on top of the shared log viewport, with the wrap state kept in a new `logPrefs` on the Model and the line cache key extended. The plan has nine steps and tests with goldens for all three views. Size L, risk low to medium.

## Open issues
- The default wrap mode stays today's mixed behaviour until the owner picks one; it is a single constant so it is easy to change.
- Step 1 leaves the `w` cycle from the mixed default (first press goes to wrap on) for the worker to confirm against the indicator wording.
- Edits to `internal/ui/keys.go` and `help.go` may conflict with other open plans (#963, #959, #941).
