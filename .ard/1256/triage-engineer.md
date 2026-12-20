---
role: engineer
status: done
attempt: 1
---
Lets the Kubernetes executor run roles from the shared roles repository: the config loader stops rejecting the combination, the job manifest carries the roles repo, the read token covers it only for shared-role jobs, and the pre step accepts exactly that repo. The plan has eight steps with tests and docs. Size M to L, risk medium because it widens token scope and the pre step's repo allowlist.

## Open issues
- The manifest field shape is settled in the plan: an optional roles repo field with the manifest version unchanged; the role's source repo is carried in the existing role entry.
- Config has no marker for which roles come from the shared repo, so the plan adds one (set by the config source by checking the local commit tree).
- The token minter already requires every repository to belong to the installation's owner, so a roles repo under another owner fails at claim time with the named error.
- Shared-role Dockerfiles are ignored with a log line on Kubernetes (the image build reads the job repository clone); this needs a follow-up issue.
