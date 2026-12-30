---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:designer, triage:documentation-planner, triage:product-manager, triage:engineer]
worker: engineer
---
This is the last of four slices of the read-only operator pane (#1388). It adds the operator agent itself: a resumed session run as a service attached to the command center, a host or Docker sandbox with a scrubbed environment, wakes driven by the event feed, and a budget table counted in the daily cap. It adds a new stage, stored state, config keys, visible pane output and a credential boundary, so every planning role narrows the #1388 design to this slice before the engineer writes the steps.

## Routing
- triage:architect: a new agent stage that runs outside the pool and job table, a stored session id, a new usage table in the spend accounting, and a sandbox that reuses the executor's environment policy. These cross several packages and settle the security boundary.
- triage:designer: the header spend display, the budget-pause message in the pane, and how one-line failure diagnoses and recommendations appear.
- triage:documentation-planner: new budget config keys (daily and per-turn caps), the operator's sandbox and credential rules in the security docs, and the proposal's operator section.
- triage:product-manager: new user-visible behaviour. Sets the acceptance boundary for this slice: read-only, no actions (those are #1389), no operator on headless or Kubernetes serve.
- triage:engineer: implementation steps and tests for each acceptance item, including the fake-adapter resume test and the separate credential-denial integration test.
- worker engineer: Go code, tests and doc changes.

## Open issues
- This slice depends on the other three open slices: the dock from #1393 (the pane it answers in), the event feed and wake tiers from #1394, and the starter persona tree from #1395. The engineer should name them as dependencies so the worker starts only after they land.
- Risk is high: the change sets the sandbox that keeps tokens and the private key file away from the agent. security-review runs on every pull request, so it needs no extra routing, but a maintainer should read the sandbox part of the plan closely.
- The credential-denial integration test is not part of the worker's test command. A human must run it before merge, as the issue says.
- The issue suggests splitting the sandbox from the session if the plan runs large. The engineer should judge that.
