---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/executor/local/proc_unix.go"
    line: 168
    severity: high
    blocking: true
    message: |
      Race: `tr.exited = true` is published under the lock before `outsideWrites` runs, and `tr.outside` is set only later. A Status call in that window returns Exited with empty OutsideWrites.
      The reaper then closes the job normally (the old "role file missing" path) and the stray write is never reported. Status does not wait on `tr.done`.
      Fix: compute the outside writes before setting `tr.exited`, or have Status report Running until `tr.done` is closed. Add a test that polls Status in a tight loop.
  - file: "internal/executor/local/outside.go"
    line: 100
    severity: medium
    blocking: false
    message: |
      The detection is lost across a controller restart, because `before` and `tr.outside` live only in memory. The clone check (`~/.ard/repos/...`) from issue item 1 is not done either (the worker's report says so).
      Strays that appear in the work directory while the controller is down are never reported. Say so in the docs, or persist the snapshot.
  - file: "internal/executor/local/outside.go"
    line: 78
    severity: medium
    blocking: false
    message: |
      `ownEntry` matches any name that has the job ID as a prefix, so a stray written as `<jobid>x` is neither flagged nor removed. Entries from other jobs and entries written by the controller are also never flagged.
      Tighten it to the exact forms in `isJobEntry`.
  - file: "internal/executor/local/outside.go"
    line: 108
    severity: low
    blocking: false
    message: |
      `sortStrings` hand-rolls an insertion sort. Use `sort.Strings`, or `slices.Sort`.
  - file: "internal/agent/kimi/prompt.go"
    line: 31
    severity: low
    blocking: false
    message: |
      The new prompt line in the kimi adapter has no test. The claude adapter golden was updated, but the kimi one was not.
  - file: "internal/reaper/finish.go"
    severity: info
    message: |
      Issue item 3 (naming the agent's path when the role file is missing) is deferred, as the worker's report says. The path is not required for the "Done when" list.
---
The core detection works and is tested, but there is a race. Status can report Exited before the outside writes are recorded, so a stray write can still be missed and the job closed as "role file missing". Fix that and this is close to done.

## Checks
- `go test ./internal/executor/... ./internal/reaper/... ./internal/closeout/...` passes.
- `make lint` stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That is a testdata file the change did not touch. I found no lint problem in the changed files.
- Diff coverage: no coverage profile was run. The new code is covered by `outside_test.go` and `decide_test.go`. The Status/exit race window is not tested.
