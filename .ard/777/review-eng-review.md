---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/config_test.go"
    line: 95
    severity: info
    message: |
      The table test checks that handled keys change state and are listed, and that inert keys are not listed. It does not cover keys pressed while help is open, apart from "x" and "j" in TestConfigHelpOpensAndReturns. That is enough for this page.
---
The config help lists exactly the keys the handler in `keys.go` accepts on this page (j/k and arrows, ?, esc/c, r/ctrl+l, ctrl+c). The footer is 80 cells wide and ends in `? all keys`. The table test and the goldens cover it, and `docs/proposal.md` is updated. Approved.

## Checks
- Lint: `make lint` stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is not part of this change, so I did not count it. I did not run a fallback linter.
- Tests: `go test ./internal/ui/ -cover` passes, with 93.0% statement coverage for the package.
- Diff coverage: the new `configHelp`, `helpFor` branch, footer code and key branches are all run by the new tests. I did not produce a per-line coverage profile.
