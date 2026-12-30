---
role: product-manager
status: done
attempt: 1
---
Requires a triage role blocked on open linked issues to wait and re-run on its own, and to reach a human only when ard cannot safely wait. The section lists ten testable acceptance criteria and keeps the optional skip for split stages out of scope. It also requires the stale closer to leave waiting issues alone.

## Open issues
- The stale closer requirement replaces the implementation step that left it unchanged. Without it, a scanner issue waiting past the inactivity limit could be closed as not planned, which cannot happen today while it needs a human.
- A blocker named only in text, other than an engineer prerequisite, is not detected at once: the role runs once more after the linked blockers close and then goes to a human.
- Issues already marked as needing a human are not converted and still have to be released by hand.
