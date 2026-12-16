---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reported that the direct dependency github.com/spf13/pflag is one minor release behind. This is a narrow dependency upgrade in go.mod and go.sum with no planned change to behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version, check the release notes for changes that affect how the CLI parses flags, and set the test run (make lint test).
- worker engineer: upgrade the dependency, run go mod tidy and fix anything that breaks at compile time.

## Open issues
- This is a minor-version bump (v1.0.x to v1.1.0), not just a patch. pflag sits under the command-line flag parsing, so the plan should check that flag behaviour and help output stay the same. If the release changes them in a way users can see, a maintainer should decide whether to take it.
- Issues 1208, 1209, 1211 and 1212 are separate dependency bumps that also edit go.mod and go.sum, so their pull requests may conflict and need rebasing in turn.
