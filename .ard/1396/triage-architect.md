---
role: architect
status: blocked
attempt: 1
---
This work still waits on three slices that are not in the checked-out code: the docked pane (#1393), the redacted event feed with its wake tiers (#1394) and the starter persona tree with its config loading (#1395). There is no operator package, persona tree or operator config key yet, so no design section was written; the architect should run again once all three have merged.

## Open issues
- The block is expected, and nothing found in this run calls for changing the parent operator design.
- The latest maintainer comment answers the earlier configuration question: model, timeout and budgets go under the `agents/main` override, and only `operator.wake` and `ui.operator` stay operator-specific. The next design should follow that unless the owner changes it first, which also means checking that the loading added by #1395 covers both budget limits.
