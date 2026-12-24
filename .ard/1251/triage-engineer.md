---
role: engineer
status: done
attempt: 1
---
Refreshed the existing plan against main and kept it: a cached Docker daemon check in the local executor with a typed unavailable error, a once-per-outage scanner skip that adds no failure, one reaper warning per outage, a build-output tail in build errors, and a `docker: unavailable` header segment. Corrections: the error type goes in `internal/executor/errors.go`, and the scanner case sits beside the existing skip case in `pipeline.go`. Size L, risk medium.

## Open issues
- Issues 1337, 1256 and 1319 name overlapping files (`internal/executor/local/*`, `docs/proposal.md`), so whichever lands second needs a rebase.
- The header wording `docker: unavailable` comes from the issue; the plan hides it at the narrowest widths and under the Kubernetes executor.
- If importing the scanner's redactor into the executor breaks package layering, the worker should use a small redactor local to the executor.
