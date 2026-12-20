---
role: engineer
status: done
attempt: 1
---
Plans marker-file detection of the test command in `ard init`, rendered into the starter `config.yaml` for new installs only. For a tree without a root `go.mod` it skips writing the lint, missing-tests and docs role directories, as the maintainer decided, and it prints a summary in normal and dry-run modes. Size L, risk medium.

## Open issues
- Nested `go.mod` files are not detected in the plan: both local and `--pr` modes look only at a root `go.mod`, so a repository with Go only in a subdirectory would skip the Go scanners. A maintainer may want a tree listing instead.
- The `--pr` snapshot must export the marker files; whether `ExportPaths` tolerates absent paths needs checking in the worker's first step.
- On re-run, skipped roles are computed from directories absent on main, so a repository that later adds a root `go.mod` gets the Go scanners on the next init.
