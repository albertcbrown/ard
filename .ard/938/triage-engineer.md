---
role: engineer
status: done
attempt: 1
---
Sets a generous stats timeout in the flaky docker stats test and adds a separate test showing that a short timeout still kills a hung fake docker command. The plan has four steps, size S, risk low.

## Open issues
- The root cause of the slow exec in worker job environments was not found by reading the code; step 3 has the worker look at the docker exec helper and file a follow-up for anything larger.
