---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the doublestar glob library is one patch release behind (v4.10.7 to v4.10.9). This is a narrow patch-level upgrade of go.mod and go.sum with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version, the go get / go mod tidy steps and the test run. The protected-path glob tests in internal/config matter here because doublestar is the matcher behind them.
- worker engineer: dependency upgrade. This worker has network access, which it needs to fetch the module.

## Open issues
- The scanner labels this a regression of 1208, but it is not one. That issue's merged PR raised doublestar from v4.10.4 to v4.10.7, which go.mod still pins. The finding is a newer upstream release.
- Open issue 1295 also edits go.mod and go.sum, so one of the two branches may need a rebase.
