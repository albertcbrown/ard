---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "docs/site/getting-started.md"
    line: 99
    severity: medium
    blocking: true
    message: |
      The text says ard "starts it when the blockers close", which contradicts labels.md and the code.
      Per labels.md "Blocked by", when every blocker has closed ard removes `ard:waiting` and re-plans the
      issue, and the new plan needs a fresh `ard:approved` (internal/controller/approvals.go releaseWaiting
      clears the approval). Operators would wait for an automatic start that never comes. Reword, for example:
      "when the blockers close, ard removes `ard:waiting` and re-plans the issue; add `ard:approved` again to let a worker start."
---
Most of the new text is checked against the code and is correct, but the Step 7 sentence on what happens when blockers close is wrong: ard re-plans and needs a fresh approval, it does not start the issue.

## Checks
- Lint/mkdocs: not run; mkdocs is not installed here and the change is docs only. I checked by hand that the anchors `command-center.md#2-agents` and `labels.md#blocked-by` match existing headings.
- Verified against code: `--dry-run` message (internal/initcmd/initcmd.go), the `.gitignore` line and context docs written only when missing (gitignore.go, plan.go), `--ui`/`--no-ui` (internal/cli/cmd_serve.go), and the Intake column holding triage cards (internal/ui/stages.go).
- Diff coverage: not applicable.
