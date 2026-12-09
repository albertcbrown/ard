---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Re-triaged after the owner settled the open questions from the first triage round. The work adds a kimi agent adapter next to the Claude adapter. Credentials become per adapter: serve resolves only what the configured roles need, and each agent job receives only its own adapter's credential. The adapter declares itself Docker-only, and the config check and the local executor enforce that. The kimi CLI is already in the agent image, so the issue is ready for an implementation plan.

## Routing
- triage:engineer: plan the kimi adapter package, the per-adapter credential change in serve and agentjob (which replaces the PassEnv equality check), the Docker-only declaration and its enforcement in the config check, the loader and the executor at claim time, the kimi paragraph in the proposal's credential section, and parser tests over clearly named synthetic stream-json fixtures. kimi 2.9.1 is the tested version.
- worker engineer: Go change across internal/agent, internal/agentjob, the serve command, the config loader and the local executor, with unit tests and a docs update.

## Open issues
- The change spans several packages and changes how credentials reach agent jobs. This repository has no architect triage role, so the engineer plan has to cover that design within the owner's decisions.
- The worker must not edit deploy/agent/Dockerfile or anything else under deploy/. Those are protected paths, and the image change has already landed separately.
- A real scrubbed kimi capture is planned as a follow-up. Until it lands, the parser tests use synthetic fixtures only.
- dsh-tui has been split out into its own issue and is out of scope here. This issue's title already names only kimi.
- I could not confirm from the repository that dependency 19 has landed. I am proceeding on the owner's re-triage, which treats this issue as unblocked.
