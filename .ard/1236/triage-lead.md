---
role: lead
status: blocked
attempt: 1
---
The request is clear: add a per-scanner exclude list to the configuration, validate it, pass it to executable scanners through an environment variable, and have the cve scanner use it. It builds on the exclusion code from issue #1228, which has not landed yet, so planning waits until that work merges.

## Routing
None while blocked. Once #1228 merges, the expected routing is:
- triage:engineer: steps across internal/config (new key, validation, resolved golden file), the scanner executor (environment variable), the cve scan script and merge.jq, plus the docs.
- worker engineer: code, tests and docs change.

## Open issues
- Waits for #1228. The cve scan script does not yet skip .ard, .worktrees or .claude/worktrees, and this issue's defaults and script changes assume that it does.
- The plan must decide whether LLM scanners honour the key or whether setting it on one is a config error.
- No change to .ard/config.yaml or .ard/scanners/ is allowed. A maintainer sets the key after the PR merges.
