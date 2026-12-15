---
role: engineer
status: done
attempt: 1
---
Discards the unused error from the second peekRole call in the worker's round function, which clears the ineffectual-assignment finding without changing behaviour. The plan was rechecked against current main, where the errcheck fix for the same package has already landed. Size S, risk low.

## Open issues
None.
