---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the direct dependency golang.org/x/tools is two minor releases behind. The project uses this module only in the architecture test (per .ard/TECH_STACK.md), so this is a narrow upgrade in go.mod and go.sum that needs only an engineering plan.

## Routing
- triage:engineer: confirm the target version works with the module's go directive, list the go.mod/go.sum changes and plan a run of the architecture test plus the full suite.
- worker engineer: perform the dependency upgrade. This role has network access to fetch the module.

## Open issues
- Other open scanner issues (the golang.org/x/sys, pflag, charmbracelet/x/ansi and doublestar upgrades) also edit go.mod and go.sum. Their branches may conflict, so they should land one at a time.
- Before v1, a minor bump of an x/ module can include API changes. The architecture test is the only consumer, so it is the check that matters.
