---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:designer, triage:documentation-planner, triage:product-manager, triage:engineer]
worker: engineer
---
This is the second of four slices of the read-only operator pane (#1388). It adds a redacted operator event feed built from three sources, a new persisted cursor and events file, a new validated `operator.wake` config key, and batched feed lines in the pane. The slice adds stored data, a config key and visible output across several packages, so the architect, designer, documentation planner and product manager each narrow the #1388 design to this slice before the engineer writes the steps.

## Routing
- triage:architect: adds stored state (the event cursor and the untrusted-marked events file under the per-repo state directory) and combines the events table, mirror subscriptions and the snapshot ring across packages. Confirms that this slice matches the approach in #1388.
- triage:designer: decides how the pane shows the feed as dim, batched lines, and what the new config key's validation messages say.
- triage:documentation-planner: the new `operator.wake` config key plus the proposal's observability and operator sections and the user docs need updating.
- triage:product-manager: new user-visible behaviour. Sets the acceptance boundary for this slice: the wake tiers are parsed but nothing wakes an agent yet.
- triage:engineer: implementation steps and tests for cursor restart safety, redaction of a planted secret and mention, and a table test of tier classification.
- worker engineer: Go code, tests and doc changes.

## Open issues
- The pane rendering depends on the dock slice (1 of 4) of #1388. The issue says to render the feed only if the dock has landed. The engineer should check whether it has and plan to add the feed without the pane if it has not.
- The feed writes redacted, untrusted-marked data to disk. security-review runs on every pull request, so it needs no extra routing.
