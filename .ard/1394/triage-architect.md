---
role: architect
status: done
attempt: 1
---
Narrows the parent operator design to the event feed: a new internal package run by the command center, with a restart-safe cursor, redaction before writing, a tier table and one new config key, `operator.wake`. The section names the affected modules and says no ADR is needed.

## Open issues
- The dock pane is not on the default branch, so unless it lands first this slice adds no visible output. Whichever of the two lands second has to connect the feed to the pane, and the dock slice should say so.
- The no-gap, no-duplicate guarantee covers the stored event log only. Mirror changes and log warnings are best effort and are lost while serve is down.
- A record that the secret scan flags, or that cannot be redacted, is dropped on purpose and only logged.
- Wake batching and rate limits are left to the agent slice, since nothing wakes yet.
