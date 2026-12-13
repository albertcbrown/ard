---
role: engineer
status: done
attempt: 1
inputs:
  - path: internal/roles/testdata/lts/nuget/newtonsoft.json.json
    provider: worker
    url: https://api.nuget.org/v3-flatcontainer/newtonsoft.json/index.json
  - path: internal/roles/testdata/lts/nuget/serilog.json
    provider: worker
    url: https://api.nuget.org/v3-flatcontainer/serilog/index.json
  - path: internal/roles/testdata/lts/nuget/xunit.json
    provider: worker
    url: https://api.nuget.org/v3-flatcontainer/xunit/index.json
---
Adds a NuGet outdated-direct-dependency check to the lts scanner. Project files and Directory.Packages.props are parsed with the already pinned yq (no MSBuild, no new tool), versions come from the NuGet flat container, and findings reuse the shared outdated.jq. Size L, risk medium-low.

## Open issues
- Sibling stages (#878, #879, #881) edit the same scan script, test file, CAPTURE.md and proposal paragraph, so expect conflicts; landing one at a time avoids rework.
- Package ids from the repo reach a URL, so the plan whitelists them strictly; the worker should keep that check.
- The live copy under .ard/scanners/lts/ must be updated by a maintainer in a separate PR after merge.
