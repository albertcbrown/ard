---
role: engineer
status: done
attempt: 1
---
Plans four changes: ignore docs/site in overlap detection, skip parked (hold or needs-human) blockers when linking, reverse or drop ard-set overlap and migration links when a blocker becomes parked, and add a delete-link write through the effect layer. The release runs from the triage gate's blocker check. Size L, risk medium because it adds a method to the public writer interface and deletes links.

## Open issues
- The issue says the same rule applies when require_approval is true and a blocker is unapproved while the blocked issue is approved. The plan covers parked blockers only and leaves that unapproved case out; a maintainer should say if it is wanted.
- The release is wired through a new optional field on the triage dependencies, so the gate calls it only when the mirror shows a parked open blocker.
- The change does not depend on the fix for the close-out race, which has only a plan on main so far, but both edit internal/deps and docs/proposal.md, so expect a merge conflict.
