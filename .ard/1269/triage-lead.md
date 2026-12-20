---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Fixes two problems with ard's suggested dependency links. When an issue is approved, overlap and migration links that block it on unapproved issues get reversed or dropped. Overlap detection also ignores docs/site pages, the same way it already ignores docs/proposal.md. The change centres on internal/deps and the approvals watch, and engineer, the only triage role here, plans it.

## Routing
- triage:engineer: implementation steps for re-checking links when an issue is approved (through the effect layer, with one updated deps comment and no change to prerequisite, naming or human-added links), the docs/site ignore rule, the optional gate-wait log, table-driven tests with the GitHub fake, and the docs/proposal.md update.
- worker engineer: Go code change in internal/deps and the approvals path, with tests and a docs update.

## Open issues
- The change touches several places: the deps package, the approvals watch, the effect layer and possibly the gate. No architect role exists, so the engineer plan must settle how a link's origin (ard-set or human-added) is told apart, using issue_deps.
- The issue lets the plan choose between a fixed docs/site ignore and a configurable list. A configurable list would add a configuration key, which would also need documentation.
