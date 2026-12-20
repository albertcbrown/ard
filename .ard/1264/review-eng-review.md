---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/starterdrift/origin.go"
    line: 40
    severity: high
    blocking: true
    message: |
      CheckRef, the loader behind `ard setup` (and `config check --ref`), has no test, and neither has setupcmd's starterRow. plan.md's failure cases name "origin/main missing in setup (info row, no failure)".
      Coverage shows CheckRef at 0%. Add a test with a temp git repo: one case where the ref exists with and without a lock, and one where the ref is missing and the row is `info` with "could not check:". Also check that ExportPaths tolerates `.ard/ard-init.lock` being absent at the ref, since a failure there would turn a missing lock into "could not check" instead of an empty lock.
  - file: "internal/starterdrift/drift.go"
    line: 136
    severity: medium
    message: |
      The plan's TestClassifyReadOnly is not present. The unexercised paths include the unreadable-starter early return and `StarterFiles` errors. A malformed lock is silently treated as empty (origin.go:readLock ignores the ParseLock error), which makes every file read as "edited". Consider surfacing that error, or at least test it.
  - file: "internal/starterdrift/lock.go"
    line: 40
    severity: low
    message: |
      ParseLock and Marshal show 0% in this package's own tests. initcmd's tests cover them, so this is only a note.
---
The classifier, serve watcher, config check and setup row match plan.md and their tests pass. The change is blocked because CheckRef, the git-backed loader that `ard setup` uses, is untested, including the plan's "origin/main missing" case.

## Checks
- Lint: `make lint` printed only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'` from go vet, a fixture file this change does not touch. I treated it as pre-existing and did not verify that. No problems were reported on the changed files.
- Tests: `go test -cover` on starterdrift (64%), servecmd, setupcmd, configcmd and initcmd all pass.
- Diff coverage: CheckRef, CheckSnapshot (covered only through servecmd) and the setup starterRow wiring are not executed by their own packages' tests.
