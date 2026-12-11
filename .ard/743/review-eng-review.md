---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/help_test.go"
    line: 357
    severity: high
    blocking: true
    message: |
      TestStagesHelpGolden fails at the Head commit: testdata/stages-help-120x40.golden is stale.
      The merge of main (#790) added a `waiting` entry to snapshot.Glossary, so the help screen now draws
      "waiting: waiting on issues it is blocked by -> ..." and one fewer blank row. The golden has neither.
      Regenerate it with `go test ./internal/ui -run TestStagesHelpGolden -update`, review the diff, and
      rerun `go test ./internal/ui`. Consider making the golden independent of the glossary (or checking
      only the view-2 rows) so a glossary change does not break it again.
---
The view 2 help, footer, prompts and key handling follow plan.md, but `go test ./internal/ui` fails at Head because the 120x40 help golden is out of date after the merge of main. Fix the golden and this is approvable.

## Checks
- `go vet ./internal/ui` and `gofmt -l internal/ui` are clean. `make lint` was not run; the previous round found it stops on a parse error in an untouched testdata file, so the vet and gofmt fallback was used.
- `go test ./internal/ui`: FAIL in TestStagesHelpGolden (120x40). The diff against the golden is the new `waiting` glossary row from main. The 80x24 golden still passes because the frame is cut before the glossary.
- Diff coverage: no profile run. Every new function (`helpFor`, `cardPR`, `stageWake`, `stagesFooter`, `PRURL`, `openURL`, the `a` no-plan toast) has a dedicated test in help_test.go.
- The diff touches no `.ard/*.md` file and adds no fetched files.

## Previous findings
- internal/ui/testdata/stages-200x60-busy.golden: resolved.
- internal/ui/help_test.go (missing `t` in the keys-work check): resolved; `TestStagesRetryKeyListedAndWorks` covers it.
