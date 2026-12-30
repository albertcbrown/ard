---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/roles/roles_test.go"
    line: 351
    severity: high
    blocking: true
    message: |
      The length ceiling is 345 lines, but plan.md and the issue target under 200 lines per prompt.
      Prompts are still 213 to 341 lines (eng-review 286, license-review 315, pm-review 284, security-review 341, worker 306, triage/engineer 213), so the core goal is not met.
      A 345 ceiling also guards almost nothing. Cut further the passages that close-out enforces (the worker's "What the controller rejects" list, examples, repeated Checks and Steps prose), then set the ceiling to 200. If 200 is not reachable, get the plan changed first; the worker's report says it deviated on its own.
  - file: "internal/roles/reviewers/eng-review/prompt.txt"
    line: 152
    severity: medium
    blocking: false
    message: |
      Reviewer guidance that no close-out check enforces was cut, which the plan said to keep.
      Examples: the rule "a missing test blocks only when it is high ... a case plan.md named", the "what would someone relying on this change implement or test wrongly?" question, and the Trust-rule fallback sentence in Lint. Only the format scaffolding was meant to go.
      The missing-test blocking rule changes review behaviour. Restore it.
  - file: "internal/roles/reviewers/product-manager-review/prompt.txt"
    line: 277
    severity: low
    blocking: false
    message: |
      The needs-human example for a diff with no change outside .ard/ was deleted. The plan said to keep one short example per outcome, and that case is still described in the text. Consider restoring it.
  - file: "internal/roles/triage/engineer/prompt.txt"
    severity: info
    message: |
      The audit table (the plan's step 1) was not produced, and the report says so. The deletions are mostly format rules that Parse rejects, which seems sound, but no per-passage evidence was given.
---
The prompt trim is partial: every prompt is still above the 200-line target in plan.md and the issue, and the new test sets a 345-line ceiling to fit. Some non-format reviewer guidance was also removed, so this needs changes.

## Checks
- Lint: skipped. The change is prompt text and one small test, and `make lint` was not run here because the first command timed out.
- Tests: the worker reports `go test -short ./internal/roles` passes. I did not re-run it; my attempt timed out (about 150s).
- Line counts checked with `wc -l`: 145 to 341 lines.
- Diff coverage: `TestStarterPromptLength` runs every added test line. It has no failing case at the planned 200-line limit.
