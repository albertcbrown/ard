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
      The new prompt line in the kimi adapter is still not asserted by any kimi test (no "current directory" match in internal/agent/kimi tests). Add a small assertion.
  - file: "internal/executor/local/outside.go"
    line: 195
    severity: low
    message: |
      Detection state (`before`, `tr.outside`) is in memory only, so strays written while the controller is down are not reported, and the controller clone is not checked. The docs say the clone is not checked, but not the restart gap.
---
The previous blocking race is fixed: outside writes are computed before `tr.exited` is published, so Status never reports Exited without them. The detection, cause mapping and tests match the plan. Approved.

## Checks
- `go test ./internal/executor/... ./internal/reaper/... ./internal/closeout/... ./internal/agent/...` passes.
- Lint and coverage profile: not run this round (the previous round's `make lint` stopped on an unrelated testdata parse error). The new code is exercised by outside_test.go and decide_test.go.

## Previous findings
- internal/executor/local/proc_unix.go (race): resolved.
- internal/executor/local/outside.go (restart loss): still present, downgraded to low.
- internal/executor/local/outside.go (ownEntry prefix): resolved; it now matches only the exact forms, with a test.
- internal/executor/local/outside.go (sortStrings): resolved; it uses `sort.Strings`.
- internal/agent/kimi/prompt.go (no test): still present, low.
- internal/reaper/finish.go (item 3 deferred): no longer applicable; it was info only.
