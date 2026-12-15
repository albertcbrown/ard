---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one ineffectual assignment in the worker package's round function: after the fetch retry, the second peekRole call sets an error value that nothing reads. The fix stays inside one function in one file and changes no behaviour, so only the engineer plans it.

## Routing
- triage:engineer: choose the smallest fix (for example, discard the unused error on the retry call), confirm that ineffassign no longer reports it, and name the test run.
- worker engineer: one-line code change in the worker package, checked with make lint test.

## Open issues
- Issue 1069 (errcheck findings in the same package) may edit the same file. The two fixes should not overlap, but they could cause a merge conflict if both land at the same time.
