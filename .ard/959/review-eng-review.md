---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/cli/cmd_serve.go"
    line: 16
    severity: low
    message: |
      ServeLoopNames is a hand-kept copy of the loop list, not generated from the registered loops.
      The drift test in internal/servecmd catches mismatches, so this is acceptable. The issue's
      "notify" loop is not in knownLoops, so leaving it out follows the code.
---
The help text now names `--ui` as interactive and lists every loop. A test in `internal/servecmd` ties the list to `knownLoops`, so it cannot drift silently. Approved.

## Checks
- `go test ./internal/cli ./internal/servecmd` passes.
- Lint and coverage were not run separately. The change adds one variable, two help strings and two tests that exercise them.
