---
role: product-manager-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "docs/site/command-center.md"
    line: 57
    severity: high
    blocking: true
    message: |
      AC5 not met in part: the "Dialog" bullet still says "`y` confirms and any other key cancels", the opposite of the new behaviour.
      The paragraph a few lines above says only `esc`, `n` and `q` cancel and other keys show a toast, so the page
      contradicts itself. Update this bullet to match (the previous review round missed it).
  - file: "internal/ui/starter.go"
    line: 417
    severity: low
    message: |
      On an 80-column terminal, "Merge it to apply. Nothing changes until it's merged." is cut off in the result toast.
      With a normal GitHub PR URL the whole line is about 115 characters, and both the config border and the dashboard
      footer truncate it, so the next step the issue asks for is lost. The dialog does not say it either, though the
      issue's proposal names "the result toast and the dialog". Put the sentence before the URL or shorten the line,
      and consider adding it to the dialog.
  - file: "internal/ui/starter.go"
    line: 460
    severity: low
    message: |
      At 80 columns the bottom action line is truncated after "replace", so "esc  cancel" is not shown there.
      This happens when edited files can be toggled (see starter-dialog-80x24.golden). The top line wraps and shows it,
      and the apply key is visible in both places. Wrap the footer too, or shorten the line.
  - file: "internal/ui/config.go"
    line: 239
    severity: low
    message: |
      A leftover status message can hide the `U starter update` hint and `U`'s toasts on the config screen.
      `m.status` takes priority over the toast and the hints, and some results (such as an approval made on the
      dashboard) stay in it until another action clears it. After opening config, the hint is then missing, and
      "up to date" or the older-binary message is not visible. Consider letting a live toast win, or clearing the
      old status when config opens.
---
One documentation line still describes the old cancel behaviour, so this needs changes. The blocking code findings from the previous round are fixed. This comes from reading the code and goldens; no tests were run.

## Acceptance criteria
- AC1 met: the apply line is drawn at the top and bottom, and only esc, n and q cancel the loaded dialog; the stray-key toast now shows (internal/ui/starter.go).
- AC2 met: `U` opens the dialog from the config screen, and the help row and footer hint are there when there is drift; status and toasts now show in the bottom border.
- AC3 met: the test matches `{action}` tokens in each screen's unexpanded help rows and now includes the scanner page.
- AC4 met: dialog and config goldens exist at 80x24 and 160x45.
- AC5 not met (in part): keys.md and command-center.md are updated, but one command-center.md bullet is stale.

Criteria from the issue body's Acceptance list (plan.md has no Requirements section).
