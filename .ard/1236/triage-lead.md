---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The exclusion code from issue 1228 is now in the starter cve scan script, so this issue is no longer blocked. It adds a per-scanner exclude list to the configuration, with validation in internal/config, and passes the list to executable scanners through an environment variable. The cve scan script and merge.jq then use it, and the docs are updated. The engineer is the only triage role this repository has, so its plan covers all of that.

## Routing
- triage:engineer: steps across internal/config (new key, validation, resolved golden file), the scanner executor (environment variable), the cve scan script and merge.jq, the tests and the two docs pages.
- worker engineer: code, tests and docs change. It has network access if osv-scanner flag behaviour needs checking.

## Open issues
- The plan must decide whether LLM scanners honour the key or whether setting it on one is a config error, and it must say which.
- Issue 1234 also changes internal/roles/scanners/cve/scan and docs/proposal.md, so the two PRs may conflict if they run at the same time.
- No change to .ard/config.yaml or .ard/scanners/ is allowed. The PR should say what a maintainer would set, and a maintainer sets the key after merge.
