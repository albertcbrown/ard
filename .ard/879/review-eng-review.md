---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/testdata/lts/pypi/requests.json"
    severity: info
    message: |
      The four PyPI fixtures are trimmed by regen.sh, so their sha256 values cannot be checked against anything upstream.
      PyPI publishes no checksum file for its JSON API. The worker's `fetched:` entries, the CAPTURE.md rows and the regen target (`make lts-fixtures`) are all present and the recorded hashes match the files. No action needed.
---
The Python stage matches the issue and plan. Manifest, lockfile and PyPI parsing is covered by golden tests and scan-level tests, including pre-release and yanked handling, and the fail-closed cases (404, 500, bad JSON, private index, unparsable TOML) are tested. Approved.

## Checks
- Lint: `make lint` (go vet and gofmt) reports only a gofmt parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which this change did not touch.
- Tests: `go test ./internal/roles/ ./internal/initcmd/` passed, including the new `TestLtsScanPython`, `TestLtsPymanifestGolden`, `TestLtsPylockGolden` and `TestLtsPypiGolden`. jq and yq were present, so none were skipped.
- Diff coverage: Go coverage does not apply to the shell and jq changes. Every new jq program and the new `scan` step 9 are exercised by the tests above.
- Fetched files: each of the four PyPI fixtures has a `fetched:` entry in the worker's role file, a CAPTURE.md row and a `regen.sh` target reached through `make lts-fixtures`. I did not re-verify the checksums against a publisher file because PyPI publishes none.
- No `.ard/*.md` file is touched by the diff.
