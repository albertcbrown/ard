---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three undocumented exported methods on the live effects type, so the docs scanner no longer reports them. The comment-only change is already on the branch from an earlier run; this run confirmed it is complete.

## Changes
- internal/effects/live.go: doc comments for `Live.DryRun`, `Live.MarkReady` and `Live.MergePR`, each starting with the method name.

## Testing
Re-checked that the three comments sit directly above their declarations. `go build` and `go vet` on ./internal/effects pass. The comments change no behaviour, so I did not rerun the full test suite. The earlier run's log shows the suite passing before the controller restart cut it off.

## Open issues
None.
