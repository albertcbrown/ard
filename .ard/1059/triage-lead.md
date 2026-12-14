---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns (errcheck) in one package, internal/servecmd, across a set of production and test files. This is a narrow cleanup with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide per call site whether to handle, return, log or explicitly discard the error, and confirm that the lint and test run is clean.
- worker engineer: code change within internal/servecmd, checked by make lint test.

## Open issues
- The sibling scanner issue for the same lint group in internal/servecmd covers a different set of files (rebuild_test.go, scannerinfo.go, serve.go, serve_test.go, uilog.go, uilog_test.go). It is not a duplicate, but the two pull requests touch the same package. A maintainer may want to land them one after the other to avoid merge conflicts.
- Some findings are in production paths, such as the deferred Close/Release calls in rebuild.go and reaping.go and the RemoveAll in clone.go. The plan should keep current behaviour there and avoid turning cleanup failures into new hard errors unless that is intended.
