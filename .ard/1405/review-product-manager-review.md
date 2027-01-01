---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/triage/lead/prompt.txt"
    line: 120
    severity: medium
    message: |
      A network-round lead re-run can leave new Tests lines unnamed, because the engineer is not re-run after the lead, so the gate stops with bad-tests.
      The round excludes the engineer from the roles the lead's close-out re-opens (internal/closeout/network.go, the "engineer" case that fills doneRoles). The prompt only says to keep names already filled in. A behaviour the lead adds or rewords, or a section it first writes on that re-run, gets no file, package or name.
      Fix: tell the lead that on a re-run, when plan.md already has an "## Implementation" section, it leaves "## Tests" exactly as it is and adds no new section.
  - file: "internal/roles/triage/lead/prompt.txt"
    line: 110
    severity: medium
    message: |
      The lead is told to write plan.md "with only" a Tests section, which on a re-run could drop the other roles' sections and fail the job.
      In a network round plan.md already holds Requirements, Design and Implementation. If the lead rewrites the file with only Tests, close-out rejects the removed sections and the issue goes to needs-human.
      Say that when plan.md exists, the lead keeps every other section unchanged and only adds or edits "## Tests".
  - file: "docs/proposal.md"
    line: 333
    severity: low
    message: |
      The "Each triage role owns one section" paragraph is garbled: the list of headings now follows the Tests exception instead of "fixed heading".
      A reader can take "(Requirements, Design, UX, Docs, Implementation; ...)" to describe the Tests grant. Move that parenthesis back to directly after "with a fixed heading" and put the exception in its own sentence.
  - file: "internal/triage/fanin.go"
    line: 359
    severity: low
    message: |
      If a maintainer removes ard:needs-human and the Tests section is still wrong, the label returns with no new comment.
      The comment marker is keyed only on the lead's job ID, so it is posted once. A different error or line number after a partial fix is never reported. Consider adding the line number to the marker.
  - file: "docs/site/roles/triage.md"
    severity: medium
    message: |
      AC9 cannot verify: the docs content is present, but whether "make lint test" passes cannot be told from reading the change.
      The worker reports that it passes. A human should confirm the CI checks are green on the head commit.
---
The criteria that can be checked by reading are met, and nothing outside the scope changed. Approved, with non-blocking notes, mainly on how the lead prompt behaves on a network-round re-run.

## Acceptance criteria
- AC1 met: lead and engineer get the Tests grant by role name, and other roles that change it are rejected (internal/closeout/allow.go).
- AC2 met: only owned sections the job changed are merged, so an untouched Tests section keeps the main copy (internal/closeout/closeout.go, plan_merge.go).
- AC3 met: a complete, valid section passes the gate (internal/triage/tests.go, fanin.go).
- AC4 met: a malformed, empty, duplicated or incomplete section gets needs-human with reason bad-tests, before any approval request or worker label.
- AC5 met: the comment gives the plan.md line (the second heading for a duplicate), quotes no plan text and says how to fix and release.
- AC6 met: a plan with no Tests section passes.
- AC7 met: config load rejects `plan_section: Tests` and names the key (internal/config/load.go).
- AC8 met: the starter lead prompt has the docs-only and config-only rule and keeps the protected paths at needs-human.
- AC9 cannot verify: the docs cover the listed points; the lint and test run needs CI confirmation.

Criteria from the plan's Requirements.
