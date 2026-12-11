---
role: lead
status: blocked
attempt: 1
---
This turns the Dashboard's Jobs box into a per-role table: job counts for this session plus spend for session, 24h, 7d and 30d, with the running-job lines removed and a job count in the title. The request is clear and the owner settled the open questions in the comments. It cannot start yet, though. Its 24h/7d/30d per-role figures must come from the shared multi-period spend query that #750 adds, and that query is not in the codebase yet.

## Routing
None yet. Once #750 lands, this should go to triage:engineer, which is the only triage role here, for steps and a test plan. It touches the snapshot, internal/ui, goldens and docs/proposal.md. After that, worker engineer implements it.

## Open issues
- Waiting on #750. It has a plan, but the multi-period spend query is not merged: internal/state/usage.go has only SpendSince and SpendBetween. If both issues ran at the same time they would also clash in the snapshot's RoleSpend, the StateSource interface and the dashboard goldens.
- Running this issue's lead triage again after #750 merges should route it to triage:engineer and worker engineer.
