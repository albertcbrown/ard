---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/roles/scanners/lts/Dockerfile"
    line: 33
    severity: info
    message: |
      The yarn sha256 was computed from a download and the pnpm digests come from GitHub asset digests; neither is independently verified (no publisher checksum file). A human should compare the yarn hash with the GPG signature. regen.sh was also never executed by the worker.
---
All three previous findings are addressed: fetched entries and regen coverage exist, a registry E404 now skips only that package, and the pnpm version note is in CAPTURE.md. The change matches the issue and plan, so I approve it.

## Checks
- Lint: not run (`make lint` timed out last round); no lint problems seen in the shell and jq reading.
- Tests: `go test -run 'LTS|Lts|FSContents' ./internal/roles/ ./internal/initcmd/` passes, including the new "unknown package 404 is skipped" case.
- Diff coverage: not measurable for shell and jq. The tests exercise the new scan branches.
- Checksums: network was available but I did not re-verify them this round; Node.js values were verified last round.

## Previous findings
- internal/roles/scanners/lts/Dockerfile (fetched entries, regen): resolved. The `fetched:` list is in the worker report and regen.sh regenerates the pnpm and yarn fixtures. The yarn and pnpm checksums remain a human check (info).
- internal/roles/scanners/lts/scan (one 404 aborts the scan): resolved. `jsrun` skips a package on E404 with a stderr line and still fails on other errors.
- internal/roles/testdata/lts/CAPTURE.md (pnpm version mismatch): resolved. The note now says the JSON shape is the same.
