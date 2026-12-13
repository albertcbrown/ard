---
role: eng-review
status: done
attempt: 1
verdict: approve
---
View 3 now has its own grouped help and an 80-cell footer. A table test checks both directions against the real key handler, and the help rows match what the handler does. Approved.

## Checks
- `go test ./internal/ui`: passes, including the new TestMasterDetailKeyConsistency, TestMDFooterWidths and TestMDHelpGolden.
- `make lint`: `go vet ./...` stops on `internal/roles/testdata/docs/skips/src/_x.go:3:8` (expected ')', found 'EOF'). That file is a testdata fixture the change did not touch, so I did not count it. `gofmt -l internal/ui` and `go vet ./internal/ui` are clean.
- Diff coverage: not run as a profile. Reading the diff shows `masterDetailHelp` and `mdFooter` (all four width fallbacks) are exercised by the new tests.
- Fetched files: none.
