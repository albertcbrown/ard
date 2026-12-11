---
role: engineer
status: done
attempt: 1
---
Compacts the Dashboard's Next tick box to one aligned line per loop. It sets the countdown from the live clock in the owner's space-separated format and shares one column layout with the scanner rows. The plan has nine steps, covering golden regeneration and a docs update. Size L (mostly regenerated goldens), risk low.

## Open issues
- The owner's comment changes the countdown format to the space-separated form, so the issue body's `4m05s` examples and test cases no longer apply; the plan uses the new format.
- The formatter should be shared with #738. No such formatter exists on main yet, so the plan adds one; whichever change lands second must reuse the first one's, and the two may conflict.
- The issue says "Confirm with goldens" for the blank line after the scanner table; the worker should judge it from the regenerated goldens.
