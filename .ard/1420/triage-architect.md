---
role: architect
status: done
attempt: 1
---
A triage role that ends blocked on an open linked issue leaves the issue waiting, and the approvals watch re-runs the role once the blockers close. The section also stops triage claiming waiting issues, falls back to a human instead of adding missing links, and leaves the optional skip for split stages out. No ADR is needed.

## Open issues
- A blocker that is named only in prose and has no link is not detected at once. The role runs once more after the linked blockers close, then goes to a human.
- If someone removes the last link from a waiting issue, it stays waiting until the waiting label is removed by hand, which re-runs the role.
- While an issue waits, its other triage roles are paused too.
- Other open plans also change close-out code and the proposal, so expect merge overlap.
