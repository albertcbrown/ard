---
role: designer
status: done
attempt: 1
---
Specifies what the docked operator pane shows when docked, focused, zoomed, collapsed, switched off or missing its persona, with exact footer, help, title row and config messages. The section lists one design file with text mock-ups.

## Open issues
- Nothing is sent from the input in this slice, so enter does nothing and keeps the text. The title row leaves out the send hint from the earlier #1388 design until an agent exists.
- With a missing persona the pane stays docked and focusable, which differs from the #1388 UX section. The `ard init` hint does not help until the starter tree slice (#1395) lands.
- The help overlay does not scroll, so the new Operator section pushes the last rows of long help pages off short terminals.
- While the input is focused, the screen's footer hints are replaced by the operator's own, because the screen keys are inert.
