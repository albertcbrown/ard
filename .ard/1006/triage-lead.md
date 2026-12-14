---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found unchecked error returns in the jobpost package: two in production code and several in its tests. The fix stays inside one package and changes no behaviour or interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide how to handle each unchecked return (check and fail the test, wrap the deferred Close, or ignore it on purpose) and confirm that make lint test passes.
- worker engineer: small code change in internal/jobpost/post.go and post_test.go.

## Open issues
- Issues 1005 and 1007 are sibling errcheck findings in other packages. They don't overlap with this one and can go ahead separately.
