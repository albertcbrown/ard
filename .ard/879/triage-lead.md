---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds the Python stage of the outdated-direct-dependency check to the built-in lts scanner. It reads requirements, pyproject (PEP 621, Poetry, PDM, uv) and Pipfile manifests and their lockfiles, then compares versions with PyPI metadata. The shared parts from the Go stage are already on main (outdated.jq and the scan wiring in internal/roles/scanners/lts/), so this work can start now.

## Routing
- triage:engineer: steps for the Python manifest and lockfile parsers, the PyPI lookup (skipping pre-releases and yanked releases, PEP 503 names), the Dockerfile tool pins, recorded-fixture tests and the docs/proposal.md update.
- worker engineer: change to the scanner script, jq programs and tests under internal/roles/, with network access to record PyPI fixtures.

## Open issues
- Editing the built-in Dockerfile at internal/roles/scanners/lts/Dockerfile does not match the root-level Dockerfile protected-path entry, but a maintainer still has to copy the role to the protected .ard/scanners/lts/ in a separate PR after merge.
- The sibling stages (JavaScript, Ruby, Java/Kotlin, Rust, PHP, .NET) edit the same scan script and Dockerfile. Running them at the same time may cause merge conflicts.
