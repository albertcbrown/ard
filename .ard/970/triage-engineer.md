---
role: engineer
status: done
attempt: 1
---
Adds an ETag store and request counters to the retry transport, plus delta issue listing and ETag-aware open-PR listing on the Reader interface, the HTTP client, the fake and the conformance suite, and one proposal sentence. The plan has six steps with offline tests. Size M, risk low to medium because every GET passes through the transport change.

## Open issues
- Only HTTP and the fake implement Reader; the caching reader in servecmd embeds it, so it should compile unchanged.
- Whether 304 responses count against primary or secondary rate limits could not be verified here. The worker should record it as an open question unless GitHub's documentation confirms it.
- The worker must check how the go-github client reports a 304 and handle it explicitly.
