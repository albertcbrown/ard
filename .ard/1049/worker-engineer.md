---
role: engineer
status: done
attempt: 1
---
Adds a Docker build check for every role Dockerfile (part A) and makes a repeatedly failing scanner visible in the command center, the dashboard and the log (part B). The two parts share no code.

## Changes
- `internal/roles/dockerbuild_test.go` (tag `dockerbuild`): `TestDockerBuildRoles` builds each role dir with a Dockerfile under `internal/roles/` and `.ard/`, using the build cache. It skips when Docker is missing or unusable, and skips a Dockerfile built FROM `ard-agent:dev` (security-review) with a pointer to `make agent-image`.
- `Makefile`: `roles-build` target (not part of `make test`).
- `internal/scanner/failing.go`: per-scanner state in the scanner meta store (`fail_count`, `fail_reported`, `last_ok`, `last_error`). Only `outcome=error` counts as a failure and only `ok` resets it. Logs `scanner.failing` (Warn) once at 2 and `scanner.recovered` (Info). No GitHub effects.
- `pipeline.go`, `loop.go`: `record` takes the cause error and calls the tracker. Built-in scanners call it too.
- `snapshot`, `servecmd`: `ScannerView` gets `Failing`, `LastOK`, `LastError`. A new `ScannerHealth` source reads the meta keys. The scanner page facts are filled from the same keys.
- `ui`: the dashboard scanner row shows `fail×N`, and one `! scanner <name> failing (N runs)` line appears at 2 or more failures. The scanner page adds State, Last ok (or `never succeeded`) and Error lines. All untrusted text goes through `Clean`.
- Docs: proposal Scanners section, command-center pages, troubleshooting, operations, roles/scanners, layout.

## Testing
`go test ./...`, `go vet ./...` and `go vet -tags dockerbuild ./internal/roles/` all pass. gofmt is clean on the changed files. New tests:
- `failing_test.go`: table-driven counter cases (including the daily-scanner regression and no issues opened).
- `servecmd`: health read, and the two thresholds are equal.
- `ui`: the scanner page failing facts, and the dashboard warning at widths 120 and 80.
`make roles-build` itself was not run here (no Docker build).

## Open issues
- CI wiring: a human should add `make roles-build` to a CI job. The job needs Docker, network and `ard-agent:dev` for security-review, and it lives under the protected `.github/` or Jenkinsfile paths.
- "Never succeeded on its current role files" is approximated as no recorded success, since role-file changes are not tracked.
- The `streak.go` status-issue notice still treats `scan_failed` and `timeout` as failures; the new counter does not, as the issue says.
- On a short tick box at 120x40, the dashboard warning line can push the scanner rows out of view. The warning still names the scanner and the count.
- No UI golden files were added. The tests assert on stripped frame text instead.
- Possible conflicts with issue 1041 in `docs/proposal.md` and `internal/ui`.
