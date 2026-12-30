---
role: product-manager-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/view.go"
    line: 274
    severity: high
    blocking: true
    message: |
      AC2 not met in full: the config screen never draws toasts or status, so what `U` and `y` report there is invisible.
      `renderConfig` draws only its rows and `configFooter`; neither reads `m.toast` or `m.status`. From config,
      "starter roles are up to date", the older-binary message, "opening the starter update PR...", a failure,
      and "opened PR #N: <url> ... Merge it to apply" are all set but not shown. A user who presses `y` sees no
      result, and the toast may expire before they leave the screen. The tests check `m.toast`, not the render.
      Show status and toast on the config screen (for example in the bottom border or last row) and assert on `Render`.
  - file: "internal/ui/starter.go"
    line: 164
    severity: high
    blocking: true
    message: |
      AC1 not met in full: the "press y to apply or esc to cancel" toast is set but never shown, so a stray key appears to do nothing.
      While the dialog is open, `footer()` returns `starterFooter()` before it looks at `m.toast`, and
      `renderStarterDialog` does not draw the toast either. The dialog does stay open, but the issue's proposal
      behind AC1 asks for this message instead of closing, and docs/site/command-center.md and keys.md now say it appears.
      Draw the toast in the dialog (for example in place of the footer while it is live) and test it through `Render`.
  - file: "internal/ui/helpcomplete_test.go"
    line: 231
    severity: high
    blocking: true
    message: |
      AC3 not met: the help test can pass when a binding has no help row, including the new config `U`.
      It searches the whole help text for the bare key. The config intro "Read-only except U, which asks first."
      matches `U`, so deleting the new "Starter" row would still pass. A key such as `a` would also match the English word.
      Match only the key column of binding rows, or require the `{action}` token in the unexpanded help rows.
  - file: "internal/ui/helpcomplete_test.go"
    line: 204
    severity: high
    blocking: true
    message: |
      AC3 not met: the help test skips the scanner page, which has its own bindings and help.
      `helpViews` has no `keymap.ScreenScanner` entry, although `run_now` is bound there and `scannerHelp()` exists.
      A scanner binding missing from help would go unnoticed. Add the scanner page to the test, and cover or
      explicitly allowlist any other scope that has bindings (such as the log scope).
  - file: "internal/ui/starter.go"
    line: 188
    severity: low
    message: |
      "Merge it to apply. Nothing changes until it's merged." is appended to results that opened no PR.
      Every non-error line gets the suffix, including "nothing to propose: only edited files differ",
      "dry-run: would open the ard-init PR (see the ledger)" and "branch ard-init exists; merge or delete it".
      The first two then tell the user to merge something that does not exist. The first also has no
      punctuation before the suffix. Add the sentence only when a PR was actually opened.
  - file: "internal/ui/config.go"
    line: 136
    severity: info
    message: |
      The config screen shows the drift counts and warnings, not the edited files the issue's proposal lists.
      The snapshot carries no file names, and the plan chose counts only. No action is needed for the acceptance criteria.
---
Changes are needed. The new feedback messages are not drawn in the dialog or on the config screen, and the help-completeness test misses cases it should catch. This comes from reading the code; nothing was run.

## Acceptance criteria
- AC1 not met (in part): the apply line is at the top and bottom and a stray key no longer cancels the loaded dialog, but the hint toast that replaces cancelling is invisible.
- AC2 not met (in part): `U` opens the dialog from config and is in its help and footer hint, but results and toasts do not appear on that screen.
- AC3 not met: the test can pass with a missing help row and leaves out the scanner page.
- AC4 met: goldens exist for the dialog and the config screen at 80x24 and 160x45.
- AC5 met: command-center.md and keys.md are updated; their toast claims become true once the findings above are fixed.

Criteria from the issue body's Acceptance list (plan.md has no Requirements section). AC1 is read together with the proposal's dialog bullet, which asks for the toast.
