---
role: engineer
status: done
attempt: 1
---
Adds a cached Docker daemon check to the local executor and a typed unavailable error, which scanners skip once per outage without counting a failure and the reaper warns about once, plus a build-output tail in build errors and a `docker: unavailable` header segment. The plan has eight steps and tests with a fake docker binary. Size L, risk medium.

## Open issues
- Issues 1226 and 1236 edit overlapping files (the snapshot, header and scanner pipeline; `internal/executor/local/docker.go`), so whichever lands second needs a rebase.
- The header wording `docker: unavailable` is taken from the issue; the plan hides it at the narrowest widths and under the Kubernetes executor.
- Step 3 needs a redactor for build output; if reusing the scanner's would break package layering, the worker should use the executor's own redaction set.
