---
role: engineer
status: done
attempt: 1
fetched:
  - url: https://nodejs.org/dist/v26.13.1/node-v26.13.1-linux-x64.tar.xz
    date: 2026-12-13
    status: 200
    sha256: 5c063e46bab0fbc1c17cc445d7ff129cbdcd0471be6ed83b6ab864f8143bc864
    verified_by: https://nodejs.org/dist/v26.13.1/SHASUMS256.txt
    path: internal/roles/scanners/lts/Dockerfile
  - url: https://nodejs.org/dist/v26.13.1/node-v26.13.1-linux-arm64.tar.xz
    date: 2026-12-13
    status: 200
    sha256: 89e1853138db51e8b82d3e98ba9c0d3f2956a28e5e55ea1b7e12d25aae92d5dd
    verified_by: https://nodejs.org/dist/v26.13.1/SHASUMS256.txt
    path: internal/roles/scanners/lts/Dockerfile
  - url: https://github.com/pnpm/pnpm/releases/download/v12.24.0/pnpm-linux-x64.tar.gz
    date: 2026-12-13
    status: 200
    sha256: 1c67021e5203fb4c9cf11d9a4ade225417b299e6ef0316203e15b85cbe374585
    verified_by: none
    path: internal/roles/scanners/lts/Dockerfile
  - url: https://github.com/pnpm/pnpm/releases/download/v12.24.0/pnpm-linux-arm64.tar.gz
    date: 2026-12-13
    status: 200
    sha256: 25d9b8ba9f192fa645240f4070380db80ce69b329aebd2b10155683dbb3e10ff
    verified_by: none
    path: internal/roles/scanners/lts/Dockerfile
  - url: https://github.com/yarnpkg/yarn/releases/download/v1.22.22/yarn-v1.22.22.tar.gz
    date: 2026-12-13
    status: 200
    sha256: 88268464199d1611fcf73ce9c0a6c4d44c7d5363682720d8506f6508addf36a0
    verified_by: none
    path: internal/roles/scanners/lts/Dockerfile
---
Adds outdated direct JavaScript/TypeScript dependency checks (npm, pnpm, yarn classic) to the lts scanner, next to the Go and Ruby checks. This round records the fetched tool pins.

## Changes
- scanners/lts: `npm.jq`, `npmlock.jq`, scan step 7 for npm/pnpm/yarn; Dockerfile pins Node.js, pnpm and yarn classic by checksum.
- Fixtures in `testdata/lts/npm/`, `regen.sh`, tests in `lts_test.go`, docs in `docs/proposal.md`.
- `testdata/lts/CAPTURE.md`: new per-file table of fetched files (url, date, status, sha256, verification, path).

## Testing
No code changed this round, only CAPTURE.md and this report. Re-fetched Node.js `SHASUMS256.txt` and confirmed both tarball digests match the Dockerfile pins.

## Review findings
- CAPTURE.md fetched entries: fixed: `fetched:` list added here and per-file rows added to CAPTURE.md.
- CAPTURE.md yarn checksum: not changed: yarn publishes only GPG signatures, so `verified_by: none`; the sha256 is computed from the download.
- CAPTURE.md pnpm fixture version: not changed: the fixture was captured with pnpm 12.28.0 and not recaptured; the JSON shape is the same as v12.24.0, and `make lts-fixtures` recaptures it with the pinned version.

## Open issues
- pnpm checksums come from the GitHub release asset digest (no checksum file exists) and the yarn checksum is self-computed. A human should confirm them independently (yarn GPG signature).
- The pnpm fixture is not recaptured with the pinned v12.24.0.
