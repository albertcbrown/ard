---
role: engineer
status: done
attempt: 1
---
Routes the agents view (view 2), timeline (view 4) and log-tab keys through the key map, so remapped keys work and the old keys stop, with defaults unchanged.

## Changes
- internal/ui/stages.go, keys.go, logtab.go: key dispatch uses `m.act(screen, key)` for the agents, timeline and log screens; the agents footer uses `keyLabel`. The log tab scrolls on move_up/move_down only for named keys (arrows, or a remapped ctrl+p), and the comment now says so.
- internal/ui/keys_remap_test.go: remap tests for agents hold, open list, why, search, wake, reload, approve, retry, open_browser, timeline, master-detail tabs and log.

## Testing
Ran `gofmt -l`, `go vet ./internal/ui/` and `go test ./internal/ui/`; all pass. I did not run `make lint`.

## Review findings
- keys_remap_test.go:165 (blocking): fixed. Added wake/reload remap with old keys inert, approve/retry/open_browser, the open list (enter and l), a nil keymap equal to defaults, an unbound key being a no-op, timeline remapped open (space) and move_down, and a page_down remap in the log test.
- logtab.go:365: fixed. The comment says remapped named keys scroll the log too.

## Open issues
None.
