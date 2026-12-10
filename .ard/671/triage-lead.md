---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center epic (issue 664) adds view 2, "Pipeline by stage", to the `ard serve` terminal UI. It builds on work already on main: the shared frame and view switcher (PR 686), loop countdowns (PR 687), cost and ETA data (PR 688) and open-issue state (PR 689). The change belongs in `internal/ui` and comes with golden and key tests. This repository has one triage role, the engineer, so the engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: plan the stage columns, the 140/100 breakpoints, the narrow stage strip with `h`/`l`, the `j`/`k`/`enter` behaviour, the ASCII fallback, and the 80x24, 120x40 and 160x45 goldens with idle and busy fixtures. The plan must use the frame's existing size and width assertions.
- worker engineer: change to the UI code and its tests in `internal/ui`.

## Open issues
- The repository has no designer or product-manager triage role, so the issue's frames are the only design input. The plan should treat them as the target layout.
- The epic splits into several view issues that all edit `internal/ui`. If they run at the same time, their PRs may conflict in the view switcher and the key handling. The issue asks to keep this PR to view 2 only.
