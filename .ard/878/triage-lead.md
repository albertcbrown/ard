---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds the JavaScript/TypeScript stage of the lts scanner's outdated direct dependencies check (npm, pnpm, yarn, bun). The Go stage that provides the shared parts has already landed, so this can start now. The work stays inside the built-in lts scanner role, its fixtures and tests, and the proposal doc, so the engineer can plan it alone.

## Routing
- triage:engineer: plan the per-lockfile package manager detection, the parser that feeds the shared outdated.jq, the Dockerfile pins, the fixture-based tests per package manager and for workspaces, and the docs/proposal.md update.
- worker engineer: the scanner, test and docs change. The role has network access, which it needs to capture registry fixtures as CAPTURE.md describes. Unit tests must stay offline.

## Open issues
- Only the engineer triage role exists. No architect, designer or documentation-planner role is configured, so the engineer's plan also has to cover the docs/proposal.md change.
- The plan adds pinned Node.js tooling to internal/roles/scanners/lts/Dockerfile. Depending on how the protected Dockerfile glob in .ard/config.yaml matches nested paths, the PR may wait for a human approval.
- Sibling stages (issues 879 to 884) also edit the same scan script, Dockerfile and proposal paragraph, so expect merge conflicts if they run in parallel.
- After merge, a maintainer has to copy the built-in role into .ard/scanners/lts/ in a separate PR.
