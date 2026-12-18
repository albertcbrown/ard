---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against current main: the scan script gains a per-source osv-scanner summary and an excluded-findings line on stderr, and new table-driven integration tests (direct and Docker) build vulnerable fixtures per ecosystem at run time, with negative cases, a Makefile target and doc updates. Size L, risk low to medium.

## Open issues
- The nested-checkout exclusion work has landed, so the plan now builds on its exclusion list; the still-open configurable exclude list issue edits the same script, and whichever lands second must rebase.
- osv-scanner's JSON may list only vulnerable packages, so the worker must check where true per-source package counts come from; the plan gives a fallback.
- Advisory ids and package names per fixture must be confirmed against the live tool by the worker.
- A maintainer must copy the new scan script into .ard/scanners/cve/, and running these tests in CI needs .github/ changes (follow-up).
