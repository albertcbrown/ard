---
role: engineer
status: done
attempt: 1
---
Adds a fail-closed PII pass (email, phone, IP, with an allow-list) to the shared redactor and runs scanner job logs through the close-out redactor on disk at job end. The worker PR body and summary and scanner `issue.md` get the PII pass too, so no ard log or log-derived text reaches the repository unredacted.

## Changes
- `internal/redact/pii.go` (new): line-by-line PII pass with the placeholders `<email>`, `<phone>` and `<ip>`. Allow-list: `noreply@github.com`, `noreply@anthropic.com`, `@users.noreply.github.com`, loopback and unspecified IPs. A line over 1 MiB, a bad allow entry or a cancelled context is an error. `redact.go`: new `Options.PII`, applied in `Log` and `Text` before the scan, with no leftover temp files on failure.
- `internal/closeout/paths.go`: `JobRedactor` turns the PII pass on. Policy call: git-log author emails count as PII.
- `internal/scanner/logredact.go` (new), `engine_exec.go`, `engine_job.go`: `ExecDeps.NewLogRedactor`; the deferred redaction runs after Cleanup. A flagged or failed log stays raw, with a `.unredacted` marker and a `scanner.log_unredacted` event carrying no finding text. `internal/servecmd/scanners.go` wires it to `closeout.JobRedactor`. `internal/reaper/retention.go` also removes the marker. The 7-day Prune already removes it, since it sits in the logs dir.
- `internal/scanner/pipeline.go`: `Pipeline.PII` (default on) is applied to every finding field after the guard. A PII hit in the fingerprint, or a pass failure, files nothing (scan-failed).
- `internal/worker/loop.go`, `run.go`: `Deps.PII` applied to the summary (PR body and commit message) and the fetched list.
- `docs/proposal.md`: both sections updated.

## Testing
`go test -race` over redact, closeout, scanner, worker, servecmd and reaper: all pass. New table-driven, offline tests: `TestPII`, `TestPIIFailsClosed`, redactor `Log` and `Text` with PII, `TestJobRedactorPII`, `TestRoleFileGetsPII`, `TestRedactRunLogs` (clean, flagged, error, nil), `TestRedactPIIFindings`, the worker summary and fetched test, and `TestEveryCommitPathRedacts` (AST check of `stageFile` callers, with a negative table).

## Open issues
- `make lint` stops on `gofmt -l` flagging `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately unparseable fixture I did not touch. `go vet` is clean.
- `make docs-check` could not run: `mkdocs` is not installed here.
- The scanner hook is tested through `redactRunLogs` with a real redactor, not a full `runJob` with a fake executor.
- No worker-side AST check was added (the plan said skip if not simple). The diff guard's `Scanner.Scan` in `internal/worker/facts.go` checks code, not log-derived text.
- Policy calls a maintainer may want to confirm: author emails count as PII; private and documentation IPs are redacted.
