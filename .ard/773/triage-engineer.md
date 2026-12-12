---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a footer for the Calm view (view 5), built from an inventory of the keys it handles today, with a table test against the key handler, regenerated goldens and a docs update. Size M, risk low.

## Open issues
- Here `enter` expands the card, while in view 2 it opens the issue page. The help row says so. No key needs rebinding.
- The Filter group has no keys on this page. The plan omits it rather than list a key that does nothing; a maintainer may want it shown as "none here".
- Sibling help issues edit the same files, so they should land one after another to avoid merge conflicts.
