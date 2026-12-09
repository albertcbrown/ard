---
role: engineer
status: done
attempt: 1
---
Adds a `limits` notice loop that posts one pause and one resume comment per usage-limit episode on the status issue, restart-safe through event records and comment markers, plus a one-time warning when no usage signal arrives. The plan has ten steps, including `agentjob.PostOnceSince`, a missed-reading counter and loop-count test updates. Size L, risk medium-low.

## Open issues
- CLAUDE.md is a protected path, so the PR needs human approval for the Layout line. CLAUDE.md also says layout changes belong in docs/layout.md, so the owner should confirm that the extra line is wanted.
- The comment wording is user-visible and needs the owner's review.
- The no-signal threshold (3 consecutive OAuth steps with no readings) is the planner's proposal, not stated in the issue. The referenced design plan in #63 was not available to read.
