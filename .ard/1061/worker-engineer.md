---
role: engineer
status: done
attempt: 1
---
Explicitly discards the unchecked error returns that errcheck reported in internal/setupcmd (output writes and Close calls), with no change in behaviour or output text.

## Changes
- keyfile.go, convert.go, createapp.go: error-path Close calls use `_ = f.Close()`, and deferred body closes use `defer func() { _ = resp.Body.Close() }()`.
- cmd.go, createapp.go, report.go, setup.go: CLI output writes become `_, _ = fmt.Fprintf/Fprintln(...)`.
- cmd_test.go, createapp_test.go: Close calls on files, pipes and response bodies discard the error explicitly.

## Testing
The previous run's `make test` failed in other packages (committer, merger, servecmd, worker) that this change does not touch. `internal/setupcmd` passed in that run. The failures look environmental: the worker test failed with "the diff guard could not run". Rerunning the worker test here failed on a missing temp dir. golangci-lint could not run here either (export-data errors for the runtime package), so I could not confirm a clean lint locally.

## Open issues
- Failures in internal/committer, internal/merger, internal/servecmd and internal/worker are unrelated to this change; the sandbox could not rerun them, so I did not investigate further.
