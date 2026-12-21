---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds an opt-in approval policy to the configuration. The triage gate can then auto-approve small, low-risk plans, record that it did so and post a comment saying so, and the worker admission check accepts that recorded decision. The change is well specified, so it goes to the engineer to plan and implement. The only triage role in this repository is engineer.

## Routing
- triage:engineer: plan the config schema (`approval.*` plus the `require_approval` alias), the gate decision and its event and comment, and the worker admission change. Choose how an auto-approval is recorded, write the table-driven test plan and list the proposal and docs-site updates.
- worker engineer: Go change across the config, triage gate and worker packages, with tests and doc updates in the same PR.

## Open issues
- This is an interpretive conflict with .ard/VISION.md (Vision: start with a human approval gate and widen on evidence) and principle 7 (Widen on evidence). I proceeded because the policy is opt-in and defaults to `manual`. A switch that turns approval off for everything already exists, and the policy still holds network rounds, protected paths and held areas for a human. A maintainer should confirm that this widening is wanted now.
- The change spans several packages and adds a configuration interface. No architect, product-manager, designer or documentation-planner role exists, so the engineer's plan has to cover those concerns, including the wording of the auto-approved comment.
- This only adds support for the policy. Turning it on in this repository's .ard/config.yaml is a separate human change.
