---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds a test-first pipeline that the owner has already decided on: the plan gets a Tests section, a new starter worker role, test-engineer, writes those tests and proves they fail, and the engineer makes them pass without editing them, with controller gates checking each step. It changes code, the starter prompts under internal/roles, the proposal and the docs site, so it goes to the engineer, the only planning role this repository has configured.

## Routing
- triage:engineer: the plan must settle the issue's open design points: the worker order (config key or a list from the lead), the label and branch hand-off between two workers on one PR, review fix routing, how named tests are found and checked red and green in the sandbox, timeouts and caps, and whether to stage the work as a series. It spans many packages (worker, controller, closeout, labels, config, triage, roles, guard) and the starter triage prompts.
- worker engineer: code, starter role and prompt changes, table-driven tests on the GitHub fake and a fake executor, and updates to docs/proposal.md and docs/site.

## Open issues
- This repository has no architect, product-manager, designer or documentation-planner triage role under .ard/triage/, though the change would normally go to all four. It adds a new worker role, a new plan section, a configuration key, possibly new labels, and a change to the worker loop across several packages. A maintainer may want to add those roles, or review the engineer's plan closely, before work starts.
- The change is large. The plan may split it into a parent issue and a staged series, as the issue allows.
- The repository's own .ard/workers/test-engineer/, the updated .ard/triage/ prompts and any .ard/config.yaml worker order are human-owned. The worker will change only the starters under internal/roles. A maintainer must adopt them through ard init or the U key.
- Related open issues touch the same areas: #1373 (the diff guard budget), #1374 (reviewers) and #1376 (starter prompts). #1300's escalation is also referenced. Plans should agree on shared files.
