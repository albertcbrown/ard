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
      The `all` filter behaves like `open`: closed issues are not available until #745, which the help text and docs/proposal.md say.
      No action needed now. When #745 lands, `fltAll` needs its closed-issue cards added.
---
The filters, search mode and header, footer and help changes follow plan.md, and the label helpers and key handling are tested. Approved.

## Checks
- Lint: not re-run. The previous round recorded a pre-existing parse error in `internal/roles/testdata`, which this change does not touch.
- Tests: `go test ./internal/ui ./internal/labels ./internal/snapshot` passes.
- Diff coverage: not re-measured. The previous round reported internal/labels at 100% and internal/ui at 92.8%. I found no untested core path.

## Previous findings
- internal/ui/stagesfilter.go (info, `all` behaves like `open` until #745): still present. It is documented and non-blocking.
