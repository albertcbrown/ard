---
role: architect
status: blocked
attempt: 1
---
This work waits on three slices that are not yet on the default branch: the docked pane (#1393), the redacted event feed with its wake tiers (#1394) and the starter persona tree with its config loading (#1395). No design section was written; run the architect again once all three have merged, so the session, sandbox and budget design is based on the real code.

## Open issues
- The agent design for #1388 remains the starting point; nothing found here calls for reversing it.
- The plan for #1395 allows an `overrides` entry for `agents/main` (model, timeout, per-turn and daily budget), while the #1388 design says the operator has none and names `operator.*` keys for some of the same settings. A maintainer may want to choose one before this slice is designed.
