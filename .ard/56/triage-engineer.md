---
role: engineer
status: done
attempt: 1
---
Adds a kimi adapter package, makes model credentials per adapter (serve resolves only what configured roles need, each job gets only its own), and enforces Docker-only in the config check, the serve config loader and the local executor's Prepare, with synthetic-fixture parser tests and a docs paragraph. Size L, risk medium because it changes how credentials reach agent jobs and several function signatures.

## Open issues
- The kimi credential variable name, config-dir variable, prompt and model flags and stream-json event shape are not in the repository. The plan tells the worker to read them from the pinned 2.9.1 package (network is available to it) and to answer needs-human rather than guess.
- kimi cannot enforce a tool list, budget or read-only directories by flags, so the container is the only boundary; the proposal paragraph should say so.
- Worker must not edit anything under deploy/; the image change already landed separately.
- A real scrubbed capture is still to follow; tests use synthetic fixtures only.
