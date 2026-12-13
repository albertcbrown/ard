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
Adds an outdated direct-dependency check for npm, pnpm and yarn classic projects to the built-in lts scanner: new `npm.jq` and `npmlock.jq`, a scan section, pinned Node.js/pnpm/yarn in the Dockerfile, fixtures, tests and docs.

## Changes
- `internal/roles/scanners/lts/`: `npm.jq`, `npmlock.jq`, scan section, Dockerfile tools (earlier rounds). This round: a package the registry answers E404 for is skipped with a `lts: skip` stderr line instead of aborting the scan.
- `internal/roles/lts_test.go`, `roles_test.go`, `initcmd_test.go`, `docs/proposal.md`: tests, file lists, proposal text.
- `internal/roles/testdata/lts/`: fixtures, `CAPTURE.md`, and `regen.sh` (run by `make lts-fixtures`) now also regenerates the pnpm and yarn fixtures with the pinned tools.

## Testing
`go test -run 'Lts|LTS|FSContents' ./internal/roles/` passes. The old "unknown package 404" fail-closed case became a skip test; other failures (401, tool exit 2, bad JSON) still fail closed. The regen.sh addition passes `sh -n` but was not run (needs Docker and network).

## Review findings
- Dockerfile:33 fetched entries/regen: fixed: `fetched:` list above; regen.sh extended. Checksum sources: Node.js values match nodejs.org SHASUMS256.txt; pnpm values are the GitHub release-asset digests (no checksum file exists); the yarn sha256 was computed from the download, since yarn publishes only GPG signatures. A human should compare the yarn hash with the signature.
- scan:221 one 404 aborts scan: fixed, E404 skips that package; other errors still fail.
- CAPTURE.md pnpm version: fixed: noted that the shape is the same; not recaptured.

## Open issues
- `go vet` parse error in `testdata/docs/skips/src/_x.go` is unrelated and untouched.
- regen.sh was not executed here.
