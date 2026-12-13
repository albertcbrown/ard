---
role: engineer
status: done
attempt: 1
---
Adds npm, pnpm and yarn classic outdated-dependency checks to the built-in lts scanner through a new npm.jq normaliser, a scan section with scripts disabled and caches in the temp dir, pinned tools in the Dockerfile, fixture tests and a proposal update. Size L, risk medium because it runs package managers on untrusted repositories.

## Open issues
- Whether the outdated commands work without node_modules must be checked with the pinned versions; the plan names a lockfile-plus-registry fallback if not.
- Yarn berry and bun are skipped with a stderr line, as bun cannot be pinned simply.
- Sibling issues 879 to 884 edit the same scan script, Dockerfile and proposal paragraph, so expect merge conflicts.
- The live copy under .ard/scanners/lts/ needs a maintainer's separate PR after merge.
