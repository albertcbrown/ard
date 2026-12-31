---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 131
    severity: low
    message: |
      The new Operator section can push existing help rows off the bottom of small terminals.
      The help page does not scroll and cuts rows past the terminal height. The plan asks for the section directly under the intro, so rows that used to show at the bottom of a long help page may no longer show (for example at 80x24). A human should check that no key users need is lost.
  - file: "internal/ui/operator.go"
    line: 243
    severity: low
    message: |
      The hint "run `ard init` to add the operator persona" names a command that does not add the persona yet.
      This change does not alter what `ard init` writes, so a user who follows the hint still sees it. The issue and plan ask for this text and leave `ard init` to a later issue (1395). Consider releasing the two together.
  - file: "internal/ui/operator_test.go"
    severity: medium
    message: |
      AC15 cannot verify: this review does not run `make lint test`.
      The worker's notes say only the `internal/ui` tests were run in the last round. A human or CI should confirm that the full `make lint test` passes, including the key remap and key literal tests.
---
Approved: the earlier blocking problem, a quit prompt that could not be answered with the pane zoomed over the config screen, is fixed by reading the code. The remaining findings are non-blocking, and AC15 still needs a test run.

## Acceptance criteria
- AC1 met: docked goldens at 80x24, 120x40 and 160x40; `dockRows` gives 8, 12 and 12 rows.
- AC2 met: one status line from 9 to 19 rows; no pane at 8 rows or under 20 columns.
- AC3 met: `z` zooms, and `z` or `esc` restores; the quit prompt over the config screen is now answered first (internal/ui/keys.go line 107).
- AC4 met: a zoomed, unfocused pane swallows keys for the hidden screen, including `esc` after `q` on the config screen.
- AC5 met: the focused input takes every key except `ctrl+c` handling and `esc`.
- AC6 met: `esc` keeps the text, `ctrl+c` quits, `enter` changes nothing.
- AC7 met: `:` on the one-line pane zooms and focuses.
- AC8 met: the issue search, filter bar and log filter take `z` and `:` as text.
- AC9 met: help pages gain the Operator section, and footers add the hint with the effective keys.
- AC10 met: both keys are registry actions resolved through the key map.
- AC11 met: the hint shows only without the persona.
- AC12 met: `off` removes the pane, hints and help entries; `z` and `:` show the off message.
- AC13 met: other values are a config error.
- AC14 met: the four documents describe the pane, keys and switch.
- AC15 cannot verify: tests were not run here.

Criteria from the plan's Requirements.
