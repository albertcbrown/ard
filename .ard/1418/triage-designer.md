---
role: designer
status: done
attempt: 1
---
Specifies Description as a third focus stop on the issue page, with line, page and top or bottom scrolling, a position in the panel title, and a full-page reader. The section gives the key table, layout rules for the focused panel, exact hints and help text, and one mock-up file.

## Open issues
- The focus order is Jobs, Related, Description, wrapping. That follows the on-screen order in every current layout, not the order in which the request lists the panels.
- On stacked layouts the focused Description moves to the top of the page, because at 80x24 it can otherwise be cut off entirely.
- Stored issue bodies are capped at 16 KB, so the full-page view cannot always show the entire body. The design adds a line saying the text was cut; raising the cap would be separate work.
- The reader keeps its own scroll position, and returning leaves the panel as it was before opening. A maintainer who wants the panel to follow the reader should say so.
- The issue-and-job-pages document says two columns start at 140 columns, but the code uses 120. Correct it with this change.
- Another open issue about an operator docked pane touches the same keymap and UI files, so the two need ordering or a key collision check.
