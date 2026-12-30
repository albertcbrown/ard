---
role: architect
status: done
attempt: 1
---
Adds the dock by shrinking the height the existing renderers already read, so screens need no new signatures, with `z` and `:` as new global key actions and a `ui.operator` switch. The section covers only the pane, names the affected files and says no ADR is needed.

## Open issues
- Until the starter tree slice (#1395) lands, running `ard init` does not add the persona, so the first-run hint the issue asks for points at a command that does not yet help. Confirm that is acceptable for the interim.
- With a missing persona the design keeps the full dock and working keys, unlike the earlier UX section of #1388, which showed one line and blocked both keys.
- A repository or local key map that already binds `z` or `:` to another action will fail config validation after this change, so the owner has to rebind it.
- The pane is on by default, so at 80x24 every screen loses 8 of its 24 rows.
- The key, help and view files overlap with #1378, so whichever lands second needs a rebase.
