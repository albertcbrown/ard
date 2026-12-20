---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/cve/scan"
    line: 169
    severity: low
    blocking: false
    message: |
      Each bare-name entry expands into every matching directory, and each becomes a separate osv-scanner `--x-exclude` argument.
      On a large monorepo with many node_modules the argument list could grow long. Not a bug today; consider a note or a cap if it shows up in practice.
---
The change adds the `exclude` scanner key as the issue asks: config validation, `SCAN_EXCLUDE` passing, the cve script and `merge.jq` use replace-not-merge semantics, and tests cover each path. Approved.

## Checks
- Tests: `go test ./internal/config ./internal/scanner ./internal/executor/...` passes. `./internal/roles` was not re-run (it timed out last round); the worker's full-suite run passed.
- Lint: not re-run; no repository lint issues seen on the changed files.
- Diff coverage: no profile run. The added paths all have tests: config validation, `excludeFixed`, the env policy, script cases (custom, unset, empty, path versus bare name, findings) and the `merge.jq` `excl` argument.

## Previous findings
- internal/roles/scanners/cve/scan (long `--x-exclude` list): still present, low and non-blocking, now at line 169.
