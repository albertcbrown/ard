---
role: product-manager-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/operator.go"
    line: 147
    severity: high
    blocking: true
    message: |
      AC3 and AC4 not met: with the pane zoomed over the config screen, `q` shows "quit? y/n" but `y` does not quit, and `esc` then closes the hidden config screen.
      This line sets the quit prompt. On the next key `operatorGlobalKey` steps aside because a prompt is pending, and `handleKey` reaches the `m.cfgScreen` branch before the confirm branch. So `y` is ignored, the prompt stays up, `z` no longer restores, and `esc` acts as the config screen's back key.
      Fix: answer the quit prompt before the config screen branch (confirm quits, any other key cancels), and add a test for zoom over the config screen, then `q`, then `y` or `esc`. This comes from reading the code; it was not run.
  - file: "internal/ui/help.go"
    line: 131
    severity: low
    message: |
      The new Operator section pushes existing help rows off the bottom of small terminals.
      The help page does not scroll and cuts rows past the terminal height. Putting the section directly under the intro, as the plan asks, means rows that used to show at the bottom of a long help page no longer do (for example at 80x24). A human should check that no key users need is lost, or move the section lower.
  - file: "internal/ui/operator.go"
    line: 243
    severity: low
    message: |
      The hint "run `ard init` to add the operator persona" names a command that does not add the persona yet.
      `ard init` writes nothing under `.ard/agents/` in this change, so every user who follows the hint still sees it. The issue and plan ask for this text and leave `ard init` to a later issue (1395). Consider releasing the two together.
  - file: "internal/ui/operator_test.go"
    severity: medium
    message: |
      AC15 cannot verify: this review does not run `make lint test`.
      A human or CI should confirm that it passes, including the key remap and key literal tests.
---
This needs changes: when the zoomed pane covers the config screen, the quit prompt cannot be confirmed and `esc` then changes the hidden screen. The other criteria are met by reading the code, except AC15, which needs a test run.

## Acceptance criteria
- AC1 met: docked goldens at 80x24, 120x40 and 160x40; `dockRows` gives 8, 12 and 12 rows.
- AC2 met: one status line from 9 to 19 rows; no pane at 8 rows or under 20 columns.
- AC3 not met: fails on the config screen after `q` while zoomed.
- AC4 not met: in that state `esc` closes the hidden config screen.
- AC5 met: the focused input takes every key right after `ctrl+c`.
- AC6 met: `esc` keeps the text, `ctrl+c` quits, `enter` changes nothing.
- AC7 met: `:` on the one-line pane zooms and focuses.
- AC8 met: the issue search, filter bar and log filter are handled before the operator keys.
- AC9 met: help pages gain the Operator section, and footers add the hint with the effective keys.
- AC10 met: both keys are registry actions, and hints and dispatch resolve them through the key map.
- AC11 met: the hint shows in the docked, zoomed and one-line pane only without the persona.
- AC12 met: `off` removes the pane, hints and help entries; `z` and `:` show the off message.
- AC13 met: other values are a config error.
- AC14 met: the four documents describe the pane, keys and switch.
- AC15 cannot verify: tests were not run.

Criteria from the plan's Requirements.
