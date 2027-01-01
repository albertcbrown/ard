---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner found that the direct Go dependency gopsutil v4 is one patch release behind. Moving from v4.26.11 to v4.26.12 only touches go.mod and go.sum and changes no API, so the engineer alone plans it.

## Routing
- triage:engineer: confirm v4.26.12 is the right target, write the go get and go mod tidy steps, and name the test run (make lint test).
- worker engineer: make the patch-level upgrade in go.mod and go.sum. The worker has network access, so it can fetch the module.

## Open issues
- Several open stdlib CVE issues also edit go.mod, so whichever merges second may hit a small go.mod/go.sum conflict. Neither depends on the other.
