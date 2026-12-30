---
role: lead
status: needs-human
attempt: 1
---
The request is clear. Its core is a change to the release and versioning workflows under .github/workflows, and agents may not change files under .github/, so a maintainer has to make or approve that part before anything is routed.

## Routing
None.

## Open issues
- The essential changes are in .github/workflows/release.yml and .github/workflows/version.yml: the archives and checksums no longer depend on the tap token, the release is created as a draft and published only after the assets are attached, and a smoke step is added. Agents may not edit .github/. Being a protected merge path does not lift that limit. A maintainer should make the workflow changes by hand.
- The rest could go to ard as a separate issue once the workflow design is settled: GoReleaser settings in .goreleaser.yaml (skip the cask when there is no token, keep existing releases) and doc updates to docs/site/install.md, docs/runbooks/release.md and docs/proposal.md. Open issue #1416 also touches docs/site/install.md and docs/proposal.md, so those edits should be sequenced with it.
- The backfill dispatch and the Homebrew tap checks are owner actions on GitHub. Per the comments, releases that are already published are immutable and cannot get binaries.
