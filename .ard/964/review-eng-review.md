---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/agent/kimi/prompt.go"
    line: 31
    severity: low
    message: |
      The new prompt line in the kimi adapter is still not asserted by any kimi test (no "current directory" match in internal/agent/kimi tests). Add a small assertion like the one added for claude.
  - file: "internal/executor/local/outside.go"
    line: 230
    severity: low
    message: |
      Detection state (`before`, `tr.outside`) is in memory only, so strays written while the controller is down are not reported. The docs say the clone is not checked, but not this restart gap.
---
The detection, the `outside_write` cause, the `HOME` test and the prompt line match the plan and the issue, and the earlier race is fixed. Two low findings remain and neither blocks.

## Checks
- `go test ./internal/executor/local/ ./internal/reaper/ ./internal/agent/...` passes.
- Lint and coverage profile: not run this round. The previous round's `make lint` stopped on an unrelated testdata parse error. outside_test.go and decide_test.go exercise the new code.

## Previous findings
- internal/agent/kimi/prompt.go (no test): still present, low.
- internal/executor/local/outside.go (restart loss): still present, low. It is now reported at line 230.
