---
role: engineer
status: done
attempt: 1
---
Moves the Gate 2 runbook from the published site to docs/runbooks/ with a historical note, removes it from the mkdocs nav, drops the link in operations.md and fixes the proposal link. Size S, risk low. The file holds identifiers (App and installation IDs, key path, password manager item names) but no actual secrets.

## Open issues
- The runbook's loop list should be checked against the current serve loop names by the worker; if the audit is wrong, the PR should say so.
- Open issues 956, 954, 953 and 973 touch mkdocs.yml, operations.md or proposal.md, so small merge conflicts are possible.
