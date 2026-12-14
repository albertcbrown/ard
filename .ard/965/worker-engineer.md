---
role: engineer
status: done
attempt: 1
---
Shows agent logs as a Claude Code-style transcript by default, with a controller-output section for plain lines; the `v` key cycles transcript, parsed and raw. This round resolves the merge conflict with main.

## Changes
- Agent displayers (claude, kimi) and shared display types: full bodies and inputs, plain and malformed line kinds, a done footer.
- UI: new transcript renderer, three-mode log view, updated marker, help and key descriptions.
- Fixtures, goldens and tests for the above; docs/proposal.md bullets.
- docs/site/keys.md: the `raw_log` rows now describe the three-way cycle (the key table moved there from configuration.md on main).

## Conflicts
- docs/site/configuration.md: kept main's version (the key table moved to keys.md, with a link) and dropped the branch's edit to the table there. I carried the `raw_log` description change into docs/site/keys.md.

## Testing
Ran `go test ./internal/docscheck/ ./internal/ui/`; both pass. The docs key-table check had failed until keys.md matched the registry description. I did not rerun the full suite.

## Open issues
None.
