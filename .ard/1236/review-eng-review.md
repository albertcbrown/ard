---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/cve/scan"
    line: 685
    severity: low
    blocking: false
    message: |
      Each bare-name entry expands into every matching directory (for example every node_modules), and each one becomes a separate osv-scanner `--x-exclude` argument.
      On a large monorepo this could make the argument list long. This is not a bug today. Consider a note, or a cap, if it shows up in practice.
---
The change adds the `exclude` scanner key as the issue asks. Config validation, the `SCAN_EXCLUDE` environment variable, the cve script and `merge.jq` all handle it, with replace-not-merge semantics and defaults that match the old behaviour. Tests cover the config, the executor and the script. Approved.

## Checks
- Tests: `go test ./internal/config ./internal/roles ./internal/scanner ./internal/executor/...` all pass.
- Lint: `make lint` printed only a parse error from `internal/roles/testdata/docs/skips/src/_x.go`, an existing fixture the change does not touch. Nothing was reported on the changed files.
- Diff coverage: I did not run a coverage profile. Every added path has a test: config validation (valid, invalid and limit cases), `excludeFixed` (unset, empty and list), the script (custom, unset, empty, path versus bare name, findings) and the `merge.jq` `excl` argument.
