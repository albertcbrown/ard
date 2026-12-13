---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/header.go"
    line: 64
    severity: low
    blocking: false
    message: |
      The stale warning colour branch (`warn` true, `warnStyle`) is not asserted by any test.
      TestRefreshHeader only checks the text. Consider a header case with a stale last tick
      and `active` false that checks the `stale` text is drawn and `refreshRights` returns warn=true.
---
The change follows the owner's decision and puts the refresh label on view 6's header. It has a pure `refreshLabel` with width and ASCII fallbacks, updated goldens and a docs update. The tests are table-driven and cover the states and widths. Approved.

## Checks
- Lint: `make lint` printed only dependency downloads and a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change did not touch. Nothing was reported on the changed files.
- Diff coverage: `go test ./internal/ui -cover` passes at 93.8%. The new `refresh.go` functions are exercised by the tests. Only the `warn` colour branch is not asserted (see the finding).
- Not checked: the golden files were not regenerated here. Existing view 6 goldens pass.
