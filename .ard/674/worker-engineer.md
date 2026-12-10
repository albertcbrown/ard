---
role: engineer
status: done
attempt: 1
---
Adds view 5, the calm "Do next" dashboard: one status sentence, the oldest block as a card, and lists of what else waits on you or on others, with ASCII fallback for non-UTF-8 terminals. This round merges main (master-detail view 3 and issue detail) into the branch.

## Changes
- `internal/ui/calm.go`, `calm_test.go`: renderer, layouts for wide, medium and narrow terminals, and tests.
- `keys.go`: `selectedIssue()` drives `a` and `o`; on view 5 `j`/`k` walk the card items and `enter`/`esc` expand and collapse. Other views keep main's `sel()` and detail behaviour.
- `model.go`, `view.go`: calm fields; `Render` dispatches view 5 to `renderCalm` and view 3 to master-detail; help text covers both.
- `testdata/`: calm goldens, and the help goldens regenerated.

## Testing
`go test ./internal/ui` passes. A full `go test ./...` timed out here while downloading modules, so I did not run it.

## Conflicts
- `keys.go`: kept both. `a`, `o` and `enter` use `selectedIssue()`, which uses main's `sel()` outside view 5; `[`/`]` kept; `move` keeps the view 5 branch before main's `rows()`.
- `model.go`: kept main's `asciiFromEnv()` and its `ascii` field; removed my duplicate field and `utf8Locale`.
- `view.go`: the view 5 branch comes before main's view 3 branch; help lines merged and shortened to fit 80 columns.
- `calm.go`: dropped colour styles that main also declares.
- Help goldens: regenerated with `-update`.

## Open issues
- The unmerged `go test ./...` and lint were not run in full.
