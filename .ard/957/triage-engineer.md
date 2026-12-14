---
role: engineer
status: done
attempt: 1
---
Refreshed against main: the plan is unchanged and still valid. It moves the Gate 2 runbook to docs/runbooks/ with a historical note, removes it from the mkdocs nav, drops the link in operations.md and repoints the proposal link. Size S, risk low. The file holds identifiers (App and installation IDs, key path, password manager item names) but no actual secrets.

## Open issues
- The worker should check the runbook's loop list against the current serve loop names and say in the PR where the audit was wrong.
- Small overlaps are possible with other open docs issues that touch mkdocs.yml, operations.md or proposal.md.
