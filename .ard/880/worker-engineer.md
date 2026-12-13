---
role: engineer
status: done
attempt: 1
---
Adds a Ruby stage to the built-in lts scanner's outdated-dependency check. It parses each Gemfile.lock as text (the Gemfile and bundle are never run), queries rubygems.org for each direct gem's latest version, and reuses the shared outdated.jq.

## Changes
- scanners/lts: new gemlock.jq (direct gems, current versions, git/path skips, private-source failure) and rubygems.jq (latest comparison, major and blocked flags); scan gains the Gemfile.lock section with fail-closed curl handling.
- Fixtures and tests: Rails app lockfile, recorded rubygems.org responses, CAPTURE.md and regen updates, lts tests.
- docs/proposal.md: lts paragraph and scanner table row.
- internal/initcmd/initcmd_test.go: the starter tree list now includes the two new lts files, gemlock.jq and rubygems.jq.

## Testing
The previous run failed in TestInitOpensPR: the init tree contains the new lts files gemlock.jq and rubygems.jq, but the expected starterTree list did not. I added both names to that list. `go test ./internal/initcmd` now passes. The other packages passed in the failing run.

## Open issues
- `go vet` prints a parse error for internal/roles/testdata/docs/skips/src/_x.go. It is not part of this change and did not fail the run.
