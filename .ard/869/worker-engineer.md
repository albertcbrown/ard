---
role: engineer
status: done
attempt: 1
---
Moves the issue list and issue detail key handlers onto actions resolved from the key map, so remapped keys work on both screens and the old keys stop working. Input mode, the filter bar and the y/N prompt keys stay fixed.

## Changes
- internal/ui/keys.go: the issue-detail block of `handleKey` switches on `m.act(keymap.ScreenIssueDetail, key)` (needs_human, hold, retry, back, open_browser, next/prev_blocked, move, page, open, help, config, quit).
- internal/ui/issuelist.go: `issueListKey` final switch uses `m.act(keymap.ScreenIssueList, key)`; the search-typing and filter-bar blocks are unchanged.
- internal/ui/keys_remap_test.go: remap tests for issue list sort/search (including input mode suspending the map), move and filters, the closed-issue toast, issue detail keys with enter cancelling a prompt, and `open` remapped away making enter inert.

## Testing
`go test ./internal/ui/... ./internal/keymap/...` passes, goldens unchanged. gofmt is clean on internal/ui. The full `go test ./...` and `make lint` timed out here and were not completed.

## Open issues
- The footers still show literal keys; that belongs to the help and footer follow-ups.
- The plan's separate `keyScreen()` helper was not needed, so it was not added.
