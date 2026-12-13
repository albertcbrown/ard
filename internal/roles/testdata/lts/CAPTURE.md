# lts fixtures: capture record

These are the human-captured inputs for the `scanners/lts` role (#47). An agent worker has no network access and must not invent them.

## endoflife.date API fixtures (`api/`)

- Captured on 2026-11-23 from `GET https://endoflife.date/api/v1/products/<slug>`, every response HTTP 200, and stored as `jq .` output with no other changes.
- Products: `go`, `nodejs`, `python`, `debian`, `ubuntu`, `alpine-linux`, `redis`, `nginx`, `angular`.
- **The Alpine slug is `alpine-linux`, not `alpine`.** `/api/v1/products/alpine` answers `301` to `/api/v1/products/alpine-linux/`, and the scanner treats any non-200 as a failure. `products.json` must map the `alpine` image to `alpine-linux`.
- `make lts-fixtures` (`regen.sh`) regenerates these files. Review every diff by hand, as with cve.

## Starter slugs checked

On 2026-11-23, all 19 starter slugs in #47's `products.json` answered 200 with a non-empty `releases` array, once `alpine` is replaced with `alpine-linux`:

go, nodejs, python, alpine-linux, debian, ubuntu, postgresql, redis, nginx, mysql, mariadb, ruby, php, eclipse-temurin, angular, vue, nextjs, nuxt, electron.

## yq pin (for `scanners/lts/Dockerfile` and the root `Dockerfile`)

- Version: **mikefarah/yq v4.54.3**, published 2026-11-09. It is the newest release at least two weeks old on 2026-11-23.
- SHA-256 values come from the release's own `checksums` file, the SHA-256 column per `checksums_hashes_order`. Each was also checked against the downloaded binary:

| Asset | SHA-256 |
|---|---|
| `yq_linux_amd64` | `129534601871538efe0ba4c5e62a34fb1d5f469bcb975c4fddeb467d82974973` |
| `yq_linux_arm64` | `89f69310b61b68d1245065a1241d1fc843f7a36cd6103ffd77ad987613bd1b67` |

Download URL: `https://github.com/mikefarah/yq/releases/download/v4.54.3/<asset>`.

## Go module fixtures (`golist/`)

- Hand-written, no network needed, in the documented shape of `go list -u -m -json all`: a stream of JSON objects with `Path`, `Version`, `Update{Path,Version}`, `Main`, `Indirect` and `Replace`. `root.json` is served for a `go.mod` at the repository root and `api.json` for the directory named `api`; the fake `go` in `internal/roles/lts_test.go` picks the file by the directory's base name.
- A real capture is optional: run `go list -u -m -json all` in a small module and review it by hand before replacing a fixture.

## JavaScript / TypeScript fixtures (`npm/`)

- `pnpm-outdated.json` and `yarn-outdated.ndjson` are real outputs of `pnpm outdated --format json` (pnpm 12.28.0; the image pins v12.24.0, and the JSON shape, `current`/`wanted`/`latest` per name, is the same in both, so the fixture was not recaptured) and `yarn outdated --json` (yarn 1.22.22) on 2026-12-13, run without `node_modules` in a project with `left-pad@1.0.0` and `semver@^6.0.0`, so the tools do work from the lockfile alone. An undeclared `ms` entry was added by hand to test that names the manifest does not declare are ignored.
- `npm outdated --json` is NOT used: without `node_modules` it omits `current` and skipped `semver` entirely in the same run. For npm projects the scanner reads the installed version from `package-lock.json` and asks the registry with `npm view <pkg> dist-tags.latest --json` and `npm view <pkg>@<range> version --json` (the last element is the version the range allows).
- `registry.json` is hand-written: for each package, the `latest` dist-tag and the `wanted` result (a string, or an array as npm prints for several matches) that the fake `npm view` in `internal/roles/lts_test.go` serves. `package-lock.json` is a hand-written lockfile v3 in the documented shape.
- `make lts-fixtures` (`regen.sh`) also regenerates `pnpm-outdated.json` and `yarn-outdated.ndjson` with the pinned tools (re-adding the hand-written `ms` entry). Review every diff by hand. `registry.json` and `package-lock.json` stay hand-written.

## Node.js, pnpm and yarn pins (for `scanners/lts/Dockerfile`)

Chosen on 2026-12-13 as the newest release at least two weeks old.

| Tool | Version | Published | Checksum source |
|---|---|---|---|
| Node.js (with npm) | v26.13.1 (LTS Lithium) | 2026-11-10 | `https://nodejs.org/dist/v26.13.1/SHASUMS256.txt`, `node-v26.13.1-linux-{x64,arm64}.tar.xz` |
| pnpm | v12.24.0 | 2026-11-26 | the `digest` field GitHub shows for each release asset (`pnpm-linux-{x64,arm64}.tar.gz`); pnpm publishes no checksum file. Also verified against the downloaded files. |
| yarn classic | v1.22.22 | 2024 release | yarn publishes only GPG signatures, no checksum file. The sha256 is of `yarn-v1.22.22.tar.gz`, computed from the download on 2026-12-13. A reviewer should compare it with the signature or an independent download. |

| Asset | SHA-256 |
|---|---|
| `node-v26.13.1-linux-x64.tar.xz` | `5c063e46bab0fbc1c17cc445d7ff129cbdcd0471be6ed83b6ab864f8143bc864` |
| `node-v26.13.1-linux-arm64.tar.xz` | `89e1853138db51e8b82d3e98ba9c0d3f2956a28e5e55ea1b7e12d25aae92d5dd` |
| `pnpm-linux-x64.tar.gz` | `1c67021e5203fb4c9cf11d9a4ade225417b299e6ef0316203e15b85cbe374585` |
| `pnpm-linux-arm64.tar.gz` | `25d9b8ba9f192fa645240f4070380db80ce69b329aebd2b10155683dbb3e10ff` |
| `yarn-v1.22.22.tar.gz` | `88268464199d1611fcf73ce9c0a6c4d44c7d5363682720d8506f6508addf36a0` |

bun is not pinned: the scanner skips bun projects with a stderr line.

## rubygems.org fixtures (`rubygems/`, `gems/`)

- Captured on 2026-12-13 from `GET https://rubygems.org/api/v1/versions/<gem>/latest.json`, every response HTTP 200, stored as `jq .` output. Shape: `{"version":"x.y.z"}`. rubygems.org publishes no checksum file, so each diff was reviewed by hand.
- Gems: `rails`, `pg`, `puma`, `bootsnap`, `rspec-rails` (the direct gems of the fixture lockfile). There is deliberately no response for the transitive gems (`actionpack`, `nokogiri`, ...): the fake curl answers 404 for them, so a test fails if the scanner ever queries one.
- `gems/rails_app/Gemfile.lock` is hand-written. Its current versions are chosen to give a mix against the captured latest versions: new major (`rails`, `rspec-rails`), minor (`pg`, `bootsnap`) and current (`puma`).
- `regen.sh` re-records the `rubygems/` files; edit the lockfile, not the responses, to change the mix.

## PyPI fixtures (`pypi/`, `python/`)

- Captured on 2026-12-13 from `GET https://pypi.org/pypi/<name>/json` (HTTP 200) for `requests`, `django`, `flask` and `pyyaml` by `regen.sh`. PyPI publishes no checksum file for its JSON API, so each diff was reviewed by hand.
- Each file is `jq .` output trimmed to `info.name`, `info.version` and a handful of releases, each reduced to `{filename, yanked}` for its first two files (the scanner reads only `.releases` and each file's `yanked`). The kept releases are listed in `regen.sh`.
- Cases are real, nothing hand-edited: `requests` has 2.32.0 and 2.32.1 with every file yanked and the dev release 2.34.0.dev1; `django` has 5.0.5 with every file yanked and `6.0rc1`, `6.1b1`, `6.1rc1` pre-releases; `flask` has `2.0.0rc1` and `2.0.0rc2`; `pyyaml` (display name `PyYAML`, PEP 503 name `pyyaml`) has `6.0.2rc1` and `6.0b1`. A partly yanked release, a release with no files and a local version are synthetic and live in `lts_test.go`.
- `python/` holds hand-written manifests and lockfiles (requirements, PEP 621, Poetry, uv, PDM, Pipfile); edit those, not the PyPI answers, to change a test's mix.

## Maven Central fixtures (`maven/`, `java/`)

- Captured on 2026-12-13 from `GET https://repo1.maven.org/maven2/<group path>/<artifact>/maven-metadata.xml` (HTTP 200) by `regen.sh`, stored unchanged: `guava`, `commons-lang3`, `slf4j-api`, `junit-jupiter`. Maven Central publishes `.sha1`/`.md5` files beside each; they were not compared because the files change with every release, so each diff is reviewed by hand.
- Real cases: `slf4j-api` has `<release>2.1.0-alpha1</release>` and `junit-jupiter` has `<release>6.2.0-M1</release>`, so the scanner must fall back to the highest stable version; `guava` has `-jre` and `-android` flavours and old `r03` style versions.
- `maven/prerel.xml` is hand-written: an artifact whose only versions are pre-releases (the fail-closed case).
- `java/` holds hand-written manifests (`pom.xml`, `gradle/libs.versions.toml`, `build.gradle.kts`, `dynamic.gradle`); edit those, not the metadata, to change a test's mix.

## crates.io sparse index fixtures (`crates/`, `cargo/`)

- Captured on 2026-12-13 from `GET https://index.crates.io/<path>` (HTTP 200) by `regen.sh`: `serde` (`se/rd/serde`), `rand` (`ra/nd/rand`), `log` (`3/l/log`), `cc` (`2/cc`), `tokio` (`to/ki/tokio`). Each response is JSON lines; `regen.sh` keeps `{name, vers, yanked}` of every line (the dependency lists and checksums are dropped to keep the files small; every version is kept). The index publishes no checksum file, so none is compared; each file was reviewed by hand.
- Real cases: `serde` 1.0.229 is yanked and there are `-alpha` versions; `rand` has 0.x minors and `0.10.0-rc.*` pre-releases; the index is not sorted by version (rand 0.8.6 comes after 0.9.4), so the scanner compares numerically. `log` and `cc` cover the 3-letter and 2-letter index paths.
- `cargo/` holds hand-written manifests and a lockfile (`single`, `workspace`, `member`, `registry`, `badname`); edit those, not the index files, to change a test's mix. Tests pick `current` values against the recorded data, so recapturing may change their results.

## Composer pin and Packagist fixtures (`composer/`)

- Composer 2.11.3 (`composer.phar`, published 2026-11-24, the newest 2.x release more than two weeks old on 2026-12-13; 2.11.4 was published 2026-12-09, too new). The checksum `04f8b003da4e3a2459056591fbfebd02b4dc3e5adeb158616b90cf55a65113ec` was read from the publisher's `composer.phar.sha256sum` and matched the downloaded file; it is the Dockerfile's `COMPOSER_SHA256` (one value for every architecture).
- `composer/laravel.outdated.json` is the unedited output of `composer outdated --direct --locked --format=json --no-plugins --no-scripts` (Composer 2.11.3, PHP 8.6.0, 2026-12-13) for a project requiring `laravel/framework ^10.0`, `guzzlehttp/guzzle ^7.0`, `monolog/monolog ~3.0.0` and (dev) `mockery/mockery ^1.6`, locked by `composer update --no-install --no-scripts --no-plugins --ignore-platform-reqs` with `config.policy.advisories.block=false` (the 10.x line is blocked by security advisories otherwise). It shows a new major (laravel, guzzle) and a same-major update (monolog); mockery is current, so it is absent. The scan tests serve this file from a fake `composer`; they do not need a lockfile.
- `composer/packagist/<vendor>__<name>.json` are `GET https://repo.packagist.org/p2/<vendor>/<name>.json` (HTTP 200, 2026-12-13, `-A ard-lts-scanner`) for `laravel/framework`, `guzzlehttp/guzzle`, `monolog/monolog` and `mockery/mockery`, each reduced to `{packages: {name: [{version, version_normalized}]}}`. Packagist publishes no checksum; the raw body sha256 values are in the table below and each file was reviewed by hand. Recapture with the commands in `regen.sh`.
- The captured composer.json and the Composer tool were not run against the network by the tests; there is no `composer.lock` fixture because the fake serves the recorded output.

## NuGet fixtures (`nuget/`)

- `nuget/<id>.json` are `GET https://api.nuget.org/v3-flatcontainer/<id>/index.json` (HTTP 200, 2026-12-13, `-A ard-lts-scanner`) for `newtonsoft.json`, `serilog` and `xunit`, stored as `jq .` output with no other edit. NuGet publishes no checksum for these listings; the raw body sha256 values are in the table below and each file was reviewed by hand. At capture time the newest stable versions were Newtonsoft.Json 13.0.4 (with a 14.0.1 beta), Serilog 4.4.2 (with a dev build) and xunit 2.9.3; the tests pin manifests relative to those. Recapture with `regen.sh`.
- The scanner relies on the shape `yq -p=xml -o=json` gives a project file: attributes become `+@Include` and `+@Version`, a child `<Version>` element becomes `Version`, and one `PackageReference` is an object where several are an array (`nuget.jq` normalizes both). A UTF-8 BOM and an `xmlns` attribute on `Project` do not change that shape.

## Fetched files (per-file record)

Regenerate with `make lts-fixtures` (fixtures) or by re-reading the checksum sources above (Dockerfile pins).

| url | date | status | sha256 | verified_by | path |
|---|---|---|---|---|---|
| `https://nodejs.org/dist/v26.13.1/node-v26.13.1-linux-x64.tar.xz` | 2026-12-13 | 200 | `5c063e46bab0fbc1c17cc445d7ff129cbdcd0471be6ed83b6ab864f8143bc864` | `https://nodejs.org/dist/v26.13.1/SHASUMS256.txt` | Dockerfile `NODE_SHA256_AMD64` |
| `https://nodejs.org/dist/v26.13.1/node-v26.13.1-linux-arm64.tar.xz` | 2026-12-13 | 200 | `89e1853138db51e8b82d3e98ba9c0d3f2956a28e5e55ea1b7e12d25aae92d5dd` | `https://nodejs.org/dist/v26.13.1/SHASUMS256.txt` | Dockerfile `NODE_SHA256_ARM64` |
| `https://github.com/pnpm/pnpm/releases/download/v12.24.0/pnpm-linux-x64.tar.gz` | 2026-12-13 | 200 | `1c67021e5203fb4c9cf11d9a4ade225417b299e6ef0316203e15b85cbe374585` | none (no checksum file; digest from the GitHub release asset page) | Dockerfile `PNPM_SHA256_AMD64` |
| `https://github.com/pnpm/pnpm/releases/download/v12.24.0/pnpm-linux-arm64.tar.gz` | 2026-12-13 | 200 | `25d9b8ba9f192fa645240f4070380db80ce69b329aebd2b10155683dbb3e10ff` | none (same) | Dockerfile `PNPM_SHA256_ARM64` |
| `https://github.com/yarnpkg/yarn/releases/download/v1.22.22/yarn-v1.22.22.tar.gz` | 2026-12-13 | 200 | `88268464199d1611fcf73ce9c0a6c4d44c7d5363682720d8506f6508addf36a0` | none (self-computed; only a GPG signature is published) | Dockerfile `YARN_SHA256` |
| pnpm and yarn tool outputs | 2026-12-13 | n/a | n/a | none (captured locally; see above) | `npm/pnpm-outdated.json`, `npm/yarn-outdated.ndjson` |
| `https://pypi.org/pypi/requests/json` | 2026-12-13 | 200 | `88e973576339a5ae2826ed73ff9447c9438774369dfaffe2094d32b8e79d907e` | none (PyPI publishes no checksum; trimmed by `regen.sh`, reviewed by hand) | `pypi/requests.json` |
| `https://pypi.org/pypi/django/json` | 2026-12-13 | 200 | `b2b07b3df1a6eba2a93dfc44a3d4d91b68bf7633259ce76ddd35d6ce71758bbb` | none (PyPI publishes no checksum; trimmed by `regen.sh`, reviewed by hand) | `pypi/django.json` |
| `https://pypi.org/pypi/flask/json` | 2026-12-13 | 200 | `86c5e4171d5af304684cabbc58e98964694877c729e8fcb2714814b07f2053a6` | none (PyPI publishes no checksum; trimmed by `regen.sh`, reviewed by hand) | `pypi/flask.json` |
| `https://pypi.org/pypi/pyyaml/json` | 2026-12-13 | 200 | `699f9c3918811ad815b4cfac1e5bf3e33d92fbf55997f0f3049a9b6b316c3a60` | none (PyPI publishes no checksum; trimmed by `regen.sh`, reviewed by hand) | `pypi/pyyaml.json` |
| `https://repo1.maven.org/maven2/com/google/guava/guava/maven-metadata.xml` | 2026-12-13 | 200 | `bd996cb2d1f8f1b7e4ab28329e957fd77a22a266bc96c5eb9142697f5a71dc6f` | none (changes per release; reviewed by hand) | `maven/guava.xml` |
| `https://repo1.maven.org/maven2/org/apache/commons/commons-lang3/maven-metadata.xml` | 2026-12-13 | 200 | `bc1590c84a54b903a0822d010064685d1efc3116d9a09ca1083ae65e7b517e50` | none (changes per release; reviewed by hand) | `maven/commons-lang3.xml` |
| `https://repo1.maven.org/maven2/org/slf4j/slf4j-api/maven-metadata.xml` | 2026-12-13 | 200 | `25c85978e007536b0427bd92c904e48d0a79593c9be4c1c1bcae7f18e42d0a94` | none (changes per release; reviewed by hand) | `maven/slf4j-api.xml` |
| `https://repo1.maven.org/maven2/org/junit/jupiter/junit-jupiter/maven-metadata.xml` | 2026-12-13 | 200 | `cf985dd4fe8edf7edf5caa1e3188d0c1ee697eed1e27efbdc417ade21d4bb6c8` | none (changes per release; reviewed by hand) | `maven/junit-jupiter.xml` |
| `https://index.crates.io/se/rd/serde` | 2026-12-13 | 200 | `c070656a57e60e69de95ff2cfa215ef944db2a4f88a2fd9fb58147c7d2dd9278` | none (no checksum published; trimmed by `regen.sh`, reviewed by hand) | `crates/serde` |
| `https://index.crates.io/ra/nd/rand` | 2026-12-13 | 200 | `e07708a49deafeaf001ad0d7cdb5ce251740d0f474b1ee337e01ad2381da1799` | none (no checksum published; trimmed by `regen.sh`, reviewed by hand) | `crates/rand` |
| `https://index.crates.io/3/l/log` | 2026-12-13 | 200 | `4de046bbe460d7f57b7c6c30d997c1ac31e1579712c0e830f6789dfc8fbbd070` | none (no checksum published; trimmed by `regen.sh`, reviewed by hand) | `crates/log` |
| `https://index.crates.io/2/cc` | 2026-12-13 | 200 | `e321bb27801129753afdfbfa0377d0c380bde4146011baed462266bb0b4d4899` | none (no checksum published; trimmed by `regen.sh`, reviewed by hand) | `crates/cc` |
| `https://index.crates.io/to/ki/tokio` | 2026-12-13 | 200 | `2b24d6bdbf51afdecaa2f6f914e9beea12f176dc35ff69b5adf7257a617056bb` | none (no checksum published; trimmed by `regen.sh`, reviewed by hand) | `crates/tokio` |
| `https://getcomposer.org/download/2.11.3/composer.phar` | 2026-12-13 | 200 | `04f8b003da4e3a2459056591fbfebd02b4dc3e5adeb158616b90cf55a65113ec` | `https://getcomposer.org/download/2.11.3/composer.phar.sha256sum` | Dockerfile `COMPOSER_SHA256` |
| `https://repo.packagist.org/p2/laravel/framework.json` | 2026-12-13 | 200 | `bd062385a05cc421d6a15346f52b05b1532684bb3c0a38094d7c916b4179d473` | none (no checksum published; raw body hash; trimmed, reviewed by hand) | `composer/packagist/laravel__framework.json` |
| `https://repo.packagist.org/p2/guzzlehttp/guzzle.json` | 2026-12-13 | 200 | `f4fa477179ccdfda662cec7d7eae3c3f5a9514511dccd5d75f11c46c632b1cf2` | none (same) | `composer/packagist/guzzlehttp__guzzle.json` |
| `https://repo.packagist.org/p2/monolog/monolog.json` | 2026-12-13 | 200 | `8b9cec332fbcb1929f98c3f17f83da92534abc55494bf1c55f4f6685fbfdd519` | none (same) | `composer/packagist/monolog__monolog.json` |
| `https://repo.packagist.org/p2/mockery/mockery.json` | 2026-12-13 | 200 | `691de101719ef8e70e07152dc12cec7f09d42f01b3d83659bff4cc15817b648c` | none (same) | `composer/packagist/mockery__mockery.json` |
| `composer outdated` tool output | 2026-12-13 | n/a | n/a | none (captured locally; see above) | `composer/laravel.outdated.json` |
| `https://api.nuget.org/v3-flatcontainer/newtonsoft.json/index.json` | 2026-12-13 | 200 | `3977fc0175bfc1d0310fd1ba4ae098f9ce6c5b937472e58d6493fcd239961010` | none (NuGet publishes no checksum; reviewed by hand) | `nuget/newtonsoft.json.json` |
| `https://api.nuget.org/v3-flatcontainer/serilog/index.json` | 2026-12-13 | 200 | `034a6339c8dac68fa0c5ae611ecc935d9c4675d185c933557efbfa0309445a9f` | none (same) | `nuget/serilog.json` |
| `https://api.nuget.org/v3-flatcontainer/xunit/index.json` | 2026-12-13 | 200 | `e2b8daf501fa3a63588dea78c24d980df47c5883038dfa8678d46a4d13b03a25` | none (same) | `nuget/xunit.json` |
