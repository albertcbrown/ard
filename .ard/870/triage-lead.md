---
role: lead
status: blocked
attempt: 1
---
This stage moves the job, scanner, run-now and limits key handlers in the UI package onto actions. The request is clear, but it depends on the action registry from stage 1 (#865) and the loaded keyboard map from stage 2 (#866). Neither is in the code yet: the UI package has no action registry, and no keyboard config is loaded.

## Routing
None until it is unblocked. After #865 and #866 merge, route it to triage:engineer with worker engineer. It changes how keys are handled in the UI, but the design is already settled in #795.

## Open issues
- Waiting on #865 (action registry and key parsing) and #866 (keyboard config block and config.local.yaml).
- Siblings #867, #868 and #869 edit nearby UI code. Landing them in order will reduce merge conflicts in shared key-handling helpers.
