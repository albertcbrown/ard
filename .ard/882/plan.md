# Plan for #882

## Implementation

### Steps

All paths are under the built-in role; do not touch `.ard/` (protected). yq (already pinned in the Dockerfile, mikefarah v4) reads TOML with `-p toml`, so no new tool is needed and no `cargo` binary runs (no build scripts, no project code). Registry access is `curl` only.

1. **New `internal/roles/scanners/lts/cargodeps.jq`** (new). Input: `--arg dir DIR --arg path DIR/Cargo.toml --slurpfile m manifest.json --slurpfile lock lock.json` (`lock.json` is `{}` when no lockfile). Output: one candidate JSON line per direct dependency: `{dir, path, package, req, current, skip}`.
   - Sections: `.dependencies`, `.["dev-dependencies"]`, `.["build-dependencies"]`, the same three under every `.target.*`, and, when a `[workspace]` table exists, `.workspace.dependencies` (they belong to this manifest's directory, the workspace root).
   - A value is a string (the requirement) or a table. Table rules: `workspace = true` -> drop silently (the root's `[workspace.dependencies]` entry covers it); `path` or `git` -> `skip` stderr text (`"<path>: skipping <name>: path/git dependency"`); `registry` or `registry-index` (private/alternate registry) -> `error("lts: ... alternate registry")` so the run fails closed; otherwise `req = .version` (a table with no version and no path/git is an error). Renamed deps: the crate name is `.package // key`.
   - Crate name must match `^[A-Za-z0-9_-]{1,64}$`, else error (it becomes part of a URL).
   - `current`: the entry in `Cargo.lock` `package[]` with the same `name` and a `source` starting `registry+`. If several versions exist, take the highest one that satisfies the requirement's leading major (else the highest). With no lock entry, use the requirement's first comparator with `^ ~ = < > >=` stripped (`"1"`, `"0.12"`). Requirement `*` or empty has no usable current -> skip with a stderr line.
   - Dedupe by (package) per manifest across sections.
2. **New `internal/roles/scanners/lts/cargo.jq`** (new). Input: `--slurpfile deps cg.jsonl --slurpfile idx crates.json` where `idx` is `{name: [ {vers, yanked}, ... ]}`. For each candidate, drop yanked and any `vers` containing `-` (pre-release; build metadata `+` is stripped for comparison), take the greatest by numeric (major, minor, patch) comparison. If it is greater than `current` (compared numerically), emit `{ecosystem:"cargo", dir, path, package, current, latest, major, blocked}`. No eligible version in the index, or an unparsable `vers`, is an error (fail closed).
   - `major`: `latest.major > current.major` when current major > 0; for 0.x, `latest.minor > current.minor` (or major higher); for 0.0.x, any different patch. This is Cargo's semver rule from the issue.
   - `blocked`: true when `req` is present and the latest version does not satisfy it. Implement `satisfies` for `^`, `~`, `=`, bare, `>=`, `<`, `<=`, `>` and comma-joined comparators, `*`; for any form it cannot parse, set `blocked` false (never error).
   - Pure, valid on jq 1.6 (use only features outdated.jq already relies on).
3. **`internal/roles/scanners/lts/scan`** (refreshed against main, where the Ruby, Python and Java stages already exist; follow their pattern, e.g. steps 9 and 10):
   - Step 1 `find`: add `-o -name Cargo.toml` to the name list. Step 2 `case $base`: add `Cargo.toml) continue ;;` next to the other `continue` arms, before the Dockerfile default `*)`.
   - Tool check: add `Cargo\.toml` to the `grep -Eq '/(Chart\.yaml|pyproject\.toml|...)$'` alternation that triggers `need yq`.
   - New step 11, inserted after the Java block and before the final `jq ... outdated.jq` call (that single call stays last and reads `$tmp/deps.jsonl`): for each `Cargo.toml` in `$tmp/files.txt`: `yq -p toml -o json '.' "$p" > "$tmp/cg.json" 2> "$tmp/yq.err" || die "cannot parse $p: $(head -n 1 "$tmp/yq.err" | cut -c1-300)"`; locate the lockfile by walking up from the manifest dir to `.`, nearest `Cargo.lock` (members use the root lock), parsed the same way, else write `[{}]`... (use `{}` slurped so `$lock[0]` is an object). Run `cargodeps.jq` and append its lines to `$tmp/cg.jsonl`.
   - Crate names: `jq -r 'select(.skip == null) | .package' "$tmp/cg.jsonl" | LC_ALL=C sort -u > "$tmp/cgnames.txt"`; per name validate in sh (`case $n in ""|*[!A-Za-z0-9_-]*) die ...`, length <= 64), lowercase it, compute the sparse-index path (1 letter -> `1/<n>`, 2 -> `2/<n>`, 3 -> `3/<first char>/<n>`, else `<n[0:2]>/<n[2:4]>/<n>`) and `curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 --max-filesize 10M -A ard-lts-scanner -o "$tmp/crates/$n" -w '%{http_code}' https://index.crates.io/<path>`; failure or non-200 (404 included) -> `die`. Turn the JSON-lines body into `{name: [..]}` with `jq -c -s --arg g "$n" '{($g): .}'` (die if not JSON), merge with `jq -s 'add'` as the Ruby/Python blocks do (empty-name case: `{}`).
   - `jq -c -n --slurpfile deps "$tmp/cg.jsonl" --slurpfile idx "$tmp/crates.json" -f "$dir/cargo.jq" > "$tmp/cg.out" || die ...`; print `skip` records as `lts: ...` on stderr and append the rest to `$tmp/deps.jsonl`, exactly as `py.out`/`jv.out` are handled. So `cargo.jq` takes candidates from `$deps` (not `$cand`) and passes `skip` records through.
   - Header comment of `scan`: add a Rust paragraph (cargodeps.jq, cargo.jq, yq for Cargo.toml/Cargo.lock, `https://index.crates.io/<path>`, fingerprint `outdated:cargo:<dir>:<crate>`, no `cargo` binary) and add Cargo.toml to the yq and Network lists.

4. **`internal/roles/scanners/lts/Dockerfile`**: comment only; say yq also parses `Cargo.toml`/`Cargo.lock` and curl fetches the crates.io sparse index. No new tool, so no new pin.
5. **Fixtures** (see Network inputs) and **`internal/roles/testdata/lts/CAPTURE.md`**: add a "crates.io sparse index fixtures (`crates/`)" section: capture date, URL pattern, that responses are stored as served (JSON lines), whether trimmed to whole lines (if trimming, keep every yanked/pre-release line and the newest releases), and that there is no publisher checksum for the index so none is recorded. Also extend `regen.sh` with a loop over the crate list that fetches each into `crates/<name>` (`-f`, same curl flags). Hand-written fixtures: `testdata/lts/cargo/` with `single.Cargo.toml`, `single.Cargo.lock`, `workspace.Cargo.toml` (root with `[workspace]`, `[workspace.dependencies]`, one `path` dep), `member.Cargo.toml` (uses `x.workspace = true`, a renamed dep, a `path` dep, a `git` dep, a dev and a build dep), `registry.Cargo.toml` (alternate `registry`).
6. **`internal/roles/lts_test.go`**:
   - In `newLtsEnv` fake curl: add an `https://index.crates.io/*)` arm to the existing `case $url in`, like the pypi arm: serve `testdata/lts/crates/${url##*/}` using the existing `CURL_500`, `CURL_BADJSON` and `CURL_404` switches (CURL_FAIL and CURL_LOG already apply). Add a `crates` abs path next to `pypi`/`maven`.
   - `TestLtsCargodepsGolden`, `TestLtsCargoGolden` and `TestLtsScanRust` (new, mirror the Maven/Python tests): run `cargodeps.jq` and `cargo.jq` directly through `ltsJQ` (see Test plan).
   - Add Cargo cases to `TestLtsScanHermetic` (needs `yq`, `newLtsEnv(t, true)`) and its failure table.
7. **`docs/proposal.md`**: scanner table row for `lts` (line ~240): add "`Cargo.toml`/`Cargo.lock` + crates.io sparse index for outdated direct Rust crates". In "The lts scanner" paragraph (line ~259), extend the "Outdated direct dependencies" part: Cargo stage, sections read, workspace root owns `[workspace.dependencies]`, lock-else-requirement current version, `https://index.crates.io/` only (no `cargo`, no build scripts), yanked/pre-release skipped, fingerprint `outdated:cargo:<dir>:<crate>`, severity `medium` on a new major (0.x: new minor), path/git skipped with a stderr line, alternate registry or any index failure fails the run, `yq` required only when a `Cargo.toml` exists.

Build check after each step: `go build ./...`; scripts are shell/jq so run `go test ./internal/roles/ -run Lts` after steps 3 and 6.

### Network inputs

Provider is the worker (engineer has `network: true`). Recorded once, committed as fixtures, never fetched by tests. The sparse index publishes no checksum file, so there is no verification source; the worker records the capture date and URL in CAPTURE.md and reviews each file by hand (valid JSON lines, `vers` and `yanked` present). Pinned version: the index as of the capture date.

| Landing path | URL |
|---|---|
| `internal/roles/testdata/lts/crates/serde` | https://index.crates.io/se/rd/serde |
| `internal/roles/testdata/lts/crates/rand` (0.x minor-major case) | https://index.crates.io/ra/nd/rand |
| `internal/roles/testdata/lts/crates/log` (3-letter path) | https://index.crates.io/3/l/log |
| `internal/roles/testdata/lts/crates/cc` (2-letter path) | https://index.crates.io/2/cc |
| `internal/roles/testdata/lts/crates/tokio` (yanked/pre-release lines) | https://index.crates.io/to/ki/tokio |

If a fixture is huge, trim whole lines only and say so in CAPTURE.md. Test manifests must pick `current` values that make each crate outdated or current as the tests expect, using the recorded data.

### Test plan

Command: `go test ./internal/roles/ -run Lts` (then `go test ./...`). Cases in `internal/roles/lts_test.go` unless noted.
- `TestLtsCargoGolden/single crate`: `single.Cargo.toml` + lock, serde and log behind -> findings `outdated:cargo:.:serde` and `...:log`, title `serde <cur> → <latest> (Cargo.toml)`, `low`.
- `workspace`: root `Cargo.toml` (workspace deps) at `.` and member at `crates/a` using the root lock -> fingerprints `outdated:cargo:.:<crate>` and `outdated:cargo:crates/a:<crate>`; `x.workspace = true` in the member produces nothing; group `cargo:crates/a`.
- `0.x minor is major`: rand 0.7 -> 0.8/0.9 gives `medium`; 1.x -> same-major newer gives `low`; 1.x -> 2.x `medium`; 0.0.x patch bump `medium`.
- `yanked and pre-release skipped`: tokio fixture whose newest line is yanked or `-alpha`; latest is the newest stable non-yanked.
- `current without a lock`: requirement `"1.0"` used as current; `*` skipped with a stderr line.
- `up to date`: no finding. `blocked`: requirement `"1"` with a newer major -> body says the constraint blocks it.
- `path and git skipped`: stderr contains `skipping`, no finding, exit 0.
- Index path rules for 1/2/3/4+ letter names (via scan with fake curl, or a helper test on the shell).
- Dev and build dependencies and `[target.*.dependencies]` are included.
- Scan-level (`TestLtsScanHermetic`): Cargo.toml in a `testdata` or `vendor` dir is skipped; two manifests sharing a crate trigger one fetch.
- Failure cases (code 1, empty stdout): index 404, `CURL_FAIL`, non-JSON index body, unparsable `Cargo.toml`, alternate `registry`, invalid crate name (`../x`), index with no eligible version. Missing `yq` with a `Cargo.toml` present: exit 2 (no `yq` env).
- Hostile strings in names/versions are cleaned by the existing `outdated.jq` (already covered).

### Risk

Low to medium. Shell and jq inside a built-in scanner; no protected path is touched (`.ard/scanners/`, `.ard/config.yaml`, `.github/` untouched; the live copy is updated by a maintainer later). Security-sensitive: repo text builds a URL, so the crate name is validated twice and requests go only to `index.crates.io` over HTTPS; no project code or `cargo` runs. Fail-closed is the key correctness property (absent finding closes an issue). Hand-rolled semver handling is the likeliest source of bugs, covered by the golden cases. Sibling issues 878, 879, 880 (and later 881, 883, 884) edit the same `scan`, `lts_test.go`, `CAPTURE.md`, `Dockerfile` and `docs/proposal.md`, so expect merge conflicts; land one at a time.

### Size

L: about 600 changed lines with fixtures (scan ~70, cargodeps.jq ~70, cargo.jq ~90, tests ~200, small hand fixtures, index fixtures, docs). Under the 3,000-line limit. Files: `internal/roles/scanners/lts/scan`, `cargodeps.jq` (new), `cargo.jq` (new), `Dockerfile`, `internal/roles/lts_test.go`, `internal/roles/testdata/lts/CAPTURE.md`, `regen.sh`, `testdata/lts/cargo/*` (new), `testdata/lts/crates/*` (new), `docs/proposal.md`.
