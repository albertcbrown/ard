---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main after the log-controls change landed: adds an `n` run-now key to the scanner page that reuses the dashboard's run-now path, draws the prompt and toasts on a new bottom row, and updates the key map, help, goldens and proposal. Size M to L, risk low to medium.

## Open issues
- The proposal text to edit is now at lines 596 to 598, not the line numbers the issue gives.
- The already-running toast is decided in the UI from the page's run list, since the controller's reply does not say whether the scanner is running.
- A forced run that is dropped for no free slot, the usage limit or a skip is lost silently; this change only documents it in help.
