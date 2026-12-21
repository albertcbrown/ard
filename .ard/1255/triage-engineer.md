---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: `ard init` detects the test command from root marker files, renders it into the starter config for new installs only, and skips the Go-only lint, missing-tests and docs role directories when the root has no go.mod, with a summary in normal and dry-run modes. Size L, risk medium.

## Open issues
- Detection looks only at a root `go.mod` in both local and `--pr` modes, so a repository with Go only in a subdirectory skips the Go scanners. A maintainer may want a tree listing instead.
- Line numbers in the starter template moved (`tests:` is now line 83 of `internal/roles/config.yaml`); the plan names the lines as of now.
- On re-run, skipped roles are computed from directories absent on main, so a repository that later adds a root `go.mod` gets the Go scanners on the next init.
