---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/site/install.md"
    line: 10
    severity: low
    message: |
      The `jq` requirement is loosely supported. The jq uses I found are in Docker-based roles (lts, security-review) and in test regen scripts, not in host-subprocess roles. Check that "roles that run as host subprocesses without Docker and call it" names a real case, or reword it.
---
The change reorders install.md as plan.md describes. Build from source comes first, Homebrew is marked unavailable (#177), `gh`, `gitleaks` and `jq` are listed as optional, and the Guardrails link is added. Approved.

## Checks
- Lint: no repository lint entry point applies to a docs-only change. I ran `go test ./internal/docscheck/...` and it passed.
- `make docs-check` (mkdocs strict build) was not run. I checked the anchors by hand: `configuration.md#redaction` matches the `## Redaction` heading, `getting-started.md` exists, and `docs/proposal.md` has a `## Guardrails` heading at line 564.
- Diff coverage: skipped; the change adds no code.
