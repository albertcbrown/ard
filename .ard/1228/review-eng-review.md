---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/proposal.md"
    line: 253
    severity: low
    message: |
      The new sentence reads "and so are `.ard/`, ... are skipped by both tools": the verb is doubled. Reword, for example "and so are `.ard/`, ... (and any other nested git checkout ...), by both tools".
  - file: "internal/roles/scanners/cve/scan"
    line: 112
    severity: info
    message: |
      Excluded directory names go to find `-path` as patterns, so a name with `[`, `*` or `?` could match other paths. Rare. Also, the real osv-scanner `--x-exclude` behaviour was only checked through a shim.
---
Both blocking findings from round 1 are fixed: the lint and lts exclusions now have tests, and the plan's cases are covered. The cve and missing-tests changes follow plan.md. Approved.

## Checks
- `go test ./internal/roles/ -run 'TestScanExcludes|TestScanExclusionsPlain|TestMissingTestsScanSkipsArd|TestLintScanSkipsExcludedDirs|TestLtsScanHermetic|TestLintScanIsPosixSh'` passes.
- Lint and the full suite were not run (the suite is slow here). Diff coverage was skipped because the changes are shell scripts. The new tests execute the added exclusion blocks.
- I did not run the real osv-scanner or govulncheck.

## Previous findings
- internal/roles/scanners/lint/scan: resolved (`TestLintScanSkipsExcludedDirs` covers the module and nolint finds).
- internal/roles/scanners/lts/scan: resolved (the "excluded dirs" subtest was added).
- internal/roles/scanners/cve/scan (glob characters in names): still present, low, not blocking.
- internal/roles/scanners/cve/scan (real osv-scanner `--x-exclude` unverified): still present, info.
