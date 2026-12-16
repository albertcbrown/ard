---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/roles/scanners/lint/scan"
    line: 112
    severity: high
    blocking: true
    message: |
      The lint scanner exclusions have no test, although plan.md's test plan names equivalent cases for lint, lts and missing-tests.
      The worker's report admits lint and lts tests were planned but not written. Add a case to the lint scan test (and the lts one) with a go.mod under .ard/, .worktrees/ and a nested checkout, and check it is not visited and the skip line appears. Also cover the extra `-name '*.go'` nolint find at line 150.
  - file: "internal/roles/scanners/lts/scan"
    line: 137
    severity: high
    blocking: true
    message: |
      The lts scanner exclusion has no test (plan.md test plan lists it). Add a fixture with a manifest (go.mod, package.json or Dockerfile) under .ard/, .worktrees/ and a nested checkout, and assert it is not reported and `lts: skipping ...` is logged.
  - file: "internal/roles/scanners/cve/scan"
    line: 112
    severity: low
    message: |
      Excluded directory names are fed to find `-path` as patterns, so a name containing glob characters (`[`, `*`, `?`) would match other paths. This is the same in all four scripts. Rare; could be escaped.
  - file: "internal/roles/scanners/cve/scan"
    line: 112
    severity: info
    message: |
      The osv-scanner `--x-exclude` test only uses a shim that records arguments. Whether v2.7.1 resolves the `dir` form relative to the scan root was not verified against the real tool, and the worker did not run the real scan from the repo root (Done-when item 2).
---
The cve and missing-tests changes follow plan.md and their new tests pass. The lint and lts changes ship without the tests the plan named, which blocks approval.

## Checks
- `go test ./internal/roles/ -run 'TestScanExcludesArdAndNestedCheckouts|TestScanExclusionsPlainRepo|TestMissingTestsScanSkipsArd'` passes.
- Lint and the full roles test suite were not run: the full suite exceeds the command time limit here.
- Diff coverage: skipped (shell scripts). The lint and lts exclusion blocks are executed only by existing tests, none of which have excluded directories.
- Positional parameters: I checked that `set --` in the scripts does not clobber later uses of `$@` (lint `--baseline` is read before; missing-tests resets it itself).
- The trufflehog scanners were left unchanged and listed as a follow-up, as plan.md allows.
