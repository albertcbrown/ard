---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/snapshot/snapshot.go"
    line: 487
    severity: low
    message: |
      The Done column now makes a second EndedSince query per snapshot, and the fake state records only the first call as the day window. That test coupling to call order is fragile; consider two distinct fake fields keyed by explicit window.
---
The Done column is now a rolling 24h window from the snapshot time. It is newest first, shows "Xh Ym ago" and cost, and the title and strip label are renamed. The boundary cases (23h59m in, 24h01m out, across midnight) are tested with a fixed clock, and budget "today" is unchanged. The docs and goldens were updated.

## Checks
- Lint: `make lint` printed only a parse error in internal/roles/testdata/docs/skips/src/_x.go, which the change did not touch. Its other output was cut off by my tail, so I did not confirm the run completed.
- Tests: `go test ./internal/snapshot ./internal/ui` passes.
- Diff coverage: not run. The new `finishedViews` and `issueCost` are exercised by TestFinishedWindow and TestIssuesAndCache, and the UI card building by TestDoneColumnRolling24h and the goldens.
