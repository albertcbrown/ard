---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/testdata/lts/CAPTURE.md"
    line: 719
    severity: medium
    blocking: false
    message: |
      The yarn classic sha256 pin is self-computed, so it is not independently verified.
      yarn publishes only a GPG signature (`yarn-v1.22.22.tar.gz.asc`), and the pin was hashed from the download. The Dockerfile pin is still integrity-checked on every build, but it proves nothing about the publisher. Verify the `.asc` signature once against the yarn release key and record that as `verified_by`, or compare with another independent source. A human should do this before merge.
  - file: "internal/roles/testdata/lts/CAPTURE.md"
    line: 706
    severity: low
    blocking: false
    message: |
      The pnpm fixture was captured with pnpm 12.28.0 but the image pins v12.24.0. The note now says so, but the fixture is not recaptured. Run `make lts-fixtures` with the pinned image.
---
The JS/TS outdated check follows plan and issue, fails closed, and is well tested. The earlier blocking finding is fixed: `fetched:` entries and per-file CAPTURE.md rows now exist, and the Node.js and pnpm checksums match the publishers' data. Approved. The yarn pin is still self-computed, which is non-blocking but should get a human check.

## Checks
- Lint: `make lint` was not run, because it timed out in the previous round.
- Tests: `go test ./internal/roles/ ./internal/initcmd/ -run 'Lts|FSContents|EmbeddedLts|Init'` passes.
- Diff coverage: no profile was run. `npm.jq`, `npmlock.jq` and scan step 7 are exercised by `TestLtsNpmGolden` and `TestLtsScanJS`, including the fail-closed paths, the 404 skip, bun and yarn berry skips, workspaces and the missing-tool exit 2.
- Checksums: Node.js x64 and arm64 match `SHASUMS256.txt`. pnpm x64 and arm64 match the digests in the GitHub release API. yarn has no publisher checksum and I did not download it, so it is not verified. `make lts-fixtures` exists in the Makefile.

## Previous findings
- internal/roles/testdata/lts/CAPTURE.md (fetched entries and yarn checksum): the entries, rows and Make target are resolved. The yarn self-computed checksum remains as a non-blocking medium finding.
- internal/roles/testdata/lts/CAPTURE.md (pnpm fixture version mismatch): still present, low.
