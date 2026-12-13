---
role: engineer
status: done
attempt: 1
---
Adds an outdated direct-dependency check for npm, pnpm and yarn classic projects to the built-in lts scanner (new `npm.jq`, `npmlock.jq`, scan section, pinned tools in the Dockerfile, fixtures and docs). This round fixes the two test failures from the previous run.

## Changes
- `internal/roles/scanners/lts/`: `npm.jq`, `npmlock.jq`, `scan` section and `Dockerfile` tools (from the earlier commit).
- `internal/roles/lts_test.go`, `testdata/lts/`, `docs/proposal.md`: tests, fixtures and proposal text (earlier commit).
- `internal/roles/roles_test.go`: expected embedded file list and the lts `Extra` list now include `npm.jq` and `npmlock.jq`.
- `internal/initcmd/initcmd_test.go`: the starter tree lists `npm.jq` and `npmlock.jq`.

## Testing
The previous `make lint test` failed in `TestFSContents` and `TestInitOpensPR`, because both hard-code the embedded role file list and lacked the new jq files. I added them to both lists. `go test ./internal/initcmd ./internal/roles` now passes.

## Open issues
- The earlier output showed `go vet` reporting a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is unrelated to this change, and I did not look into it.
