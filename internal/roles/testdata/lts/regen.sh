#!/bin/sh
# Regenerates the real endoflife.date fixtures in api/ (go, nodejs, python,
# debian, ubuntu, alpine-linux, redis, nginx, angular) the rubygems ones and the pypi ones. Run it inside the pinned
# lts image:
#
#   make lts-fixtures        # from the repo root; needs Docker and network
#
# Each response is stored as `jq .` output with no other change. The hand-written
# api/synthetic.json is not used (lts_test.go embeds its synthetic product) and
# is never touched. Review every diff by hand: the golden tests in lts_test.go
# use these files, and a changed capture can change their results.
set -eu

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
for p in go nodejs python debian ubuntu alpine-linux redis nginx angular; do
  curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 -f -A ard-lts-scanner \
    "https://endoflife.date/api/v1/products/$p" | jq . > "$here/api/$p.json.new"
  mv "$here/api/$p.json.new" "$here/api/$p.json"
done

# rubygems.org latest-version responses in rubygems/ (see CAPTURE.md).
mkdir -p "$here/rubygems"
for g in rails pg puma bootsnap rspec-rails; do
  curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 -f -A ard-lts-scanner \
    "https://rubygems.org/api/v1/versions/$g/latest.json" | jq . > "$here/rubygems/$g.json.new"
  mv "$here/rubygems/$g.json.new" "$here/rubygems/$g.json"
done

# PyPI JSON API responses in pypi/ (see CAPTURE.md): `jq .` of each response,
# trimmed to info.{name,version} and a handful of releases, each release
# reduced to {filename, yanked} per file, so the fixtures stay small.
mkdir -p "$here/pypi"
trim='{info: {name: .info.name, version: .info.version},
  releases: (.releases | with_entries(select(.key as $k | $keep | index($k)))
    | map_values([.[:2][] | {filename, yanked}]))}'
for spec in \
  'requests|2.0.0 2.30.0 2.31.0 2.32.0 2.32.1 2.32.3 2.33.1 2.34.0 2.34.0.dev1 2.34.1 2.34.2' \
  'django|3.2 4.2.1 4.2.12 4.2.30 5.0.4 5.0.5 5.0.14 6.0.9 6.0rc1 6.1b1 6.1rc1 6.1.3 6.1.4' \
  'flask|1.1.4 2.0.0rc1 2.0.0rc2 2.0.3 2.3.3 3.0.3 3.1.2 3.1.3' \
  'pyyaml|5.4 5.4.1 6.0 6.0.1 6.0.2rc1 6.0.3 6.0.4 6.0b1'; do
  p=${spec%%|*}
  curl --proto =https --tlsv1.2 -sS --max-time 60 --retry 2 -f -A ard-lts-scanner \
    "https://pypi.org/pypi/$p/json" \
    | jq --arg k "${spec#*|}" '($k | split(" ")) as $keep | '"$trim" > "$here/pypi/$p.json.new"
  mv "$here/pypi/$p.json.new" "$here/pypi/$p.json"
done

# Maven Central metadata in maven/ (see CAPTURE.md): the raw maven-metadata.xml.
# maven/prerel.xml is hand-written (an artifact with only pre-releases) and is
# not touched.
mkdir -p "$here/maven"
for spec in com/google/guava/guava org/apache/commons/commons-lang3 org/slf4j/slf4j-api org/junit/jupiter/junit-jupiter; do
  curl --proto =https --tlsv1.2 -sS --max-time 60 --retry 2 -f -A ard-lts-scanner \
    "https://repo1.maven.org/maven2/$spec/maven-metadata.xml" > "$here/maven/${spec##*/}.xml.new"
  mv "$here/maven/${spec##*/}.xml.new" "$here/maven/${spec##*/}.xml"
done

# crates.io sparse index in crates/ (see CAPTURE.md): each line of the response
# reduced to {name, vers, yanked}, so the fixtures stay small.
mkdir -p "$here/crates"
for spec in se/rd/serde ra/nd/rand 3/l/log 2/cc to/ki/tokio; do
  curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 -f -A ard-lts-scanner \
    "https://index.crates.io/$spec" | jq -c '{name, vers, yanked}' > "$here/crates/${spec##*/}.new"
  mv "$here/crates/${spec##*/}.new" "$here/crates/${spec##*/}"
done

# Packagist p2 metadata in composer/packagist/ (see CAPTURE.md): each response
# reduced to {version, version_normalized} per release. composer/laravel.outdated.json
# is a one-off capture of `composer outdated --direct --locked --format=json
# --no-plugins --no-scripts` (see CAPTURE.md for the project it was run on) and is
# not regenerated here.
mkdir -p "$here/composer/packagist"
for p in laravel/framework guzzlehttp/guzzle monolog/monolog mockery/mockery; do
  f=$here/composer/packagist/$(printf '%s' "$p" | sed 's|/|__|').json
  curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 -f -A ard-lts-scanner \
    "https://repo.packagist.org/p2/$p.json" \
    | jq -c --arg n "$p" '{packages: {($n): [.packages[$n][] | {version, version_normalized}]}}' > "$f.new"
  mv "$f.new" "$f"
done

# NuGet flat-container listings (nuget/<id>.json), stored as `jq .` output with no
# other edit. NuGet publishes no checksum for them; review the diff by hand.
mkdir -p "$here/nuget"
for p in newtonsoft.json serilog xunit; do
  curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 -f -A ard-lts-scanner \
    "https://api.nuget.org/v3-flatcontainer/$p/index.json" | jq . > "$here/nuget/$p.json.new"
  mv "$here/nuget/$p.json.new" "$here/nuget/$p.json"
done

# JavaScript fixtures (npm/pnpm-outdated.json, npm/yarn-outdated.ndjson): real
# `pnpm outdated --format json` and `yarn outdated --json` output for a project
# with left-pad@1.0.0 and semver@^6.0.0, run from the lockfile alone (no
# node_modules). The undeclared `ms` entry in pnpm-outdated.json is added by
# hand for the test that ignores names the manifest does not declare; it is
# re-added here. Both tools exit 1 when something is outdated.
js=$(mktemp -d)
trap 'rm -rf "$js"' EXIT
export HOME=$js npm_config_cache=$js/cache npm_config_store_dir=$js/store YARN_CACHE_FOLDER=$js/yarn
mkdir "$js/pnpm" "$js/yarn"
for d in pnpm yarn; do
  printf '{"name":"fixture","version":"1.0.0","private":true,"dependencies":{"left-pad":"1.0.0","semver":"^6.0.0"}}\n' > "$js/$d/package.json"
done
(cd "$js/pnpm" && pnpm install --lockfile-only --ignore-scripts >&2 &&
  { pnpm outdated --format json > out.json || [ $? -eq 1 ]; })
jq '. + {ms: {current: "1.0.0", latest: "2.1.3", wanted: "1.0.0", isDeprecated: false, dependencyType: "dependencies"}}' \
  "$js/pnpm/out.json" > "$here/npm/pnpm-outdated.json"
(cd "$js/yarn" && yarn install --ignore-scripts >&2 && rm -rf node_modules &&
  { yarn outdated --json > "$here/npm/yarn-outdated.ndjson" || [ $? -eq 1 ]; })
