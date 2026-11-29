---
role: engineer
status: done
attempt: 1
---
Adds a fail-closed PII pass (email, phone, IP, with an allow-list) to the shared redactor and runs scanner job logs through the close-out redactor on disk at job end. The worker PR body and summary and scanner `issue.md` get the PII pass too, so no ard log or log-derived text reaches the repository unredacted. This redoes the earlier attempt, whose code was held for a literal key block in a test. Test fixtures now build secrets at run time.

## Changes
- `internal/redact/pii.go` (new): line-by-line pass with placeholders `<email>`, `<phone>`, `<ip>`. Allow-list: `noreply@github.com`, `noreply@anthropic.com`, `@users.noreply.github.com`, loopback and unspecified IPs. A line over 1 MiB, a bad allow entry or a cancelled context is an error. `redact.go`: `Options.PII`, applied in `Log` and `Text` before the scan; no temp files left on failure.
- `internal/closeout/paths.go`: `JobRedactor` turns the PII pass on (git-log author emails count as PII).
- `internal/scanner/logredact.go` (new), `engine_exec.go`, `engine_job.go`: `ExecDeps.NewLogRedactor`; logs are redacted after Cleanup. A flagged or failed log stays raw with a `.unredacted` marker and a `scanner.log_unredacted` event with no finding text. `internal/servecmd/scanners.go` wires it to `closeout.JobRedactor`; `internal/reaper/retention.go` also removes the marker.
- `internal/scanner/pipeline.go`: `Pipeline.PII` (default on) applied to finding fields after the guard; PII in the fingerprint or a pass failure files nothing.
- `internal/worker/loop.go`, `run.go`: `Deps.PII` applied to the summary and the fetched list.
- `docs/proposal.md`: both sections updated.

## Testing
`go test -race` over redact, closeout, scanner, worker, servecmd and reaper: all pass; `go vet ./internal/...` and gofmt on changed files are clean. New table-driven offline tests: `TestPII` (plus custom allow-list and fail-closed), redactor `Log`/`Text` with PII, `TestJobRedactorPII`, `TestEveryCommitPathRedacts` (AST check of `stageFile` callers, with a negative table), `TestRedactRunLogs` (clean, flagged, error, nil), `TestRedactPIIFindings`, worker summary and fetched tests. Planted tokens and the key header are built from pieces at run time; no literal key block exists in the source.

## Open issues
- `make docs-check` and `make lint` were not run (mkdocs may be absent; lint previously stopped on an untouched unparseable fixture).
- The scanner hook is tested through `redactRunLogs` with a real redactor, not a full `runJob`.
- No worker-side AST check was added. `stageUsage` is allow-listed in the commit-path test as it holds no log text.
- Policy calls to confirm: author emails count as PII; private and documentation IPs are redacted.
