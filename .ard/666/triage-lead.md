---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is one slice of the command-center rework from issue 664. It adds the shared frame, the view switcher, the redraw key, the full-screen help and the Running used/max heading to the `ard serve` terminal UI, threads the version into `ui.New`, and adds golden and key tests. The work stays in `internal/ui`, with a small change in `cmd/ard/main.go` and a docs paragraph, so the engineer can plan it on its own.

## Routing
- triage:engineer: plan the fit step, the view field and key handling, frame and help rendering, the version plumbing from `resolveVersion` through `runWithUI`, the golden, shrink and key tests, and the `docs/proposal.md` update.
- worker engineer: the code change in `internal/ui` and `cmd/ard`, with tests.

## Open issues
- This repository has only the engineer triage role, so no product, design or documentation roles review the user-visible terminal changes or the docs edit.
- The help mockup lists keys and panels that the UI may not have yet. It also shows a glossary that the issue defers to later work. The worker should list only keys that exist plus the new view and redraw keys, and leave the rest to the follow-up view issues.
- Keep the PR to this slice. The five views themselves are separate issues that build on this one.
