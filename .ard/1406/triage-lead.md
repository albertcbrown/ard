---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:product-manager, triage:designer, triage:documentation-planner, triage:engineer]
worker: engineer
---
This is the second stage of the test-first series. It adds a configurable worker order, with a per-issue override from the lead, and a label-driven hand-off between two worker roles on one branch and one pull request. Because it changes the configuration schema, the lead's frontmatter contract, the label state machine and the controller's worker stage, the architect settles the approach first. Product, design and documentation planners then cover the user-visible and documented changes.

## Routing
- triage:architect: a new configuration key, a change to the lead's output contract (worker as a list), and a multi-worker hand-off that spans the config, triage and controller packages and the label state stored on GitHub.
- triage:product-manager: new user-visible behaviour (a second worker stage on one PR) that needs acceptance criteria scoped to this stage only.
- triage:designer: new labels and hand-off states that maintainers see on GitHub and in the command center.
- triage:documentation-planner: configuration reference, label table in the proposal and the docs site must describe what this stage ships.
- triage:engineer: implementation steps and a test plan that keep the build green on their own.
- worker engineer: Go code, tests and docs change.

## Open issues
- Parent design is in #1372 (see .ard/1372/triage-engineer.md, item 2 of the proposed split). This stage does not need stage 1 (#1405) to land first, but the two stages and #1407 and #1408 build on the same hand-off. The engineer should suggest dependency links so the plans agree on shared files.
- The issue asks for a new configuration key in the loader and schema. It does not ask anyone to edit the repository's own .ard/config.yaml, which is human-owned. Adopting a worker order in this repository stays a maintainer action.
