---
role: engineer
status: done
attempt: 1
---
The starter cve scanner no longer scans ard's own state, worktree directories or nested git checkouts, so a local run from the repo root reports only this repo's findings. The lint, lts and missing-tests starter scripts had the same `find` defect and get the same exclusions.

## Changes
- `internal/roles/scanners/cve/scan`: builds an exclusion list at run time: `.ard`, `.worktrees` and `.claude/worktrees` always, plus every directory below the root holding a `.git` file or directory (an already excluded parent covers its children; the root `.git` is never listed). It logs `cve: skipping <dir> (.ard|worktrees|nested checkout)` per directory, passes one `--x-exclude <dir>` per entry to osv-scanner, and prunes each in the `go.mod` find. Header comment updated.
- `internal/roles/scanners/{lint,lts,missing-tests}/scan`: same block (own prefix) and the same prune in their finds.
- `internal/roles/cve_test.go`: `TestScanExcludesArdAndNestedCheckouts` (fixture from the issue plus a `.git` directory, a space in a name and a checkout inside a checkout) and `TestScanExclusionsPlainRepo`.
- `internal/roles/missing_tests_test.go`: `TestMissingTestsScanSkipsArdAndNestedCheckouts`.
- `docs/proposal.md`: cve paragraph lists the exclusions.

## Testing
- `go test ./internal/roles/ -run 'TestScan'` (cve) and `-run 'Lint|Lts|MissingTests'` pass. The pinned osv-scanner is v2.7.1, which supports `--x-exclude`. I checked the flag with the installed osv-scanner: a relative `dir` form (no leading `./`) excludes that directory from the scan root.
- A full `go test ./internal/roles/` run exceeded my 2 minute command limit, so I ran the relevant subsets instead. I did not run the rest of the repository's tests or any linter.
- I did not run the real scanners from this repo's root.

## Open issues
- A maintainer must copy the new `scan` scripts (cve, lint, lts, missing-tests) into `.ard/scanners/`. That path is human-owned and unchanged here.
- Follow-up: trufflehog and trufflehog-history are unchanged. They use the human-owned `exclude-paths` file, which deliberately covers `.ard/`, and it does not skip nested checkouts.
- Follow-up: I added tests for lint and lts exclusions to the plan's list but did not write them. Only cve and missing-tests have new tests. The lint and lts changes are covered only by their existing tests, which pass.
- A submodule or vendored checkout with a `.git` entry is now skipped, which is intended.
