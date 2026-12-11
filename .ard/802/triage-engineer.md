---
role: engineer
status: done
attempt: 1
---
Adds unit tests for `operatorToken`, `confirm` and `openBrowser` in internal/setupcmd, using fake `gh` and opener scripts on PATH, plus a small refactor that splits `confirm` so its prompt logic runs without a terminal. Size S, risk low.

## Open issues
- The windows branch of `openBrowser` is left untested because Windows is unsupported; removing it is a maintainer decision.
