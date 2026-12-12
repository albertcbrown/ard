---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/deps/runner.go"
    line: 67
    severity: medium
    blocking: false
    message: |
      Runner.run, the orchestration that gathers issues, plans, live blockers and removed pairs, still has no test (internal/deps has no runner_test.go).
      Plan, Apply, Sync, FilesOf and stageOf are tested, but not the wiring: the candidate cap, skipping a candidate whose plan fetch fails, syncing removed links before Plan, and the "target not open with an ard label" error. Add a Runner test with fake Issues/BlockedBy/PlanText/Exists funcs and a real store.
  - file: "internal/deps/runner.go"
    line: 98
    severity: low
    blocking: false
    message: |
      Exists runs one git tree lookup per backticked path per candidate (up to 50 plans). Acceptable at this size; a single ls-tree of main cached per run would be cheaper.
---
The change matches the issue and plan: the controller merges the engineer's suggestions with deterministic overlap and migration detection, checks cycles, honours removed links and posts one comment. The core logic is tested; the Runner wiring is still untested, which does not block.

## Checks
- Lint: not re-run; `make lint` timed out last round on a fixture the change did not touch. No repository lint problems were seen in the changed files.
- Tests: `go test ./internal/deps ./internal/closeout ./internal/agentjob ./internal/state` passes.
- Diff coverage: not measured; by reading, only `Runner.run` and `Runner.Run` and the servecmd wiring lack tests.

## Previous findings
- internal/deps/runner.go (Runner.run untested): still present.
- internal/deps/runner.go (per-path git lookups): still present, low.
