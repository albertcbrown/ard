---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: the viewport symbols it names still exist. It adds a session-wide wrap toggle (`w`) and sideways scrolling (`←`/`→`) with a fixed prefix and wide-rune padding on all three log views, extending the line cache key. Size L, risk low to medium.

## Open issues
- The default wrap mode stays today's mixed behaviour until the owner picks one; it is a single constant. After the first `w` press the mix is not reachable again in a session.
- Edits to `internal/ui/keys.go`, `help.go` and `internal/keymap/keymap.go` may conflict with other open plans (#971, #944, #952).
