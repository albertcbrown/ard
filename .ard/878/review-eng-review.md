---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/roles/testdata/lts/CAPTURE.md"
    line: 711
    severity: high
    blocking: true
    message: |
      The fetched tool pins are still not recorded as the fetch rules require, and the yarn and pnpm checksums are still not independently verified.
      The worker report (.ard/878/worker-engineer.md) has no `fetched:` entries. CAPTURE.md has a pin table (lines 711-727) but no per-file rows with url, date, status and verified_by. This covers the Node.js, pnpm and yarn tarballs in the Dockerfile and the captured pnpm and yarn fixtures. The yarn sha256 (line 719) was computed from the download itself, so it proves nothing. The pnpm digests come from the GitHub asset page rather than a checksum file, and the worker's report leaves both as "a human check".
      Fix: add the `fetched:` entries and per-file CAPTURE.md rows. For yarn, verify against the GPG signature or another independent source, or drop the pin. The regen Make target exists (`make lts-fixtures`).
  - file: "internal/roles/testdata/lts/CAPTURE.md"
    line: 706
    severity: low
    message: |
      The pnpm fixture was captured with pnpm 12.28.0, but the image pins v12.24.0 (now stated in the note, but still not recaptured). Recapture with the pinned version via `make lts-fixtures`.
---
The scanner code, tests and docs are sound, but the previous blocking finding is still present. The fetched Node.js, pnpm and yarn pins have no `fetched:` entries or per-file CAPTURE.md rows, and the yarn checksum is self-computed. This needs changes.

## Checks
- Lint: `make lint` was not run. It timed out in the previous round, and the Go tests do not depend on it.
- Tests: `go test ./internal/roles/ ./internal/initcmd/ -run 'Lts|FSContents|EmbeddedLts|Init'` passes.
- Diff coverage: no profile was run. `npm.jq`, `npmlock.jq` and scan step 7 are exercised by `TestLtsNpmGolden` and `TestLtsScanJS`, including the fail-closed paths and the missing-tool exit 2. I found no untested branch of consequence.
- Checksums: the Node.js values were matched against SHASUMS256.txt in the previous round. I did not re-verify the pnpm or yarn checksums. I did not run the Dockerfile.

## Previous findings
- internal/roles/testdata/lts/CAPTURE.md (fetched entries and yarn checksum): still present.
- internal/roles/testdata/lts/CAPTURE.md (pnpm fixture version mismatch): still present. It is now documented but not recaptured.
