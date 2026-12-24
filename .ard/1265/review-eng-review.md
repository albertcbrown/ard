---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "docs/proposal.md"
    line: 567
    severity: medium
    blocking: true
    message: |
      The rewritten `ard init` paragraph repeats a block of text: "With `--dry-run` it prints the plan ... then `ard setup`." appears twice in a row, before the **Detection (#1255)** section.
      This is an accidental duplicate, and it makes the spec harder to read. Delete the second copy, and keep the new **Command center update (#1265)** text.
  - file: "internal/servecmd/starterupdate_test.go"
    line: 107
    severity: medium
    message: |
      The once-per-drift-set status comment is still not really tested (previous finding). The second `StarterConfirm` call returns early on the existing branch, so it never reaches `comment`/`claimComment`. The "one comment" assertion would pass even with no dedup.
      Add a test that calls `claimComment` twice for the same SHA (or runs two proposals with the branch removed in between) and expects one CreateComment. Also cover the dry-run path.
  - file: "internal/initcmd/upgrade.go"
    line: 92
    severity: medium
    message: |
      The permission pre-check that `ard init --pr` runs is still skipped in `prepareUpgrade` (previous finding, unchanged). A missing token scope surfaces late, as a push or PR error.
      Run the same check, or state the difference in the docs.
  - file: "internal/initcmd/upgrade.go"
    line: 157
    severity: low
    message: |
      The "branch pushed but CreatePR fails" path has no test (previous finding, still present). Pin the error text with a failing fake CreatePR.
  - file: "internal/servecmd/starterdrift.go"
    line: 904
    severity: low
    message: |
      `proposed` clears only when drift reaches 0. If the PR is closed unmerged, the notice reads "update proposed" until restart, and the key is hidden behind it. Consider clearing it when the PR is no longer open.
---
The change follows plan.md (shared `prepare`, `Plan`/`Propose`, key, notice, dialog, docs). The duplicated paragraph in docs/proposal.md is a real defect and blocks approval; the other previous findings remain open and are non-blocking.

## Checks
- Lint: not run (no extra build time was spent). I read the diff only.
- Tests: not re-run; the worker's run passed.
- Diff coverage: not measured. I compared the tests with plan.md by reading them.

## Previous findings
- internal/initcmd/upgrade.go (permission pre-check): still present
- internal/servecmd/starterupdate.go (once-per-drift-set comment test): still present; the added assertion does not reach `claimComment`
- internal/initcmd/upgrade.go (CreatePR failure test): still present
