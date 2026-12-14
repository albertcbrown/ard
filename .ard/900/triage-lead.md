---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part A of the issue detail page split covers only controller-side data. It adds a full per-issue job query served through the job source, puts the author and PR in the issues cache and snapshot, and exposes closed-issue facts from the closed cache with an out-of-window flag. Nothing in the UI changes, so the engineer can plan it directly.

## Routing
- triage:engineer: implementation steps across state, snapshot, the issues cache and the job source, plus the test plan (many jobs, retries, running job, closed issue, GitHub fake).
- worker engineer: Go code change with unit tests; no new per-tick GitHub calls.

## Open issues
- Only the engineer triage role exists in this repository. The change touches several packages and stored cache data, which would normally go to an architect, so the engineer's plan should cover how the cache and snapshot change.
- The epic sequences this as the first of five parts. Later parts (B to E) depend on it. Part A has no dependency on the key-map work, so it can start now.
