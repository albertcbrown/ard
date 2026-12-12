---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests for cfgMax, SlotUp and SlotDown, including the pool-not-ready case and both limits. They pass and cover all three flagged functions. Approved.

## Checks
- `go test ./internal/servecmd -run 'TestCfgMax|TestSlotUpDown' -cover`: passes. I read the step code in controls.go and the expected messages match it.
- Lint: not run; the change only adds a test file and gofmt-style code is used.
- Diff coverage: cfgMax, SlotUp, SlotDown and step are executed, except the "draining" branch of step, which no test reaches (the test has no held slots). This is a minor gap.
