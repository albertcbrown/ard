---
role: engineer
status: done
attempt: 1
---
Refreshed against current main; the existing plan still holds. It adds an ETag store and request counters to the retry transport, and adds delta issue listing and ETag-aware open-PR listing to the Reader interface, the HTTP client, the fake and the conformance suite, plus one proposal sentence. Size M, risk low to medium because every GET passes through the transport change.

## Open issues
- Besides HTTP and the fake, the test wrappers in internal/prwatch/harness_test.go and internal/servecmd/hold_test.go define ListPRs; the worker should confirm with a full build that they embed Reader and still compile.
- Whether 304 responses count against primary or secondary rate limits is unverified; record it as an open question unless GitHub's documentation confirms it.
- The worker must check how go-github surfaces a 304 and handle it explicitly.
