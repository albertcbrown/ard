---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/roles/testdata/lts/CAPTURE.md"
    line: 50
    severity: high
    blocking: true
    message: |
      The fetched files are not recorded as the fetch rules require, and the yarn checksum cannot be checked against a publisher file.
      The worker report (.ard/878/worker-engineer.md) has no `fetched:` frontmatter entries. CAPTURE.md has a checksum table but no per-file rows with url, date, status, verified_by and regen command. This covers the Node.js, pnpm and yarn tarballs pinned in the Dockerfile and the captured pnpm and yarn fixtures. The yarn sha256 was computed from the download itself, so it proves nothing, and the worker's own report leaves the pnpm and yarn checksums as "a human check".
      Add the `fetched:` entries and CAPTURE.md rows. For yarn, verify against an independent source (the GPG signature or the npm registry's dist.shasum for yarn@1.22.22), or drop the pin. I checked the two Node.js checksums against nodejs.org's SHASUMS256.txt and they match. I did not check the pnpm or yarn checksums.
  - file: "internal/roles/testdata/lts/CAPTURE.md"
    line: 37
    severity: low
    message: |
      The pnpm fixture was captured with pnpm 12.28.0, but the image pins v12.24.0, so the fixture does not come from the tool the scanner ships with. Recapture with the pinned version, or have a test run against the pinned binary.
---
The behaviour looks correct, the tests are thorough, and the scanner fails closed. The change still needs changes because the fetched tool pins are not recorded with the `fetched:` entries and CAPTURE.md rows the project requires, and the yarn checksum has no independent verification.

## Checks
- Lint: I did not complete `make lint`. My first combined run timed out, and I did not re-run it separately. The Go tests do not depend on it.
- Tests: `go test ./internal/roles/ -run 'Lts|FSContents|EmbeddedLts'` passes. This covers the new JS golden and scan tests: pnpm, yarn, npm with a lockfile, no lockfile, workspaces, bun and yarn berry skips, fail-closed paths, and missing tools exiting 2.
- Diff coverage: no coverage profile was run. The new scan step 7 and `npm.jq`/`npmlock.jq` are exercised by `TestLtsNpmGolden` and `TestLtsScanJS`, and I found no untested branch of consequence.
- Checksums: the Node.js sha256 values match nodejs.org SHASUMS256.txt. The pnpm and yarn values were not independently checked.
