# Plan for #884

## Implementation

### Steps
1. **`internal/roles/scanners/lts/nuget.jq` (new)**: pure jq, valid on jq 1.6. Input `--arg dir DIR --arg path PATH --slurpfile x manifest.json` (the manifest converted by `yq -p=xml -o=json`). Emit one normalized record per direct dependency: `{ecosystem:"nuget", dir, path, package, current}` (latest/major/blocked are added in step 2). Rules:
   - `*.csproj`, `*.fsproj`, `*.vbproj`: every `Project.ItemGroup[].PackageReference` (yq gives an object for one item and an array for several; normalize both). `Include` attribute (yq key `+@Include`) is the id; the version is the `+@Version` attribute or a child `Version` element. Skip, with a `skip` record that the scan prints to stderr: no version (central management, which the props file reports), `$(Prop)` values, floating `*` versions, `Update=` items, `PrivateAssets=all` is NOT skipped (still direct).
   - `Directory.Packages.props`: every `PackageVersion` (`Include`, `Version`). It is the manifest for central management, so `dir` is its directory.
   - Version range `[1.2.3,2.0)` or `1.2.3`: the current version is the lower bound; an exclusive/unbounded lower bound or an unparsable value is skipped with a stderr line. Dedupe by package id (first wins).
   - Ids must match `^[A-Za-z0-9._-]{1,100}$`; otherwise skip with a stderr line. This is what keeps repo text out of the URL.
   - Malformed shape (root not an object, Include not a string) calls `error(...)` so the run fails closed.
2. **`internal/roles/scanners/lts/nugetlatest.jq` (new)**: input `--slurpfile recs`, `--slurpfile idx` (one flat-container `index.json` per package, tagged by lowercase id). Latest = highest stable version (drop any version containing `-`; compare dotted numeric segments, ignoring `+build`). Output records for packages whose latest is greater than `current`, with `latest`, `major` (first numeric segment greater), `blocked:false`. A current version that is itself a pre-release counts as its numeric core. Empty `versions`, or no stable version, calls `error(...)`.
3. **`internal/roles/scanners/lts/scan`**: 
   - Step 1 `find`: add `-name '*.csproj' -o -name '*.fsproj' -o -name '*.vbproj' -o -name Directory.Packages.props` (prune list unchanged).
   - Tool check: `need yq` also when any of those files exists (yq 4.54.3 is already pinned in the Dockerfile and reads XML; no new tool, so no new checksum). Header comment: update Tools and Network lines (`api.nuget.org` only).
   - New NuGet step after the last existing language step (Composer, currently the final one; check `grep -n '^# [0-9]' scan` and number it next) and before the final `outdated.jq` call: for each manifest run `yq -p=xml -o=json '.' "$f" > "$tmp/nuget.N"` (reads the file only; MSBuild is never run, no restore, so no project code), then `nuget.jq`; failure dies with `cannot parse <path>`.
   - Collect the distinct lowercase ids; for each fetch `https://api.nuget.org/v3-flatcontainer/<id>/index.json` with the same `curl --proto =https --tlsv1.2 ... --max-filesize 10M` form as the endoflife step, writing `$tmp/nuget/<id>.json`. Any non-200 (a 404 means a private or unknown package, which is out of scope), curl failure or non-JSON body dies with a clear stderr line naming the id. Cap at 200 distinct ids (die above, fail closed). No credentials, no `NuGet.Config` is read.
   - Run `nugetlatest.jq`, append the records to `deps.jsonl`, and let the existing `outdated.jq` produce findings (fingerprint `outdated:nuget:<dir>:<package>`, group `nuget:<dir>`, title `<pkg> <cur> → <latest> (<dir>/<file>)`, medium for a new major, low otherwise). No change to `outdated.jq`.
