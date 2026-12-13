---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a Ruby stage to the outdated-dependency check of the built-in lts scanner. It reads the gems listed in each Gemfile.lock and looks up their latest versions on rubygems.org. The shared outdated pipeline from the Go stage (outdated.jq, #877) is already on main, so this work can start now. It stays inside the built-in role, its tests and fixtures, and docs/proposal.md, so engineer is the only triage role needed.

## Routing
- triage:engineer: plan the Gemfile.lock parsing (the DEPENDENCIES section for direct gems, the specs for current versions, skipping git and path sources), the rubygems.org lookup with fail-closed handling, severity by major version, recorded fixtures for a Rails app, and the proposal paragraph and table row update.
- worker engineer: scanner script and jq changes, fixture tests, docs update. This worker has network access, so it can record the rubygems.org responses for the fixtures.

## Open issues
- The issue prefers parsing the lockfile over running bundle outdated, which would evaluate the Gemfile as Ruby code. The plan should follow that, which may mean no new tool in the scanner image. Any new tool must be pinned in the built-in role's Dockerfile.
- The live copy under .ard/scanners/lts/ is protected and stays unchanged here. A maintainer copies the built-in role there in a separate PR after merge.
- The sibling language stages (#878, #879, #881–#884) all edit the same scan script and docs paragraph, so their PRs may conflict if they run at the same time.
