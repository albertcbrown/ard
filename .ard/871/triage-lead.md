---
role: lead
status: blocked
attempt: 1
---
This stage changes the help screens, footers and toasts in internal/ui so they show the keys from the effective key map rather than fixed key names. The request is clear, but the code has no effective key map to read yet: there is no action registry, no keyboard config block and no config.local.yaml loading. It waits for the earlier stages of the #795 split.

## Routing
None until it is unblocked. After that, route it to triage:engineer with worker engineer. The change stays inside the UI package and its golden tests, and #795 already settles the design.

## Open issues
- Waits for #865 (action registry) and #866 (keyboard config block and config.local.yaml) to merge.
- The stage-3 handler stages (#867 to #870) should probably land first too. Help and footers read the same action names those stages wire up, so doing this one last keeps golden-test churn and merge conflicts small.
