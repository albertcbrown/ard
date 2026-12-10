---
role: engineer
status: done
attempt: 1
---
Adds a focused-box field, left/right focus movement with wrap and skipping of boxes a layout drops, per-box selection, enter targets and an esc navigation stack to the dashboard, and removes the expand field. The plan has seven steps with key tests and golden frames at both sizes. Size M to L, risk low to medium.

## Open issues
- Events carry no issue field, so the plan parses an issue number from the event attributes; the attribute key must be confirmed in the controller code before coding.
- The narrow layout draws only some boxes, and the vertical split can drop a panel when space is short, so focus must follow what is actually drawn.
