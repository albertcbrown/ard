---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/lts/composer-packagist.jq"
    line: 31
    severity: medium
    blocking: false
    message: |
      Without a lockfile, `blocked` is set to the same value as `major`, so it can be wrong.
      For a constraint such as `~10.2|^11.0` the first number (10.2) is taken as current. The result is reported as "major, blocked" although the constraint allows the latest. Only the first version number is read, not the whole constraint. The effect is a misleading body text and a medium severity for a package the constraint already covers. Consider using the highest version number in the constraint as current, or not claiming "blocked" when an alternative allows the latest.
  - file: "internal/roles/scanners/lts/Dockerfile"
    line: 87
    severity: low
    blocking: false
    message: |
      The PHP packages come from apt unpinned (php-cli, php-mbstring, php-curl, php-xml, unzip), while every other tool in this image is pinned by version and checksum. The shared contract says to pin every new tool. The base image is pinned by digest, so the apt result is only as stable as the Debian snapshot at build time. Accept it or pin the versions; the header comment already explains the choice.
  - file: "internal/roles/scanners/lts/scan"
    line: 600
    severity: low
    blocking: false
    message: |
      The `config` denylist (secure-http, cafile, http-basic and so on) is a hard-coded key list that must be kept in step with Composer's own settings, for example other `config` keys that change where packages come from. It also rejects `{"packagist.org": false}` only when it is the exact object; with Packagist disabled `composer outdated` would fail anyway. No action needed now; note it for later Composer upgrades.
---
The Composer stage matches plan and issue: it reads `composer outdated --locked` output for direct packages, falls back to Packagist without a lockfile, fails closed, and the Dockerfile pin has a CAPTURE.md row and a checksum. Only edge-case and maintainability notes remain, so this is approved.

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l .`. It reports only `internal/roles/testdata/docs/skips/src/_x.go`, an existing test fixture the change did not touch. Nothing on the changed files.
- Tests: `go test ./internal/roles/ -run 'TestLts|TestFSContents|TestEmbeddedLts'` and `go test ./internal/initcmd/` pass. The new tests cover the golden output, Packagist parsing, the lock and no-lock scan paths, the environment dropped for Composer, and the failure paths (exit 1, bad JSON, custom repositories, 404 and 500, bad names, more than 200 requirements, missing tool).
- Diff coverage: the toolchain cannot measure shell and jq lines (Go coverage showed no statements). By reading, every branch of `scan` step 12 and both jq programs is exercised by a test.
- Fetched files: the Composer pin has a CAPTURE.md row and the Dockerfile checksum matches it. I did not re-verify the checksum against getcomposer.org, so that is not independently confirmed. `make lts-fixtures` and `regen.sh` cover the fixtures. The real `composer` and `shellcheck` are not installed here, so Composer itself was not run; the tests use a fake.
