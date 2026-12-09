---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/ui_test.go"
    line: 129
    severity: low
    message: |
      The IndexByte(0x9b) check also matches the continuation byte of valid UTF-8 text such as "Ü" (C3 9B).
      The test's fixed data does not contain such characters, so it passes today. If it ever does, the
      assertion gives a false failure. The "\u009b" rune check already covers the C1 CSI; the raw-byte check is optional.
---
The change removes the SA1011 finding by splitting the check into a valid "\u009b" rune and a raw 0x9b byte check, and the test passes. The raw-byte check is slightly broader than a C1 control check, but it does not fail on the current test data.

## Checks
- Lint: `golangci-lint run ./internal/ui/...` reports 0 issues.
- Tests: `go test ./internal/ui -run TestEscapesInert` passes.
- Diff coverage: skipped; the change is one test assertion.
