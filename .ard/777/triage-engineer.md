---
role: engineer
status: done
attempt: 1
---
Adds page-specific help to the config screen: `?` now opens a short help listing only the keys that work there, and the screen gets a short footer in its bottom border. The plan has seven steps, with a table test that checks the key handler against the help. Size M, risk low to medium.

## Open issues
- The config screen ignores `?` today and has no footer row, so the plan makes `?` open help over the screen and puts the footer in the bottom border. A maintainer may prefer a different place.
- This page has no keys for Look, Change the issue, Filter or Run, so those groups are left out; only Move and Other are listed.
- `q` does nothing here, unlike the other views; the help says so.
- Issues 770 to 776 edit the same files, so expect merge conflicts; landing them one at a time would help.
