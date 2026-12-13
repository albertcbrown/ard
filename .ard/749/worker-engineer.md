---
role: engineer
status: done
attempt: 1
---
Shows every time ard presents to a person in a configurable display time zone (`ARD_TIMEZONE`, then `display.timezone`, then the system zone, then UTC). Storage stays UTC; the budget day, digest day, UI, GitHub comments and logs use the display zone.

## Changes
- New `internal/timefmt` package, `display.timezone` config key with validation, an `ard init` template block, and logger and serve startup wiring.
- Budget, digest, closeout, reaper, pool, limits and snapshot text use the zone. The UI formats times through it, with a guard test against `.UTC()`.
- Docs: `docs/proposal.md`, the site configuration page and the layout doc.

## Conflicts
- `docs/proposal.md`: kept this branch's Observability paragraph (display zone wording) and added main's new sentence on the `t` retry key.
- `internal/snapshot/snapshot.go`: kept main's `RequireApproval` field and this branch's `DayFrom` comment (local midnight in the display zone).

## Testing
After the merge, `go build ./...` and `go test` for `internal/snapshot`, `internal/ui` and `internal/servecmd` pass. I did not rerun the full suite or the linter in this round. No conflict markers remain.

## Open issues
None.
