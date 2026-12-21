---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/servecmd/statussummary.go"
    line: 89
    severity: medium
    blocking: true
    message: |
      The "unchanged" check compares a render without closed counts against `lastBody`, which was stored after `l.closed` filled them in (line 97).
      Once any issue or PR was closed in the last 24 hours, line 90 never matches, so the loop rewrites every 5 minutes even when nothing changed. The issue asks for edits "only when the rendered section changes".
      Fix: compare the same inputs on both sides. For example, store the facts without closed counts and Refreshed as the key, or carry the last closed counts into `f` before the first Render. Add a test where closed counts are non-zero and a later tick after 5 minutes makes no write.
  - file: "internal/statussummary/summary.go"
    line: 29
    severity: low
    message: |
      plan.md names the pause source `ard:pause label`, but the code and its output use `pause label`. Align the plan, docs and code, or note the choice.
---
The change follows plan.md and the tests pass. One real bug blocks approval: the change-only check compares unlike renders, so once closed counts are non-zero it rewrites every 5 minutes.

## Checks
- `go test -cover ./internal/statussummary ./internal/servecmd`: pass (95.8% and 80.5% coverage).
- `make lint`: `go vet` stops on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change did not touch that file, so I did not count it. The rest of the lint target did not run.
- Diff coverage: not analysed line by line.
