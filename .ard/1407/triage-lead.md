---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:engineer, triage:product-manager, triage:designer, triage:documentation-planner]
worker: engineer
---
Stage 3 of the test-first split adds controller gates: a red check in the credential-free sandbox after the test-engineer, then a green check and a test-file edit guard after the engineer. These run as a new controller stage with their own timeouts and caps, a new close-out line, and changes to the proposal and the docs site. The architect sets how the stage fits the executor, sandbox and close-out code, and the engineer writes the steps.

## Routing
- triage:architect: a new controller stage that touches the executor, sandbox, close-out and diff guard packages, and must agree with the guard files from the diff-budget work.
- triage:engineer: implementation steps, the table-driven tests on the GitHub fake and a fake executor, and whether to split red from green and guard.
- triage:product-manager: new user-visible pipeline behaviour (gates that can stop a job) and acceptance taken from the parent design.
- triage:designer: the new close-out line and the redacted red/green output shown on the issue.
- triage:documentation-planner: updates to docs/proposal.md and the docs site for the new stage, its timeouts and caps.
- worker engineer: Go controller change with unit tests.

## Open issues
- This stage depends on test-first stage 1 (#1405, the Tests plan section that names the tests) and stage 2 (#1406, worker order and the test-engineer to engineer hand-off). Neither has a plan yet. The triage engineer should confirm these dependencies so ard can link them, and the worker should not start until both land.
- The parent design is in .ard/1372/triage-engineer.md. Planners should read it for the full acceptance.
