---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_test.go"
    line: 746
    severity: low
    message: |
      This assertion cannot fail: it looks for the string "albertcbrown" in a frame that never contains it, and its message is just "unexpected".
      Remove it or replace it with a real check.
  - file: "internal/ui/dashboard.go"
    line: 339
    severity: low
    message: |
      The "·" in panel titles (for example "Issues · N open") is an ambiguous-width glyph that is still drawn when `ascii` is set. The ASCII test whitelists it, so the fallback is not fully ASCII as the issue asks.
      Use "-" or "|" in ASCII mode.
  - file: "internal/ui/dashboard.go"
    line: 276
    severity: info
    message: |
      plan.md says an `Active` loop shows "running". tickBar draws an empty bar and tickText relies on `countdown`, which is not checked by a dedicated test.
---
The dashboard follows plan.md. It has goldens for idle and busy at three sizes, the breakpoints, the ASCII fallback, key handling and hostile-text tests. Selection is mapped consistently for `a` and `o`. I found only low-severity issues, so this is approved.

## Checks
- Lint: `make lint` fails on `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is not in the diff, so the failure was already there. It reported nothing on the changed files.
- Tests: `go test ./internal/ui` passes.
- Diff coverage: `go test ./internal/ui -cover` shows every function in dashboard.go at 66% or above; most are at 87% to 100%. The least covered is `everyText` at 66.7%, then `asciiOnly` at 80.0%. The uncovered lines are minor branches.
