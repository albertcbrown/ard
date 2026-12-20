---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/cve/scan"
    line: 140
    severity: low
    blocking: false
    message: |
      Each bare-name entry expands into every matching directory (for example every node_modules), and each one becomes a separate osv-scanner `--x-exclude` argument.
      On a large monorepo this could make the argument list long. This is not a bug today. Consider a note or a cap if it shows up in practice.
---
The change adds the `exclude` scanner key as the issue asks. Config validation, the `SCAN_EXCLUDE` environment variable, the cve script and `merge.jq` follow plan.md, with replace-not-merge semantics. Tests cover each path. Approved.

## Checks
- Tests: `go test ./internal/config ./internal/scanner ./internal/executor` passes. `./internal/roles` timed out here at 2 minutes, so I did not see its result. The worker's run of the full suite passed.
- Lint: I did not re-run it. The previous round showed nothing on the changed files.
- Diff coverage: no coverage profile run. Every added path has a test: config validation, `excludeFixed`, the env policy, script cases (custom, unset, empty, path versus bare name, findings) and the `merge.jq` `excl` argument.

## Previous findings
- internal/roles/scanners/cve/scan (long `--x-exclude` list): still present, low and non-blocking. It is now at line 140.
