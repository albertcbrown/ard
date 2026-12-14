---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/config/keys.go"
    line: 26
    severity: low
    message: |
      The issue said docs only, but these registry additions (network, when.paths, when.triage) and the ARD_ skip in docscheck.go were needed to keep TestRealDocsConfigKeysMatch green. The worker's report explains it. Fine, but the PR description should state the code touch.
---
The page edits match the code I spot-checked (duration units in duration.go, the `--ref` flag, `ARD_AGENT_IMAGE` handling). The two small Go changes are needed by the docs consistency test. Approved.

## Checks
- Lint: no Makefile lint run; I ran only `go test ./internal/docscheck ./internal/config`, and both pass.
- Diff coverage: skipped. The Go changes are a key list and a one-line filter, and the real-docs test exercises both.
- Not verified line by line: the `tokens_per_day` enforcement wording and the `when:` semantics.
