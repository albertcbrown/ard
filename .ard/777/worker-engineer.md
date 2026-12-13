---
role: engineer
status: done
attempt: 1
---
Adds `?` help to the read-only config screen, listing only the keys that page handles (Move, Other), and a footer hint in its bottom border. A table test keeps the help in step with the key handler.

## Changes
- internal/ui keys, view, help, config: `?` opens page help over the config screen; `esc` or `?` returns to it with the scroll kept; the bottom border shows `j/k scroll  esc close  r redraw  ? all keys`.
- internal/ui tests and goldens: table test of handled and inert keys, help open/return test, footer width test, new config-help-80x24 golden.
- docs/proposal.md: the command center paragraph describes the config screen keys, help and footer.

## Conflicts
- docs/proposal.md: kept main's new ard/job CPU text and re-applied this change's config screen sentence.
- internal/ui/config_test.go: kept both sides' tests (the config help tests and main's ard CPU row test).

## Testing
Ran `go test ./internal/ui/` after the merge; it passes. I did not run `make lint`.

## Open issues
None.
