---
role: engineer
status: done
attempt: 1
---
Adds a regex filter (`/`), a highlight-only search mode (`ctrl+f`, `tab` in the input switches) and `n`/`N` match jumping to the shared log viewport on view 3, the job page and the scanner page. This round fixes the docs check that failed after the earlier commit.

## Changes
- Earlier commit: filter input capture, highlight, cache key, `esc` order, hints, help, proposal, tests and goldens, as in the plan.
- docs/site/keys.md: added rows for the log-scope actions `filter`, `search`, `match_next` and `match_prev`, which the keymap registry already defined.

## Testing
The previous `make lint test` run failed in `TestRealKeysPageMatchesRegistry`: keys.md lacked rows for the four new log actions. I added them. `go test ./internal/docscheck/ ./internal/ui/` now passes. I did not rerun the full suite, because the other packages passed in the failing run.

## Open issues
None.
