---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds host CPU, memory and disk-free meters with colour thresholds to the `ard serve` command-center header, using the header design the owner chose in the comments. The owner's decisions settle the design, the new dependency and the thresholds, so the engineer can plan the implementation directly.

## Routing
- triage:engineer: implementation steps for a new host-stats sampler package behind a probe interface, the header rework in `internal/ui` across width bands, thresholds with hysteresis, ASCII and no-colour markers, the k8s no-meter rule, plus tests and docs. It is the only triage role in this repository; the product, architecture and design questions were answered in the owner's comment.
- worker engineer: Go code change in `internal/ui` and a new package, with unit tests and doc updates. It has network access to fetch the approved module.

## Open issues
- The issue body still carries the "not ready" banner and the full multi-design proposal. The owner's comment says it is ready and picks Design B with changes. The plan must follow the comment's decisions wherever they differ from the body, for example the `?` yellow marker, the clock format, keeping spend and limits, and the disk rule for 1 TiB and larger volumes.
- This adds a new module (gopsutil v4, limited to the approved subpackages). The owner approved it, but `.ard/TECH_STACK.md` does not list it yet. The owner said a separate human PR will record it, so the worker should not edit that file.
- The clock format depends on whether the zone formatter from a related issue has landed. The engineer should check this when planning.
