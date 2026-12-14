---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found unchecked fmt.Fprintf error returns in one file of the labelsync package. The fix stays inside that file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose how to handle the write errors at the three reported lines (return them or discard them explicitly, following the package's conventions) and confirm that make lint test passes.
- worker engineer: small code change in internal/labels/labelsync/cmd.go.

## Open issues
- Sibling lint issues 1024 and 1025 report the same errcheck rule in other packages. A shared approach across all three would keep the fixes consistent, but none of them depends on another.
