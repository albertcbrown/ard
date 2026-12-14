---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: the NuGet check parses project files and the central package props file with the already pinned yq, queries the NuGet flat container, and reuses the shared outdated.jq, with recorded-response fixtures and the proposal update. Size L, risk medium-low. This refresh adds the fixture regeneration script, the per-file record rows and the header comment updates.

## Open issues
- The sibling stages that edit the same scan script, test file, CAPTURE.md and proposal paragraph have now landed, so a rebase may still be needed.
- Package ids from the repo reach a URL, so the plan whitelists them strictly; the worker should keep that check.
- NuGet publishes no checksum for index listings, so fixtures are reviewed by hand.
- The live copy under .ard/scanners/lts/ must be updated by a maintainer in a separate PR after merge.
