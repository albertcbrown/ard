---
role: engineer
status: done
attempt: 1
fetched:
  - url: https://getcomposer.org/download/2.11.3/composer.phar
    date: 2026-12-13
    status: 200
    sha256: 04f8b003da4e3a2459056591fbfebd02b4dc3e5adeb158616b90cf55a65113ec
    verified_by: https://getcomposer.org/download/2.11.3/composer.phar.sha256sum
    path: internal/roles/scanners/lts/Dockerfile
  - url: https://repo.packagist.org/p2/laravel/framework.json
    date: 2026-12-13
    status: 200
    sha256: bd062385a05cc421d6a15346f52b05b1532684bb3c0a38094d7c916b4179d473
    verified_by: none
    path: internal/roles/testdata/lts/composer/packagist/laravel__framework.json
  - url: https://repo.packagist.org/p2/guzzlehttp/guzzle.json
    date: 2026-12-13
    status: 200
    sha256: f4fa477179ccdfda662cec7d7eae3c3f5a9514511dccd5d75f11c46c632b1cf2
    verified_by: none
    path: internal/roles/testdata/lts/composer/packagist/guzzlehttp__guzzle.json
  - url: https://repo.packagist.org/p2/monolog/monolog.json
    date: 2026-12-13
    status: 200
    sha256: 8b9cec332fbcb1929f98c3f17f83da92534abc55494bf1c55f4f6685fbfdd519
    verified_by: none
    path: internal/roles/testdata/lts/composer/packagist/monolog__monolog.json
  - url: https://repo.packagist.org/p2/mockery/mockery.json
    date: 2026-12-13
    status: 200
    sha256: 691de101719ef8e70e07152dc12cec7f09d42f01b3d83659bff4cc15817b648c
    verified_by: none
    path: internal/roles/testdata/lts/composer/packagist/mockery__mockery.json
---
Adds the PHP (Composer) stage to the lts scanner's outdated-direct-dependency check. Each composer.json with a composer.lock is read through `composer outdated --direct --locked`; without a lock, constraints are compared with Packagist's p2 metadata.

## Changes
- `scanners/lts/composer.jq` (new): normalizes `composer outdated` output; skips platform requirements and up-to-date packages; major computed from versions, blocked from `update-possible`.
- `scanners/lts/composer-packagist.jq` (new): lock-less path; newest stable release vs the constraint's first version number; `*`/`dev-*` skipped; errors on empty or all-pre-release answers.
- `scanners/lts/scan`: step 12, composer.json in the manifest find, composer/php required only when a lock exists, `--no-plugins --no-scripts`, caller `COMPOSER_*` dropped, custom `repositories` and registry/credential `config` keys fail closed, package names validated, 200-requirement cap.
- `scanners/lts/Dockerfile`: Composer 2.11.3 phar pinned by checksum, plus php-cli via apt.
- Fixtures: real `composer outdated` capture and trimmed Packagist responses under `testdata/lts/composer/`; CAPTURE.md section and rows; regen.sh Packagist loop.
- Tests: `lts_test.go` (fake composer/php/Packagist curl, golden, Packagist and scan tests); file lists in `roles_test.go` and `initcmd_test.go`.
- `docs/proposal.md`: table row and PHP paragraph.

## Testing
`go test ./internal/roles/` and `go test` for the other packages pass (the roles run takes about 130 s). `go vet` and gofmt are clean. Also ran the scan with the real Composer 2.11.3 on a read-only copy of a Laravel-style project: 3 findings, nothing written to the tree. The Docker image was not built here (no Docker).

## Open issues
- Composer 2.11.4 (2026-12-09) is newer than 2.11.3 but under the two-week pin rule, so 2.11.3 is pinned.
- `require-dev` is included, matching Composer's own `--direct`.
- The Debian php packages are not checksum-pinned per package; a maintainer may want to review the Dockerfile.
- Packagist publishes no checksum, so those fixtures were reviewed by hand.
