---
role: engineer
status: done
attempt: 1
---
Moves the owner-specific Gate 2 runbook out of the published site into docs/runbooks/, marks it historical, and removes or repoints every link to it.

## Changes
- docs/runbooks/gate-2-runbook.md (moved from docs/site/operations/): added a "Historical" note at the top.
- mkdocs.yml: removed the runbook nav entry.
- docs/site/operations.md: removed the "Runbooks" section, since the target is no longer in the site and the page is owner-specific.
- docs/proposal.md (Rollout): link now points to runbooks/gate-2-runbook.md.

## Testing
Ran `go test ./internal/docscheck/...`: pass. A grep for the old path finds no remaining references. mkdocs was not run (not installed here).
Secrets check: the file holds identifiers (App ID, installation ID, key file path, 1Password item names), no key, token or PEM text.
Audit check: the audit is right that the `--loops` example is stale. `knownLoops` in internal/servecmd/serve.go also has reviewfix, merger, prwatch, janitor, budget, notify, digest, approvals and mirror. I left the example as a historical record and said so in the note.

## Open issues
None.
