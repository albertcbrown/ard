---
role: engineer
status: done
attempt: 1
---
Adds a NuGet outdated-direct-dependency check to the lts scanner: project files and Directory.Packages.props are parsed with the pinned yq (no MSBuild, no restore), latest stable versions come from the NuGet flat container, and findings reuse the shared outdated.jq.

## Changes
- scanners/lts: new nuget.jq and nugetlatest.jq, NuGet step in scan (id whitelist, fail closed on any registry or parse failure).
- internal/roles/lts_test.go and testdata/lts/nuget: recorded flat-container responses, golden and end-to-end tests; CAPTURE.md, regen.sh.
- docs/proposal.md: lts table row and paragraph.
- internal/initcmd/initcmd_test.go: the expected `ard init` file tree now lists nuget.jq and nugetlatest.jq.

## Testing
The previous run failed only in TestInitOpensPR: the expected file list of the init tree lacked the two new embedded role files. Added them to the list; `go test ./internal/initcmd` passes. The roles package and all other packages passed in the earlier full run.

## Open issues
None.
