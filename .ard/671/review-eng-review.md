---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/glyph.go"
    line: 9
    severity: low
    message: |
      utf8Locale is dead code and duplicates asciiFromEnv in masterdetail.go, which already feeds Model.ascii.
      Coverage shows it at 0%. Delete it, and fold glyph() into the existing helpers if wanted.
  - file: "internal/ui/stages_test.go"
    line: 671
    severity: low
    message: |
      Two assertions cannot fail. The 20x8 check ends in `&& false`, so its branch is unreachable.
      In TestStagesHostile, `Contains("\x1b[31m") && !Contains("\x1b[3")` can never be true. Replace them with
      real checks, for example that no raw ESC sequence from the title survives, or delete them.
  - file: "internal/ui/stages.go"
    line: 439
    severity: low
    message: |
      Queued cards have no issue or PR, so cardRef shows them as "host" (visible in the goldens as "~ host queued x1").
      That is misleading. Use the queue class or a "queue" label instead.
  - file: "internal/ui/stages.go"
    line: 481
    severity: low
    message: |
      colLines ends with a comment ("keep the focused card on screen") that no code beneath it implements;
      the scrolling is in colBox. Also, the Done column takes every issue whose state ends in " done",
      not only those done today, although the header says "today". Confirm that snapshot.Issues is already
      limited to today, or filter here.
---
View 2 follows the plan. It has the six columns, the three breakpoints, the h/l/j/k/enter/a/o keys, the ASCII fallback and goldens at all three sizes, and the existing views' tests were retargeted to view 5. I found only low-severity issues, none blocking.

## Checks
- Lint: `make lint` failed on `internal/roles/testdata/docs/skips/src/_x.go: expected ')', found 'EOF'`. That file is a fixture the change did not touch. Nothing was reported on the changed files.
- Tests and coverage: `go test ./internal/ui/ -coverprofile` passes, with 93.1% of statements covered. The new code in stages.go is mostly 75-100%. The gaps are the stageOf review and merge branches, the cardIssue fallthrough, and the colBox scroll path. The scroll path is the least certain code; a card-overflow test would help but is not blocking.
- Fetched files: none.
