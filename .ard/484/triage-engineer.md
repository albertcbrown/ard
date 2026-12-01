---
role: engineer
status: done
attempt: 1
---
Adds unit tests in internal/closeout for ReviewPassed, Sanitize and the adapter's Commit method, with no change to behaviour. The Commit tests cover only the error paths, since the success paths need a real git repository. Size S, risk low.

## Open issues
- The adapter's success path (routing to a real committer) is not covered, because it needs git. The scanner may keep the finding open for the statements that run only on success.
