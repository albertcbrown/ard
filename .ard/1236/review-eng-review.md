---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/cve/scan"
    line: 688
    severity: info
    message: |
      The bare-name `find` is rerun for every entry, and a configured bare name `.git` would match nested checkouts' .git directories. Neither matters in practice because the entries are validated and the list is capped at 64. No action needed.
---
The change adds a validated `exclude` scanner key, passes it as `SCAN_EXCLUDE`, and applies it in the cve script and `merge.jq`. It follows the issue: the list replaces the defaults, `[]` excludes nothing, and unset keeps the defaults. Tests cover the config, the executor env and the script. Approved.

## Checks
- Lint: `make lint` reported only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That is a deliberately broken fixture the change did not touch. There were no findings in the changed files.
- Tests: `go test ./internal/config ./internal/scanner ./internal/executor/... ./internal/roles` all passed.
- Diff coverage: not measured with a profile. The new Go functions (`validateExclude`, `excludeFixed`, and the parse and apply branches) are exercised by the new tests. The script paths (unset, empty, custom, path vs bare name, nested checkout) are covered by `TestScanExcludeEnv` and `TestMergeExclArg`.
- Doc, config and plan notes: no `.ard/` files are touched by the diff. The docs describe the key and the replace-not-merge rule. Only cve reads the key, and the docs say so.
