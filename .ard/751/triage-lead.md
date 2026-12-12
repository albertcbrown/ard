---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The Dashboard's Jobs box becomes a per-role table. Each role row shows the jobs that ended this session and its spend for session, 24h, 7d and 30d. The running-job lines go, and the title shows a job count. The earlier run blocked this on #750, but that work is now on main: the store has `SpendPeriods` and `RoleSpend` carries `Last24h`, `Last7d` and `Last30d`. So this can now go to planning and implementation.

## Routing
- triage:engineer: implementation steps and a test plan. The change covers session job counts in the snapshot, the S/M/L table and drop order in internal/ui, regenerated and new goldens, and the view 1 paragraph in docs/proposal.md.
- worker engineer: code, tests, goldens and the docs update.

## Open issues
- This repository's only triage role is engineer. The issue also contains UI and docs decisions that a designer or documentation planner would normally review. The issue's designer section and the owner's comment already settle them.
- The engineer should check whether `CountEndedSince` is already on the snapshot's `StateSource` interface. If it is not, adding it means updating every test fake, as #750 had to.
- The owner kept job counts to this session only. So no index on `jobs.ended_at` is needed, and none should be added.
