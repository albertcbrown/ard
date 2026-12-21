---
role: engineer
status: done
attempt: 1
---
`ard init` now detects the repository's test command from root marker files and writes it as `workers/engineer` `tests:`. On a tree without a root `go.mod` it skips the Go-only scanners, and a re-run never changes `tests:`. This round adds the `--pr` tests the review asked for and fixes the smaller findings.

## Changes
- `internal/initcmd/detect.go`, `plan.go`, `initcmd.go`, `local.go`, `body.go`: detection, config rendering, skipped roles, output lines and PR body sections (unchanged this round, except the Makefile regexes).
- `internal/initcmd/detect.go`: the Makefile `test` and `lint` target regexes are now `^test[ \t]*:($|[^=])`, so `test:=` and a colon on a later line no longer match.
- `internal/initcmd/initcmd_test.go`: new `TestInitPRNonGoTree` runs `--pr` on a pytest.ini tree and on a tree with no markers.
- `internal/initcmd/detect_test.go`: new `TestWithoutSkipped` and `TestMakefileTargetRegexp`. The no-op statements and the unused import are removed.
- Docs: `docs/proposal.md`, `docs/site/getting-started.md`, `docs/runbooks/onboard-repo.md` (unchanged this round).

## Testing
`go vet ./internal/initcmd` and `go test ./internal/initcmd` pass. I did not run the full `make lint test`.

## Review findings
- `initcmd_test.go:47`: fixed. `TestInitPRNonGoTree` builds its own harness without `go.mod`. It checks that the Go-only role directories are absent from the `ard-init` branch, the `tests:` value, the undetected comment, the warning and skipped lines in stdout, and the Detected/Skipped sections in the PR body.
- `detect.go:311`: fixed. `TestWithoutSkipped` covers it.
- `detect.go:150`: fixed. The regexes are tightened, with a test.
- `detect_test.go:524`: fixed. The leftover statements and imports are removed.

## Open issues
None.
