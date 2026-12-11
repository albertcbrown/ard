---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stagesfilter.go"
    line: 59
    severity: info
    message: |
      The `all` filter behaves like `open`: closed issues are not available until #745, which the help text says.
      No action needed now. When #745 lands, `fltAll` needs its closed-issue cards added.
---
The filters, search mode and header/footer/help changes match the issue's proposal, and the new label helpers and UI paths are tested. Approved.

## Checks
- Lint: `make lint` was not re-run. The worker reports only a pre-existing parse error in `internal/roles/testdata`.
- Tests: `go test ./internal/ui ./internal/labels ./internal/snapshot` passes.
- Diff coverage: `go test -cover` reports internal/labels at 100% and internal/ui at 92.8%. No untested core path found.
