---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a .NET (NuGet) outdated-direct-dependency check to the built-in lts scanner, reusing the shared outdated.jq contract that the Go stage already landed. The work stays inside the lts scanner role, its tests, fixtures and the proposal paragraph, so only the engineer triage role is needed before the engineer worker implements it.

## Routing
- triage:engineer: plan parsing of project files and central package management without running MSBuild, the NuGet flat-container queries, pre-release filtering, severity, fail-closed paths and recorded-response fixtures.
- worker engineer: scanner change in internal/roles/scanners/lts with fixture tests and the docs/proposal.md update; it has network access for capturing NuGet fixtures.

## Open issues
- Sibling language stages (#878 to #883) edit the same scanner script, Dockerfile, test file, CAPTURE.md and proposal paragraph, so expect merge conflicts; landing them one at a time avoids rework.
- Parsing XML project files may need a new tool in the scanner image; if so it must be pinned by version and checksum, which the engineer plan should settle.
- The live copy under .ard/scanners/lts/ is protected and must be updated by a maintainer in a separate PR after merge.
