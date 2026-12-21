---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/initcmd/initcmd_test.go"
    line: 47
    severity: high
    blocking: true
    message: |
      The `--pr` path has no test with a non-Go tree, though plan.md's test plan names one.
      newHarness now always commits a go.mod to main, so `run()` never sees skipped roles, a detected non-Go test command, or the warning for "nothing detected". The `--pr` wiring (`prepare(files, existing, existing)`, marker export via `markerFiles()`, `initBody` Detected/Skipped sections, `withoutSkipped`) is therefore unexercised for the new behaviour. Add a `--pr` test with a pytest.ini tree and one with no markers. Check the PR body, the ard-init tree and the config comment.
  - file: "internal/initcmd/detect.go"
    line: 311
    severity: medium
    blocking: false
    message: |
      `withoutSkipped` (dropped-list filtering) has no test, and plan.md asked for one ("Dropped does not list skipped roles"). Add a case in plan_test.go or detect_test.go with a lock that has entries for a skipped role.
  - file: "internal/initcmd/detect.go"
    line: 150
    severity: low
    message: |
      The Makefile regexes `^test\s*:` can match `test:=` or span a newline because `\s` includes `\n`. Use `[ \t]*:($|[^=])`. Rare, but it would pick the wrong command.
  - file: "internal/initcmd/detect_test.go"
    line: 524
    severity: low
    message: |
      Leftover no-op statements (`_ = committer.InitFile{}`, `_ = res`) only silence unused imports and variables. Remove them along with the unused imports.
---
Detection, rendering and the re-run rule match plan.md and the local-mode path is tested, but the `--pr` path is not tested with a non-Go tree, which the plan required. That needs changes.

## Checks
- Lint: no repository lint entry point was run (budget); `go vet ./internal/initcmd` is clean.
- Tests: `go test ./internal/initcmd` passes.
- Diff coverage: not measured. By reading, `withoutSkipped` and the non-Go branches of `run()` and `initBody` are not executed by any test.
