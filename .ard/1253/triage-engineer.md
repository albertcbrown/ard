---
role: engineer
status: done
attempt: 1
---
Adds a pure renderer and splicer for a marker-bounded summary section, plus a non-claiming `servecmd` loop that rewrites it in the status issue body only on change, at most every 5 minutes, through the effect layer so dry-run records it in the ledger. Docs updates are included. Size M to L, risk medium-low.

## Open issues
- The summary shows the host name on what may be a public issue; a maintainer should confirm that is wanted.
- The scanner-health rows carry the name and streak count only, so the scanner failure detail work in issue 1254 can add to them later.
- A new loop interval key would need `internal/config` changes; the plan reuses an existing interval to avoid that, and the worker should check.
