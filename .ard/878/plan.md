# Plan for #878

## Implementation

### Steps
1. **`internal/roles/scanners/lts/npm.jq` (new)**: normalise package-manager output into the records `outdated.jq` takes (`{ecosystem:"npm", dir, path, package, current, latest, major, blocked}`). Run as `jq -c -n --arg dir D --arg path D/package.json --slurpfile o out.json --slurpfile m package.json -f npm.jq`. Handle three shapes: `npm outdated --json` (object keyed by name with `current`, `wanted`, `latest`), `pnpm outdated --format json` (object keyed by name with `current`, `latest`, `wanted`), `yarn outdated --json` classic (NDJSON; the `type:"table"` record's `data.body` rows `[name,current,wanted,latest,type,url]`). Keep only names declared directly in `dependencies`, `devDependencies`, `optionalDependencies` or `peerDependencies` of that `package.json`; skip rows with empty `current` or `latest`, and rows where `latest` equals `current`. `major` = major number of `latest` greater than that of `current`; `blocked` = `wanted != latest`. Call `error(...)` on an unexpected shape so the scan fails closed.
2. **`internal/roles/scanners/lts/scan`**: add a section after the Go section (append to `$tmp/deps.jsonl`, and keep the `outdated.jq` call after it). For every `*/package.json` in `files.txt` (each workspace member is its own manifest dir; `find` already prunes `node_modules`, `vendor`, `testdata`, `.git`) choose the manager from the lockfile in that directory: `package-lock.json` or `npm-shrinkwrap.json` -> npm; `pnpm-lock.yaml` -> pnpm; `yarn.lock` -> yarn classic (with `.yarnrc.yml` present: berry, stderr `lts: skip <dir>: yarn berry not supported`); `bun.lock`/`bun.lockb` -> stderr skip line, not a failure. Workspace members without their own lockfile use the nearest ancestor lockfile inside the repo: run the tool there and filter by the member's `package.json`. With no lockfile, fall back to `npm view <pkg> dist-tags.latest --json` per declared name, taking `current` from the declared range only when it is a plain version (skip `*`, `file:`, `git+`, `workspace:`). `need npm`/`pnpm`/`yarn` only when such a manifest exists (exit 2 when missing). Run each tool in a subshell with `HOME`, `npm_config_cache`, `npm_config_store_dir`, `YARN_CACHE_FOLDER`, `COREPACK_HOME` under `$tmp`, `npm_config_ignore_scripts=true`, audit/fund/update-notifier off, `npm_config_registry=https://registry.npmjs.org/`, `--userconfig /dev/null --globalconfig /dev/null`, and `NPM_TOKEN`/`NODE_AUTH_TOKEN` unset. The tools exit 1 when something is outdated: accept exit 0 or 1 only when stdout parses as JSON; anything else is `die "<tool> outdated failed in <dir>: <first stderr line>"`. Auth/private-registry errors fail closed that way. Update the header comment (tools, network, exit codes).
3. **`internal/roles/scanners/lts/Dockerfile`**: in the `tools` stage add pinned Node.js LTS (tarball from nodejs.org, sha256 read from that release's `SHASUMS256.txt`) which brings npm, pnpm (release binary, checksum from its release checksum file) and yarn classic 1.22.x (checksum from the publisher's file). Use the newest releases at least two weeks old, as for yq. Copy into the final stage. Do not pin bun. Update the header comment.
4. **`internal/roles/testdata/lts/npm/` (new)**: fixtures in the documented tool output shapes: `npm-outdated.json`, `pnpm-outdated.json`, `yarn-outdated.ndjson`, registry `dist-tags` responses, plus malformed variants. Document them, tool versions and checksum sources in `testdata/lts/CAPTURE.md`.
5. **`internal/roles/lts_test.go`**: extend `newLtsEnv` with fake `npm`, `pnpm`, `yarn` scripts like the existing fake `go` (fixture picked by directory base name; env switches for failure, bad JSON, the normal exit 1; an env log of cache vars, `ignore_scripts`, `$PWD` and args). Add jq-level tests of `npm.jq` and hermetic scan subtests (see Test plan).
6. **`docs/proposal.md`**: update the lts row of the scanner table (~line 240) and the lts paragraph (~line 259): outdated direct npm/pnpm/yarn dependencies, bun skipped, registry.npmjs.org as network, tools pinned in the image.

### Network inputs
None for repository files; unit tests are offline. While editing the Dockerfile the worker (engineer, network: true) reads the publishers' checksum files (nodejs.org SHASUMS256.txt, the pnpm and yarn release checksums) and copies values from them; it never writes a checksum it did not read. Optional real tool captures may replace hand-written fixtures after manual review.

### Test plan
Command: `make lint test` (or `go test ./internal/roles/ -run Lts`). Cases in `internal/roles/lts_test.go`, fixtures in `testdata/lts/npm/`:
- npm project (package-lock.json; one minor and one major update): findings `outdated:npm:.:<pkg>`, severities low and medium, title `pkg cur → latest (package.json)`, group `npm:.`.
- pnpm project and yarn classic project: same expectations from their output shapes.
- Workspace with root plus `packages/a` and `packages/b`: findings per manifest dir, only deps declared by each member.
- dev, peer and optional deps included; an undeclared (transitive) name in tool output is ignored.
- `wanted != latest` adds the constraint-blocks body line.
- No lockfile: registry fallback through a fake `npm view`; non-version ranges skipped.
- bun lockfile and yarn berry: stderr `lts: skip` line, exit 0, no finding.
- Fail closed: tool exit 2, exit 1 with non-JSON stdout, malformed JSON, unexpected shape, registry 401: non-zero exit, empty stdout.
- Missing `npm` with a package.json present: exit 2.
- Env safety: caches inside the temp dir, ignore_scripts true, `install` never invoked, `node_modules` and `testdata` skipped.
- Existing eol tests (including `engines.node`) still pass.

### Risk
Medium. Security-sensitive: it runs package managers in untrusted repositories, so scripts are disabled, `.npmrc` ignored, corepack not used and berry skipped. The worker must verify with the pinned versions that `npm outdated` and `pnpm outdated` (and yarn classic) work without `node_modules`; if one needs it, use lockfile parsing plus registry lookups instead, never an install. No protected paths touched; the finding shape is unchanged. Siblings #879 to #884 edit the same `scan`, Dockerfile and proposal paragraph, so conflicts are likely.

### Size
L. Files: `internal/roles/scanners/lts/scan`, `internal/roles/scanners/lts/npm.jq` (new), `internal/roles/scanners/lts/Dockerfile`, `internal/roles/lts_test.go`, `internal/roles/testdata/lts/npm/*` (new), `internal/roles/testdata/lts/CAPTURE.md`, `docs/proposal.md`.
