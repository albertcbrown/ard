# Plan for #1234

## Implementation

### Steps

1. `internal/roles/scanners/cve/scan` (refreshed against main after #1228 landed: the script now builds `$tmp/excl.txt` and logs `cve: skipping <dir> (<why>)`; keep those lines and add the new ones after them), after the osv-scanner step (the `case $rc` block, before step 2) and before `cat "$tmp/out.jsonl"`: add the stderr summary. Stdout stays byte-identical.
   - Source lines: from `$tmp/osv.json` run `jq -r` over `.results[]` giving `cve: osv <path> (<ecosystem>, <n> packages)`. The path is `.source.path` made relative with the same rule as `rel` in `merge.jq` (strip `$root/` or `$lroot/`; pass them with `--arg`); ecosystem is the first `.packages[].package.ecosystem`; n is `.packages | length`. Sort by path (`LC_ALL=C sort`) so the log is stable.
   - Caveat for the worker to verify with the real tool: osv-scanner's JSON may list only packages that have vulnerabilities, so n would not be the count of packages scanned. If so, take the totals from osv-scanner's own stderr instead: redirect it to `$tmp/osv.err` (`2>`), `cat` it to stderr afterwards, and use its "Scanned <file> file and found N packages" lines. Pick whichever gives true package counts and say which in the script comment.
   - Excluded line: after merging, count raw osv and govulncheck candidates dropped by `excluded`. Easiest: a second small `jq` call on `$tmp/osv.json` that reuses the same predicate (split path, any of `testdata`/`vendor`/`node_modules` in the directory part) and prints `cve: excluded <n> finding(s) in testdata/vendor/node_modules manifests: <path>, <path>` (the sorted unique manifests), or `cve: excluded 0 finding(s)` when none. Keep the predicate in one place: add a `def excluded` copy only if merge.jq cannot export it. Prefer adding a `--arg mode excluded` branch to `merge.jq` is NOT wanted, since merge.jq is golden-tested.
   - Update the header comment: stderr line now lists per-source osv lines and the excluded count. Add the "How to run the integration tests" command (`make cve-integration`).
   - Coordinate with #1236 (same file, exclusion rules); whichever lands second rebases. The `testdata`/`vendor`/`node_modules` predicate lives in `merge.jq` `def excluded`; the `.ard`/nested-checkout directories are already pruned by `--x-exclude` and not counted in the new line.
2. `internal/roles/cve_test.go` (no build tag, no network): add `TestScanStderrSummary` that runs `scanners/cve/scan` with fake `osv-scanner`, `jq`-real, and no go.mod on PATH, using canned osv JSON (reuse an existing recorded output from `testdata/cve/`), asserting the stderr lines and that stdout equals the golden. Follow the existing fake-tool helpers in that file if any; otherwise write stubs to `t.TempDir()`.
3. `internal/roles/cve_integration_test.go` (tag `integration`): new `TestIntegrationEcosystems`, table-driven, one `t.Run` per ecosystem. Add `type ecoCase struct { name string; files map[string]string; manifest, advisory, pkg, version string }` and helper `writeFiles(t, dir, files)`, `runScan(t, dir) (stdout, stderr []byte)` (extract from the existing test; keep `TestIntegrationRealTools` using it for the Go case, which stays as is). Cases, each with a comment stating how to re-confirm on `https://osv.dev/vulnerability/<id>`:
   - npm: `package-lock.json` (lockfileVersion 3) with `lodash 4.17.15`, GHSA-35jh-r3h4-6jhm.
   - Python: `requirements.txt` with `django==2.2.0` (pick an old well-known GHSA/PYSEC id) and `poetry.lock` with the same or `jinja2 2.10`.
   - Ruby: `Gemfile.lock` with `rails 5.2.0`, or `nokogiri 1.10.0`.
   - Java: `pom.xml` with `org.apache.logging.log4j:log4j-core 2.14.1`, GHSA-jfh8-c2jp-5v3q (osv-scanner resolves it offline from the pom).
   - Rust: `Cargo.lock` with `smallvec 0.6.9` (RUSTSEC-2019-0009; GHSA id preferred by the fingerprint rule if one exists).
   The worker must run each against the live tool to get the actual canonical advisory id (`merge.jq` canonical: smallest GHSA-, else CVE-, else smallest id) and exact package name per ecosystem; assert the fingerprint `osv:<id>:<manifest>:<pkg>`, `Installed: \`<version>\`` in the body and `files == [manifest]`. Each subtest fails if the finding is missing. Skip when `osv-scanner`, `jq` are missing; govulncheck is not needed because no go.mod is written (the scan script only needs it per Go module).
4. Same file: add `TestIntegrationExcludedPaths`: for each ecosystem case, place its files under `testdata/`, `vendor/` and `node_modules/` subdirectories (nested dir per case), run scan, assert no finding with that package and that stderr contains the `cve: excluded` line naming the paths.
5. `internal/roles/cve_docker_integration_test.go`: add `TestIntegrationDockerEcosystems` (the `ecoCase` table is shared, same package and tag). Build the pinned image once with `buildCVEImage(t, tag)` and run `scanRunArgs(tag, repo, roleDir)` per subtest, same assertions on stdout and stderr (including the excluded line). Reuse the skip checks from `TestIntegrationDocker`. No go.mod, so no toolchain download.
6. `Makefile`: add `cve-integration` to `.PHONY` and a target: `go test -tags integration ./internal/roles -run 'CVE|Integration' -count=1 -timeout 60m`. (The issue gives `-run CVE`, but the existing tests are named `TestIntegration…`; choose a pattern that matches all, and make the docs and header give the same command.) Comment: needs osv-scanner, govulncheck, go, jq and network; Docker tests skip without Docker; not part of `make test`.
7. `docs/site/roles/scanners.md`: in the cve section add the stderr summary format and a "Running the integration tests locally" paragraph with the command and `make cve-integration`. `docs/proposal.md` line ~253 (cve scanner paragraph): add one sentence that stderr lists one line per scanned source and the count and paths of findings dropped from excluded manifests. Run `make docs-check` if it covers these files.
8. Do not edit `.ard/scanners/` (human-owned). PR description: a maintainer must copy the new `scan` into `.ard/scanners/cve/`; running these tests in CI needs `.github/` changes, a follow-up for a maintainer.

### Network inputs

None. The tests write fixtures at run time and the tools fetch advisories themselves; no file is added to the repository from the network.

### Test plan

Command: `make test` (no network) and `make cve-integration` (network; osv-scanner, govulncheck, go, jq; Docker for the image tests). Then `make lint`.
- `TestScanStderrSummary` (`cve_test.go`): canned osv JSON with two sources and one excluded path; stderr has one `cve: osv <path> (<eco>, <n> packages)` line per source and the excluded line; stdout unchanged vs. golden.
- Same with no excluded paths: `cve: excluded 0 finding(s)`.
- Same with `osv-scanner` exit 128: no source lines, run still succeeds.
- `TestIntegrationEcosystems/<npm|requirements|poetry|gem|maven|cargo>` (`cve_integration_test.go`): fixture in a temp dir; expect the advisory fingerprint, installed version and manifest path; fails if the finding disappears.
- `TestIntegrationExcludedPaths/<ecosystem>`: fixture under `testdata/`, `vendor/`, `node_modules/`; expect no finding and the excluded stderr line.
- `TestIntegrationDockerEcosystems/<ecosystem>` (`cve_docker_integration_test.go`): same assertions in the pinned image.
- Existing `TestIntegrationRealTools`, `TestIntegrationDocker` and the golden tests still pass.
- Edge cases: paths with spaces in the summary, a symlinked `$TMPDIR` (physical vs logical root), a Go module alongside other manifests.

### Risk

Low to medium. `scan` is a trusted, deterministic scanner whose stdout contract (findings only, last action, nothing on failure) must not change; the new jq calls must fail closed without printing to stdout. Not a protected path (`.github/`, CODEOWNERS); `.ard/scanners/` is not touched. Advisory ids in the fixtures can change over time (mitigated by the old, well-known choices and re-confirm comments). #1228 has landed; #1236 (configurable exclude list) is still open and edits the same script, so the excluded line must follow whatever rule set is final.

### Size

L. Files: `internal/roles/scanners/cve/scan`, `internal/roles/cve_test.go`, `internal/roles/cve_integration_test.go`, `internal/roles/cve_docker_integration_test.go`, `Makefile`, `docs/site/roles/scanners.md`, `docs/proposal.md` (about 500 changed lines).
