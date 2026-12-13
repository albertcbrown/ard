---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 251
    severity: low
    message: |
      The Move row `1-5  tab/shift+tab   switch view / next or previous view` is still hard to read as plain words (same wording as lines 182 and 233 for other views).
      Consider two rows. The key-consistency test checks substrings only, so it would still pass.
---
The Calm page help, the view-5 footer, the regenerated goldens and the proposal update match the issue. The consistency test covers both directions. Approved; one low readability note remains.

## Checks
- Lint: not re-run. The previous round found `make lint` stopped on an unrelated, pre-existing testdata file, and nothing in the change affects that.
- Tests: `go test ./internal/ui/` passes.
- Diff coverage: `calmFooter` and `calmHelp` are exercised by the new footer, help, key-consistency and golden tests.

## Previous findings
- internal/ui/help.go (Move row wording): still present, low and non-blocking, now at line 251.
