---
role: engineer
status: done
attempt: 1
---
Adds a `w` line-wrap toggle and `←`/`→` sideways scrolling to the three log views (view 3 Log tab, job page file view, scanner page run log), as the plan describes. The wrap state lives in a session-wide `logPrefs` on the Model, and the indicator now shows `Wrap:`.

## Changes
- `internal/ui/logview.go`: `logPrefs`/`wrapMode` (mixed default, on, off; `defaultWrap` is the one-line default), `hoff` on the viewport, `cutPad` (cuts cleaned text by cells, pads a wide rune split at either edge), shared key handling and plain-line wrap/cut helpers, and `indicator` taking the prefs (`Wrap:Mixed` / `Wrap:On` / `Wrap:Off`).
- `internal/ui/logtab.go`, `jobpage.go`, `scannerpage.go`: wrap-aware rendering (the line cache keys gain wrap and the offset; the time/label head stays fixed), `w`, left and right handled, `renderLogItems` takes the prefs and offset.
- `internal/keymap/keymap.go`: `wrap`, `scroll_left`, `scroll_right` in the log scope.
- `internal/ui/help.go`, `docs/proposal.md`: document the new keys.
- Tests: new `wrap_test.go` (cutPad, toggle cycle, indicator, cache key, resize reflow, shared state, sideways scroll on all three views, edge cases, six new goldens); existing goldens regenerated and `help_test.go` no longer lists `w` as inert on the job page.

## Testing
Ran `go test ./internal/ui ./internal/keymap ./internal/docscheck -count=1`: all pass. `go vet` on the changed packages is clean. I did not complete a full `go test ./...` (it timed out here).

## Open issues
- The default indicator reads `Wrap:Mixed`, not `Wrap:Off`, so every existing golden that shows the marker row changed in that one word only; frame bodies are unchanged.
- At offset 0 a cut line keeps its `…` ellipsis; once scrolled sideways the cut has no ellipsis.
- `←`/`→` on the Log tab now scroll sideways, so they no longer fall through to other handlers there.
- Footers were not changed (they are golden-tested and tight); the new keys are in the help screens.
- Job page: the prompt header of a live log is wrapped or cut as plain lines, not through the log cache.
