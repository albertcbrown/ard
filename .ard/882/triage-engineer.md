---
role: engineer
status: done
attempt: 1
---
Refreshes the plan for the Cargo stage of the lts scanner against main, where the Ruby, Python and Java stages now exist. Cargo.toml and Cargo.lock are read through yq, two new jq programs compare against the crates.io sparse index fetched with curl, and no cargo binary or new pinned tool is needed. Size L, risk low to medium.

## Open issues
- The crates.io index publishes no checksum file, so the recorded fixtures have no verification source. The worker records the capture date, URL and a hash in CAPTURE.md and reviews each file by hand.
- Sibling lts issues (883, 884) edit the same scan script, tests, CAPTURE.md and proposal, so expect merge conflicts. Landing them one at a time avoids that.
- A dependency from an alternate registry fails the whole run, per the shared fail-closed rule, rather than being skipped.
