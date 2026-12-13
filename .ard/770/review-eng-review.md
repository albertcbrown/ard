---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashfocus.go"
    line: 66
    severity: info
    message: |
      When h, a and n are not wired (idle fixtures), the view 1 footer shows only three keys plus `? all keys`, below the issue's "top 4-5 keys". This is acceptable: it lists only keys that work, and the width test covers it.
---
The change adds view 1 help and a new footer, with a key-consistency table test against the real key handler and regenerated goldens. It matches the issue's four "done when" items, so I approve it.

## Checks
- Tests: `go test ./internal/ui/` passes, including the new TestDashKeyConsistency, TestDashFooterWidths and TestDashHelpGolden.
- Lint: `make lint` runs `go vet ./...`. The only output is a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change did not touch.
- Diff coverage: the help and dashboard tests run with coverage; `dashFooter` and `dashHelp` are executed by the footer, help and golden tests. Not mapped line by line.
