---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/serve.go"
    line: 140
    severity: low
    message: |
      The selectLoops doc comment is wrapped unevenly: line 140 runs long and the next line starts mid-sentence. Re-wrap the paragraph.
---
The change makes `costs` and `disk` nameable and keeps both on under any `--loops` value. It matches the issue and plan, and the tests cover it. Approved.

## Checks
- Lint: I did not run `make lint`. `gofmt -l` on the changed packages is clean.
- Tests: `go test ./internal/servecmd ./internal/cli` passes. That includes the check that `knownLoops` equals `cli.ServeLoopNames`. The new `selectLoops` cases cover a filter that leaves out both loops, naming both, and naming only one.
- Loop names: `Name()` returns "costs" in `internal/costs/costs.go` and "disk" in `internal/servecmd/disknotice.go`. Both match the new `knownLoops` entries.
- Docs: `operations.md` and the proposal list every loop. The paused-loops sentence already named costs and disk.
- Diff coverage: skipped. The only logic added is the `alwaysOn` condition, which the tests exercise.
