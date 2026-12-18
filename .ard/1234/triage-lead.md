---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Two changes to the bundled cve scanner. First, its scan script writes a per-source osv-scanner summary and a count of excluded findings to stderr. Second, new integration tests, run directly and in Docker, build vulnerable fixtures for each ecosystem at run time, and the change adds a Makefile target and doc updates. The work stays inside the cve scanner, its tests, the Makefile and the docs, so the engineer can plan it alone.

## Routing
- triage:engineer: implementation steps for the stderr summary in internal/roles/scanners/cve/scan, the table-driven integration and Docker tests, the negative cases, the make target and the docs/site and docs/proposal.md edits.
- worker engineer: script, test, Makefile and docs change. The new tests need network access to run osv-scanner, and this worker has network access.

## Open issues
- Overlap with open issues 1228 (skip .ard/ and nested checkouts) and 1236 (configurable exclude list). Both change the same scan script and its excluded-path handling. Whichever lands second will need a rebase, and the excluded-paths line should match the final exclusion rules.
- The issue keeps .ard/scanners/ out of scope. After merge, a maintainer must copy the new scan script into .ard/scanners/cve/ by hand.
- Running these integration tests in CI would mean changing .github/, which humans own. That is a follow-up for a maintainer.
