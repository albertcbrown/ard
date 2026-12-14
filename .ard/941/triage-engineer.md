---
role: engineer
status: done
attempt: 1
---
Adds an `n` run-now key to the command center's scanner page, reusing the dashboard's run-now path, with a prompt and toasts drawn on a bottom row in both views. It also adds a key map entry, help text, goldens and proposal updates. The plan has nine steps; size M to L, risk low to medium.

## Open issues
- Open issue #907 edits the same files (scannerpage.go, view.go, help.go, keymap.go, proposal.md), so whichever lands second needs a rebase and golden regeneration.
- The already-running toast is decided in the UI from the page's run list, since the controller's reply does not say whether the scanner is running.
