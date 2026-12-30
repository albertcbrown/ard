---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/starter.go"
    line: 190
    severity: low
    message: |
      On an 80-column terminal, "Merge it to apply. Nothing changes until it's merged." is cut off in the result toast.
      With a normal GitHub PR URL the line is over 100 characters, and both the config border and the dashboard footer
      truncate it, so the next step the issue asks for is lost. The dialog does not say it either, though the issue's
      proposal names "the result toast and the dialog". Put the sentence before the URL or shorten the line, and
      consider adding it to the dialog.
  - file: "internal/ui/starter.go"
    line: 305
    severity: low
    message: |
      At 80 columns the bottom action line is truncated after "replace", so "esc  cancel" is not shown there.
      This happens when edited files can be toggled (see starter-dialog-80x24.golden). The top line wraps and shows it,
      and the apply key is visible in both places. Wrap the footer too, or shorten the line.
  - file: "internal/ui/config.go"
    line: 241
    severity: low
    message: |
      A leftover status message still replaces the config screen's key hints, including `U starter update`.
      A live toast now wins, so `U`'s messages are visible. But `m.status` can stay set after an earlier action (such as
      an approval made on the dashboard), and then the hint is missing when config opens with drift. The drift notice in
      the body still names `U`. Consider clearing the old status when config opens.
  - file: "internal/ui/config.go"
    line: 123
    severity: info
    message: |
      The config screen's "Starter roles" section shows counts and warnings but does not name the edited files.
      The issue's proposal mentions them, but its acceptance list does not. The plan allows counts only when the snapshot
      does not carry the names, and the docs say so. The names are in the dialog that `U` opens.
---
The acceptance items are met, including the command center doc bullet that blocked the last round. The remaining findings are non-blocking. This comes from reading the code and goldens; no tests were run.

## Acceptance criteria
- AC1 met: the apply line is drawn at the top and bottom, and in the loaded dialog only esc, n and q cancel; a stray key shows a toast (internal/ui/starter.go). At 80 columns the bottom copy is truncated.
- AC2 met: `U` opens the dialog from the config screen, and the help row and footer hint are there when there is drift.
- AC3 met: the test matches `{action}` tokens in each screen's unexpanded help rows and has a negative case (internal/ui/helpcomplete_test.go).
- AC4 met: dialog and config goldens exist at 80x24 and 160x45.
- AC5 met: keys.md and command-center.md are updated, and the "Dialog" bullet now matches the new cancel keys.

Criteria from the issue body's Acceptance list (plan.md has no Requirements section).
