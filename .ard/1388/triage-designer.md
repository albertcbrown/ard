---
role: designer
status: done
attempt: 1
---
Specifies the operator pane: its layout and collapse, focus and zoom behaviour, history and event lines, cost display, footer and help hints, and exact wording for the paused, error, first-run and off states. The section lists one design file with mock-ups of the docked, focused, collapsed and first-run pane and of a status reply.

## Open issues
- The issue asks for the pane on every screen, but the help overlay is cut to the terminal height, so the design gives help the full height and hides the pane while it is open.
- While the pane is zoomed and unfocused, keys that act on issues are ignored, because the screen they would act on is hidden.
- At 80x24 the current screen is left with 16 rows, so dashboard and list content is noticeably shorter. Setting the operator to off restores the full height.
