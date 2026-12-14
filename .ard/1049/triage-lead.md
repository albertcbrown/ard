---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The issue asks for two things. First, a build-tagged check plus a make target that builds every role Dockerfile. Second, per-scanner tracking of consecutive failures, shown in the command center, on the dashboard and in the log. The change touches several packages and the docs but no protected paths, so the engineer plans it and the engineer worker implements it. The only triage role in this repository is the engineer.

## Routing
- triage:engineer: plan both parts. Part A is a docker build test behind a build tag, a make target and a clean skip when docker is absent. Part B is a per-scanner failure counter, the UI for the scanner list, scanner page and dashboard warning, the failing and recovered log events, goldens and docs. The engineer also decides whether to split the work in two.
- worker engineer: Go code, tests, Makefile and docs changes.

## Open issues
- The issue explicitly leaves CI out of scope. After merge, a human must wire the new make target into a CI job under the protected .github/ or Jenkinsfile paths.
- The work is large. It touches the roles package, the scanner loop, the stored scanner state, the UI and docs/proposal.md. Splitting it into a build-check part and a visibility part may be worth it.
- Possible overlap with open issue 1041, which also edits docs/proposal.md and internal/ui. Expect merge conflicts there, not a dependency.
