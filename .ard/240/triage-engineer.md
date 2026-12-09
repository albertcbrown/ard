---
role: engineer
status: done
attempt: 1
---
Revised plan: adds a `limits` notice loop that posts one pause and one resume comment per usage-limit episode, restart-safe through event records and comment markers, plus a one-time no-signal warning. Per the owner's decision, the CLAUDE.md Layout line is dropped, so only docs/layout.md and docs/proposal.md change and no protected path is touched. Size L, risk medium-low.

## Open issues
- This deviates from the issue's scope, which listed a CLAUDE.md line, because the owner decided in a comment to drop it.
- The comment wording is user-visible and needs the owner's review.
- The no-signal threshold (3 consecutive OAuth steps with no readings) is the planner's proposal, not stated in the issue.
