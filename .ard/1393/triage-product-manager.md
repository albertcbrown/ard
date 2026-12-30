---
role: product-manager
status: done
attempt: 1
---
Requires the docked placeholder operator pane, the zoom and focus keys and the on/off switch, with no agent behind them. The section lists fifteen numbered acceptance criteria and what is out of scope.

## Open issues
- The first-run hint points at `ard init`, which does not add the persona until #1395 lands. The requirements keep the hint as asked.
- Existing key maps that bind `z` or `:` to another action will fail validation and need rebinding.
- The pane is on by default, so an 80x24 terminal gives up 8 rows on every screen.
- The help overlay does not scroll, so the added operator entries can push the last rows of long help pages off short terminals.
- The work overlaps #1378 on the key, help and view files. ard has marked this issue blocked by it; whichever lands second rebases.
