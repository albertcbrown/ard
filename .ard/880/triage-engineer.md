---
role: engineer
status: done
attempt: 1
---
Adds a Ruby stage to the built-in lts scanner. It parses each Gemfile.lock as text (no Gemfile evaluation, no bundle), asks rubygems.org for the latest version of each direct gem, and reuses the shared outdated.jq. Size M to L, risk medium-low.

## Open issues
- The worker must record five rubygems.org responses for the fixtures (it has network access). The publisher offers no checksum file, so the diffs need a hand review.
- A lockfile does not record Gemfile groups, so dev and test gems listed under its DEPENDENCIES section are reported too.
- Sibling stages (#878, #879, #881–#884) edit the same scan script and docs paragraph, so merge conflicts are likely.
- The live copy under .ard/scanners/lts/ is protected; a maintainer copies the built-in role after merge.