4. **`internal/roles/lts_test.go`**: extend the fake `curl` in `newLtsEnv` (currently keys on the last URL segment) so a URL containing `/v3-flatcontainer/<id>/index.json` serves `testdata/lts/nuget/<id>.json`, 404 otherwise (honour `CURL_FAIL`). Add the tests below. The existing yq-less variant of the env skips on hosts where yq is installed; keep that pattern.
5. **`internal/roles/testdata/lts/nuget/` (new)**: `*.json` recorded flat-container responses (see Network inputs) and fixture manifests as inline strings in the tests (testdata dirs are skipped by the scanner, so tests write them to a temp repo, as `TestLtsScanHermetic` does). Add a "NuGet fixtures" section to `internal/roles/testdata/lts/CAPTURE.md`: date, URL pattern, that responses are stored as `jq .` with no edits, and the yq XML shape (`+@Include`) the parser relies on. Extend `internal/roles/testdata/lts/regen.sh` (it lists each fetched fixture, as for rubygems, PyPI, crates and Packagist) with a NuGet loop writing `nuget/<id>.json` as `jq .` output, and add one row per file to the "Fetched files (per-file record)" table in CAPTURE.md (url, date, status 200, sha256 of the raw body, verified_by `none (NuGet publishes no checksum; reviewed by hand)`, path), as the Composer stage did. Also extend the Tools/Network header comment lists in `scan` and the Dockerfile header comment ("The NuGet check adds no tool: yq reads project XML"); the Dockerfile is otherwise unchanged. Keep the yq "only when" condition in step 3 in sync with the header comment.
6. **`docs/proposal.md`**: scanner table row for lts (add `*.csproj`/`Directory.Packages.props` and the NuGet flat container) and the lts paragraph's outdated section (NuGet: parse project files with yq, never MSBuild or restore, `api.nuget.org` only, pre-releases skipped, ids validated, 404 fails closed). Do not touch `.ard/`.

### Network inputs
Recorded NuGet v3 flat-container responses, provided by the worker (role engineer has network: true). No checksum source exists: NuGet publishes no checksum for index listings, so the response is stored as received (reformatted by `jq .`), and a human reviews the diff. Nothing is written to the repo that was not fetched from these URLs. No new tools or binaries.
- `https://api.nuget.org/v3-flatcontainer/newtonsoft.json/index.json` → `internal/roles/testdata/lts/nuget/newtonsoft.json.json` (has a newer stable major than the fixture's pinned version; likely has pre-releases)
- `https://api.nuget.org/v3-flatcontainer/serilog/index.json` → `internal/roles/testdata/lts/nuget/serilog.json`
- `https://api.nuget.org/v3-flatcontainer/xunit/index.json` → `internal/roles/testdata/lts/nuget/xunit.json`
Pin the fixture manifests' versions relative to the captured lists (one minor-behind, one major-behind, one current). Optionally record real `yq -p=xml -o=json` output of a small csproj to confirm the attribute keys before writing `nuget.jq`.

### Test plan
Command: `make lint test` (targeted: `go test ./internal/roles -run Lts`). All no-network, via the fake curl.
- `TestLtsNugetGolden` in `internal/roles/lts_test.go`, driving `nuget.jq`/`nugetlatest.jq` with yq-converted JSON:
  - PackageReference with attribute Version → record; child `<Version>` element → record; single vs multiple references (object vs array).
  - Directory.Packages.props PackageVersion → record with `dir` of the props file; csproj reference without Version → skipped.
  - Range `[1.0.0,2.0)` → current `1.0.0`; `$(Prop)`, `1.*` and `(1.0,)` → skipped with stderr line.
  - Latest ignores `-beta`/`-rc` entries; a minor-behind → severity low; a major-behind → medium; current → no finding; pre-release current of the same core → handled.
  - Invalid id (e.g. contains `/` or `..`) → skipped and never requested.
- `TestLtsScanNuget` (scan end to end): csproj + fsproj + vbproj in separate dirs → one finding per dir/package, fingerprints `outdated:nuget:<dir>:<pkg>`, group `nuget:<dir>`, titles with manifest path; props file at root with a csproj beneath it → only the props file reports; skipped dirs (`vendor`, `node_modules`, `testdata`, `.git`) ignored; a package queried once when two projects share it.
- Fail closed (stdout empty, exit 1): curl failure, 404 for an id, non-JSON body, malformed XML, empty version list; exit 2 when `yq` is missing and a project file exists; no NuGet request and no yq need when there are no .NET manifests (existing scan tests still pass).
- Edge cases: UTF-8 BOM in a csproj, XML namespace attribute on `Project`, hostile text in package id/version (already covered by `outdated.jq` cleaning).

### Risk
Medium-low. Scanner script change only; no protected path (`.ard/scanners/lts/` is updated by a maintainer after merge, as the issue says), no public Go interface, no migration. Security-sensitive in that repo text feeds a URL (mitigated by the id whitelist and lowercase) and XML is parsed (yq/Go decoder, no DTD or entity fetching; no MSBuild). Merge conflicts are likely with sibling stages #878, #879 and #881, which edit the same `scan`, `lts_test.go`, `CAPTURE.md` and proposal paragraph; land them one at a time and rebase.

### Size
L (roughly 350-500 changed lines, mostly tests and fixtures; well under the block limit). Files: `internal/roles/scanners/lts/scan`, `nuget.jq` (new), `nugetlatest.jq` (new), `internal/roles/lts_test.go`, `internal/roles/testdata/lts/nuget/*.json` (new), `internal/roles/testdata/lts/CAPTURE.md`, `docs/proposal.md`.
