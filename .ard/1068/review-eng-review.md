---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/related.go"
    line: 145
    severity: info
    message: |
      The `r.Number = 0` reset is redundant: Sscanf leaves the target untouched when `%d` fails. It is harmless and makes the intent explicit, so no action is needed.
---
The change checks the Sscanf error, which fixes the errcheck finding. Behaviour is unchanged for valid and invalid names, and the new table cases cover the edge inputs. Approved.

## Checks
- Lint: `golangci-lint run ./internal/ui/...` reports no findings in related.go or related_test.go. The 8 remaining findings are in other files and predate this change.
- Tests: `go test ./internal/ui -run TestBlockerRow` passes.
- Diff coverage: the added error branch is executed by the `#abc` and `acme/lib#` cases.
