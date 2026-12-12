---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/deps/runner.go"
    line: 63
    severity: medium
    blocking: false
    message: |
      Runner.run, the orchestration that gathers issues, plans, live blockers and removed pairs, has no test.
      Plan, Apply, Sync, FilesOf and stageOf are tested, but not the wiring: the candidate cap, skipping a candidate whose plan fetch fails, syncing removed links before Plan, and the "target not open with an ard label" error. Add a Runner test with fake Issues/BlockedBy/PlanText/Exists funcs and the fake store.
  - file: "internal/deps/runner.go"
    line: 117
    severity: low
    blocking: false
    message: |
      Exists runs one git tree lookup per backticked path per candidate (up to 50 plans). That is acceptable at this size, but a single `ls-tree` of main, cached per run, would be cheaper.
---
The change matches the issue: the controller merges the engineer's suggestions with file-overlap and migration detection, checks for cycles, honours removed links and posts one comment. The core logic is tested. The only gap is the untested Runner wiring, which does not block.

## Checks
- Lint: `make lint` timed out after 2 minutes, so it did not complete. The visible output was dependency downloads plus one parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which is a test fixture the change did not touch.
- Tests: `go test ./internal/deps ./internal/closeout ./internal/servecmd ./internal/effects` passes.
- Diff coverage: not measured. By reading, `Runner.run` and `Run` have no test; the rest of the deps package does.
