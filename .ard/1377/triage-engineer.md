---
role: engineer
status: done
attempt: 1
---
Adds a per-file "replace with starter" toggle to the starter update dialog and a repeatable `--replace` flag on `ard init --pr`. The guard for config.yaml and the context docs sits in `internal/initcmd`, the lock hash is updated for replaced files, and docs are updated. Size L, risk medium.

## Open issues
- #1378 also changes the starter update dialog (`internal/ui/starter.go`); merge order matters to avoid conflicts.
- The space key string in bubbletea v2 must be checked by the worker before it is set as the default.
- `.ard/` is currently unprotected in `merge.protected_paths`, so the PR can touch `.ard/` content without a human approval gate; the plan changes no `.ard/` files.
