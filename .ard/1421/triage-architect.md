---
role: architect
status: done
attempt: 1
---
The design serialises every fetch per local ref in the git package and adds an opt-in shared fetch that returns the SHA, which the triage gate, deps close-out and reviewer then read from. It retries a ref lock error once and says no ADR is needed.

## Open issues
- The design narrows the proposed reuse of a recently finished fetch: callers that must see the latest remote ask for a new one, and a missing plan or a mismatched PR head is rechecked before it is acted on. A burst can therefore make more than one fetch in those cases.
- The check of serve.log during a burst of issues has to be done by hand after merge.
