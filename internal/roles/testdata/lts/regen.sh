#!/bin/sh
# Regenerates the real endoflife.date fixtures in api/ (go, nodejs, python,
# debian, ubuntu, alpine-linux, redis, nginx, angular) and the rubygems ones. Run it inside the pinned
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
