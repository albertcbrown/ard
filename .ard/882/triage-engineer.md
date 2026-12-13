---
role: engineer
status: done
attempt: 1
inputs:
  - path: internal/roles/testdata/lts/crates/serde
    provider: worker
    url: https://index.crates.io/se/rd/serde
  - path: internal/roles/testdata/lts/crates/rand
    provider: worker
    url: https://index.crates.io/ra/nd/rand
  - path: internal/roles/testdata/lts/crates/log
    provider: worker
    url: https://index.crates.io/3/l/log
  - path: internal/roles/testdata/lts/crates/cc
    provider: worker
    url: https://index.crates.io/2/cc
  - path: internal/roles/testdata/lts/crates/tokio
    provider: worker
    url: https://index.crates.io/to/ki/tokio
---
Adds a Cargo stage to the built-in lts scanner. yq parses Cargo.toml and Cargo.lock, new jq programs pick the direct dependencies and compare versions, and curl reads the crates.io sparse index, with no cargo binary and no new pinned tool. The plan has seven steps, offline fixture tests, and a docs update. Size L, risk low to medium.

## Open issues
- The crates.io index publishes no checksum file, so the recorded fixtures have no verification source. The worker records the capture date and URL in CAPTURE.md and reviews each file by hand.
- Sibling lts issues edit the same scan script, tests, CAPTURE.md, Dockerfile and proposal, so expect merge conflicts. Landing them one at a time avoids that.
- Dependencies from an alternate registry fail the whole run, per the shared fail-closed rule, rather than being skipped.
