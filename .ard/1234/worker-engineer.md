---
role: engineer
status: done
attempt: 1
---
The cve scan script now logs, on stderr, one line per source osv-scanner scanned and a count of findings dropped from excluded manifests. New integration tests prove, with the live tools, that a vulnerable package in each ecosystem is reported and that the same fixtures under excluded directories are not. Stdout is unchanged.

## Changes
- `internal/roles/scanners/cve/scan`: osv-scanner's stderr is saved and replayed. Then `cve: osv <path> (<ecosystem>, <n> packages)` per source and `cve: excluded <n> finding(s) in testdata/vendor/node_modules manifests: <paths>` (or `excluded 0`). The JSON lists only vulnerable packages, so counts come from osv-scanner's "Scanned ... found N packages" log lines. The ecosystem comes from the JSON, or from the file name for clean sources. Both new jq calls fail closed. Header comment updated.
- `internal/roles/cve_test.go`: `TestScanStderrSummary` (excluded, none excluded, osv exit 128). The osv shim can emit canned stderr.
- `internal/roles/cve_integration_test.go`: `ecoCases` table (npm, requirements.txt, poetry.lock, Gemfile.lock, pom.xml, Cargo.lock; each with an osv.dev re-confirm comment), `TestIntegrationEcosystems`, `TestIntegrationExcludedPaths`, and helpers `runScan` and `writeFiles`.
- `internal/roles/cve_docker_integration_test.go`: `TestIntegrationDockerEcosystems` runs the same table in the pinned image.
- `Makefile`: `cve-integration` target. `docs/site/roles/scanners.md`: cve section with the stderr format and run command. `docs/proposal.md`: cve paragraph mentions the stderr summary.

## Testing
- `go test ./internal/roles/` passes, including the new unit tests.
- `go test -tags integration ./internal/roles -run 'TestIntegrationEcosystems|TestIntegrationExcludedPaths|TestIntegrationRealTools'` passes against the live osv-scanner 2.7.1 (network).
- `go vet` passes with and without the `integration` tag.
- Not run: `TestIntegrationDockerEcosystems` (the Docker daemon is down here), `make docs-check` (mkdocs is not installed) and `make lint`, which hit the 2 minute command limit. The only lint output was a gofmt parse error on `testdata/docs/skips/src/_x.go`, a file this change doesn't touch.

## Open issues
- osv-scanner never walks `node_modules/`, so that case yields `excluded 0` and the test asserts only that there is no finding and an excluded line. `testdata/` and `vendor/` are checked by path.
- The excluded count covers osv-scanner findings only. govulncheck already skips those directories.
- The run command is `-run 'CVE|Integration'`, not the issue's `-run CVE`, because the existing tests are named `TestIntegration...`. The docs, script header and Makefile use the same command.
- A maintainer must copy the new `scan` into `.ard/scanners/cve/`, which this change doesn't touch.
- Running these tests in CI needs `.github/` changes, a follow-up for a maintainer.
- Issue 1236 (configurable exclude list) edits the same script. Whichever lands second must rebase and keep the excluded line in step with the final rules.
