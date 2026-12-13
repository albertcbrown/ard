---
role: engineer
status: done
attempt: 1
---
Moves the agents view (view 2), timeline (view 4) and log-tab key handlers onto keymap actions, so remapped keys fire the action and the old keys no longer do. The agents footer now shows the effective keys.

## Changes
- `internal/ui/stages.go`: `stageKey` switches on the agents-screen action; `stagesFooter` builds its labels from `keyLabel` (default text unchanged).
- `internal/ui/keys.go`: view-2 `wake`, `reload` and `search`, and the view-4 handler, resolve through `act`. `esc` stays the fixed `back`.
- `internal/ui/logtab.go`: `logKeyPress` uses `raw_log`, `page_up`, `page_down`, `follow`. For `move_up`/`move_down` only named keys (arrows) scroll the log, so `j`/`k` keep moving the list as before.
- `internal/ui/keys_remap_test.go`: remap tests for agents (hold, open, move, why, search), footer, timeline, master-detail tabs and the log tab.

## Testing
`go test ./internal/ui` passes, including all existing goldens unchanged. `go vet` is clean on `internal/ui` and `internal/servecmd`. A run of `go test ./...` timed out here, so I did not complete it.

## Open issues
- `masterdetail.go` has no key arms, so it is unchanged.
- The log arrow rule (`len(key) > 1`) is the one non-literal key test, as the plan describes.
- The y/N prompt and search-input branches were already on the map and are untouched.
