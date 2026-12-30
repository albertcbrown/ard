---
role: lead
status: done
attempt: 1
next: [triage:engineer, triage:product-manager, triage:documentation-planner]
worker: engineer
---
The last stage of the test-first series under #1372. It adds a starter test-engineer worker role under internal/roles/workers/, updates the starter triage lead and engineer prompts, and updates the proposal and the docs site. Engineering, product and documentation planning are needed. The repository's own human-owned .ard/ copies stay out of scope.

## Routing
- triage:engineer: steps for the new starter role directory, the prompt edits and the starter role tests in internal/roles. Also how to keep the build green on its own.
- triage:product-manager: a new starter role changes what users get from ard init. Its job and its boundaries against the engineer worker need requirements.
- triage:documentation-planner: the roles and configuration pages on the docs site and the proposal change for the new starter role.
- worker engineer: starter prompt and role files, role tests and docs.

## Open issues
- The prompts this stage ships describe behaviour that stages 1 to 4 add: the plan's Tests section (#1405), the worker order and hand-off (#1406), the red and green gates (#1407) and review routing (#1408). The engineer should check whether this stage must wait for them and suggest the dependency links.
- Overlaps in files: #1376 changes the same starter engineer prompts, and #1405 plans edits to internal/roles/triage/lead/prompt.txt and internal/roles/triage/engineer/prompt.txt. #1410 may also touch the starter prompts. These need an agreed order to avoid conflicts.
- Agents may not change the repository's own .ard/workers/, .ard/triage/ and .ard/config.yaml. A maintainer adopts the new starters after merge.
