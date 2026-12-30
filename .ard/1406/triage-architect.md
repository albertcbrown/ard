---
role: architect
status: done
attempt: 1
---
The design reuses the existing per-role worker labels: a configured order or a lead list sets the sequence, each close-out requests the next role, and only the last role tests and opens the pull request. All stages share a branch named for the last role, so review fixes and merging keep working as they do now. No ADR is needed.

## Open issues
- A lead that names one worker as plain text gets the whole configured order when that worker is last in it. To run only that worker, the lead has to use the list form; the starter prompts do not teach this until stage 5, and the docs-only routing in stage 1 should agree with it.
- Until the stage 3 gates land, an earlier worker's tests are not run or checked before the hand-off.
- Review fixes and conflict rounds go to the last worker until stage 4 changes the routing.
- Stage 1 also touches the role-file parsing and triage packages, so expect merge overlap.
