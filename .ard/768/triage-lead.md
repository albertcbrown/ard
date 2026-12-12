---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a CPU-share reading for the ard controller and its running agent jobs to the command center. It covers process trees on the local executor and containers under Docker, and appears on the Host screen, in the Running box and in the wide header. The work builds on the existing hoststat sampler from #765, so it can start now. Only the engineer triage role exists, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: plans how the sampler reads per-process and per-container CPU through the executor without blocking the UI. Also covers the layout of the Host screen, the Running column and the header, the fake-probe table tests and goldens, and the docs/proposal.md update.
- worker engineer: Go change across hoststat, the executors, snapshot and ui packages, with tests and the design-doc update.

## Open issues
- The change touches several packages (hoststat, executor, snapshot, ui) and changes user-visible output. No architect, product-manager or designer triage role exists, so the engineer's plan has to cover those concerns.
- TECH_STACK.md (Dependency rules) forbids CGO. The gopsutil process sub-package must be confirmed CGO-free on darwin before it is used. If it is not, the plan needs another approach.
