---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is part 1 of the mirror work. It adds conditional GETs (ETag and 304 handling) to the GitHub transport, plus a delta issue listing and an ETag-aware open-PR listing on the Reader interface, and request counters. Everything stays inside internal/github, including its fake and the conformance suite, with one sentence added to docs/proposal.md. Existing callers see no change. The project has no architect or product roles, so the engineer plans it alone.

## Routing
- triage:engineer: plan the ETag store in the retry transport, the new Reader methods (delta issue listing and open PRs) across the HTTP client, the fake and clienttest, the REST, search and 304 counters, and offline tests.
- worker engineer: Go change in internal/github with unit tests, plus the docs/proposal.md sentence.

## Open issues
- The change adds methods to the public Reader interface. Every implementation of Reader and every wrapper around it outside internal/github must still compile, for example the caching reader in internal/servecmd. The engineer should list them in the plan.
- The design asks someone to check whether 304 responses count against the primary and secondary rate limits. That check is a research note and does not block this part. If the worker cannot confirm it from GitHub's documentation, it should be recorded as an open question rather than assumed.
