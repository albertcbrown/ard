---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/logmarks_test.go"
    line: 1
    severity: high
    blocking: true
    message: |
      plan.md's test plan names TestMarkWithFilter (a filter must not hide the mark; `v` raw shows marks too), and no test covers it.
      insertMarks only places a marker after a line whose seq equals a mark. When a filter hides the marked entry, its lines are gone and the mark disappears silently, which contradicts the plan ("a filter never hides them"). Add the test, and keep marks whose entry was filtered out, for example by attaching the marker to the nearest earlier visible line.
  - file: "internal/ui/logmarks_test.go"
    line: 78
    severity: medium
    message: |
      TestMarkPrunedOnTrim calls m.logMarks.prune and m.trimLog itself, so it passes whether or not onLogLoaded prunes. The production call in logtab.go:161 is untested; the job page prune in jobpage.go:798 has no test either.
      Drive the trim through load(t, m) and assert the mark is gone, and add a job page case.
  - file: "internal/ui/logmarks_test.go"
    line: 128
    severity: low
    message: |
      TestMarkGoldens has an empty loop and an unused `m, _ = send(m, "f")`; the real golden checks sit elsewhere in the file (lines 132-163). TestMarkJobPage's `al` and `m2` are also set up with little use. Remove the dead test code.
  - file: "internal/ui/keys_remap_test.go"
    line: 81
    severity: info
    message: |
      The test changed its remap from `m` to `z` because `m` is now a log key. That is fine, but it shows `m` is now taken on the Log tab, so a remap of a global key to `m` hides it there.
---
The `m` marks work as the plan describes: they are stored outside the entries, pruned on merge, dropped on job switch, and a toast shows on finished logs. But the planned filter-with-marks test is missing, and a filter makes a mark vanish, so this needs changes.

## Checks
- Lint: `make lint` not run; `gofmt -l internal/ui` and `go vet ./internal/ui` are clean.
- Tests: `go test ./internal/ui ./internal/keymap ./internal/docscheck` pass, goldens included.
- Diff coverage: not measured. Reading the tests, the filter path of insertMarks and the production prune calls are not exercised.
