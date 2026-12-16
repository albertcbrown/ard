---
role: engineer
status: done
attempt: 1
---
Adds a per-source osv-scanner summary and an excluded-findings line to the cve scan script's stderr, and new table-driven integration tests (direct and in Docker) with run-time vulnerable fixtures for npm, Python, Ruby, Java and Rust, plus negative cases under excluded directories. It also adds a Makefile target and doc updates. Size L, risk low to medium.

## Open issues
- Overlaps with open issues 1228 and 1236, which change the same scan script and exclusion rules; whichever lands second must rebase, and the excluded line must follow the final rules.
- osv-scanner's JSON may list only vulnerable packages, so the worker must check where true per-source package counts come from; the plan describes a fallback.
- Advisory ids and package names for each fixture must be confirmed against the live tool by the worker.
- A maintainer must copy the new scan script into .ard/scanners/cve/, and running these tests in CI needs .github/ changes (follow-up).
