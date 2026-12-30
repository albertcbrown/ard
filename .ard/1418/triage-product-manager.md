---
role: product-manager
status: done
attempt: 1
---
Requires the Description on the issue page to be a focusable, scrollable panel with a full-page reader that returns to the page as it was left. The section has fourteen numbered acceptance criteria, follows the design section for keys and wording, and lists what is out of scope.

## Open issues
- "The entire body" is limited to what ard stores and draws (16 KB, 2000 lines); a cut body says so.
- The reader scrolls on its own, so returning keeps the panel where it was before opening, not where the reader ended.
- The design opens the reader at the source line first shown in the panel, while the implementation steps reuse the panel's scroll number. These differ when the widths differ, and the design should be followed.
- The docked operator pane work and the starter update dialog work touch the same key map and UI files, so whichever lands second needs a key collision and merge check.
