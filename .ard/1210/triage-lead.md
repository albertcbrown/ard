---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is still a narrow bump of pflag from v1.0.9 to v1.1.0 in go.mod and go.sum. The open question that stopped the last three worker runs is now settled: a maintainer has accepted the new help format for bool flags. The engineer should re-plan so the worker expects the new help text instead of stopping on it.

## Routing
- triage:engineer: rewrite the plan to treat the new help format as expected. The plan should leave internal/cli code alone and list the docs and test expectations that quote the old help output and need updating.
- worker engineer: upgrade the dependency, run go mod tidy, update any quoted help output in docs or tests, and run make lint test.

## Open issues
- The previous plan told the worker to stop when help output changed, which is why the worker returned needs-human three times. The new plan must drop that stop condition for this specific change, or the worker will loop again.
- Several pages under docs/ mention bool flags such as --dry-run. Most likely only a few of them quote the full help output, and the engineer should confirm which ones do.
- Issues 1208, 1209, 1211 and 1212 also edit go.mod and go.sum, so their pull requests may need rebasing one after another.
