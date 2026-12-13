# Plan for #881

## Implementation

### Steps
All paths are under `internal/roles/` unless stated. No new tool is added to the image: `yq` (pinned v4.54.3, already in `scanners/lts/Dockerfile`) reads XML (`yq -p=xml -o=json`) and TOML (`yq -p=toml -o=json`), and parsing runs no project code, so `mvn` and `gradle` are never run (the issue's preferred route; `versions:display-dependency-updates` runs plugins). The Dockerfile is therefore unchanged.

1. `scanners/lts/maven.jq` (new). Input: `$pom` (yq JSON of one `pom.xml`) plus `$dir`, `$path`. Output: one JSON line per direct dependency `{group, artifact, version}`. Take `.project.dependencies.dependency` (object or array, since yq yields an object for a single element). Resolve `${prop}` from `.project.properties` of the same pom, plus `project.version`/`project.groupId`; no parent or imported BOM resolution. Skip, with a `{skip: "..."}` record that the script prints to stderr, a dependency with no version, an unresolved property, or a range such as `[1.0,2.0)`. Skip scope `import` and `<dependencyManagement>` (not direct dependencies). Pure, valid on jq 1.6.
2. `scanners/lts/gradle.jq` (new). Two entry modes selected by `$kind`:
   - `catalog`: input is yq JSON of `gradle/libs.versions.toml`. Read `[libraries]`; each entry is `"g:a:v"`, `{module = "g:a", version = "x"}`, `{module, version.ref = "name"}` or `{group, name, version...}`. Resolve `version.ref` from `[versions]`. Entries with `version.strictly/require/prefer` take that literal; no version means skip with a reason. `[plugins]` and `[bundles]` are ignored.
   - `script`: input is the text of `build.gradle(.kts)`. Extract only simple literal coordinates: `implementation|api|compileOnly|runtimeOnly|testImplementation|... ("g:a:1.2.3")` or `'g:a:1.2.3'`, by regex in jq (`scan`). Anything with `$`, `+`, `latest.release`, ranges, `project(...)`, `libs.` accessors or `platform(...)` is skipped. A script from which nothing can be extracted emits `{skip: "<path>: Gradle script not parsed (not a version catalog or literal coordinates)"}`.
   Never run `./gradlew` or `gradle`.
3. `scanners/lts/mavenlatest.jq` (new). Input: `maven-metadata.xml` as yq JSON plus the current version. Candidate list = `.metadata.versioning.versions.version` (array or single). Drop pre-releases: case-insensitive qualifiers `alpha|beta|rc|cr|m<digits>|milestone|snapshot|preview|ea|dev|b<digits>`. Prefer `<release>` when it is stable, else the highest stable version (numeric-aware compare on dot/dash-split tokens; do not trust list order). Emit `{latest, major}` where `major` is true when the first numeric component of latest is greater than that of current. If there is no stable version, or the metadata lacks `versioning`, `error(...)` so the run fails closed. Unit-test the comparator.
4. `scanners/lts/scan`:
   - Add `pom.xml`, `build.gradle`, `build.gradle.kts` and `libs.versions.toml` to the `find` manifest list (the existing prune of `.git`, `vendor`, `node_modules`, `testdata` stays). Only `libs.versions.toml` under a `gradle/` directory counts. In the `inputs.jsonl` loop, `continue` for these (they are not eol/refs inputs; refs.jq must not see them).
   - `need yq` also when any `pom.xml` or `libs.versions.toml` exists (exit 2 if missing, as today).
   - New step 7, after the Go step and before the `outdated.jq` call (the call stays single so all ecosystems share it): for each manifest, `yq` to JSON (parse error is `die` for pom and catalog, since a manifest we cannot parse could hide dependencies and an absent finding closes issues; a `.gradle` script is never a failure, only a skip line). Run maven.jq/gradle.jq to get coordinates; print skips as `lts: <reason>` on stderr.
   - Registry lookup: one `curl` per distinct `group:artifact` across the run, to `https://repo1.maven.org/maven2/<group with . replaced by />/<artifact>/maven-metadata.xml`, with the same flags as the endoflife step (`--proto =https --tlsv1.2 --max-time 30 --retry 2 --max-filesize 10M -A ard-lts-scanner`). Validate group and artifact against `^[A-Za-z0-9_.-]+$` before building the URL (repo text must never steer a URL; a bad name is a skip line). HTTP 404 means the artifact is not on Central: print a stderr line and skip that dependency (private registry is out of scope; the issue says to fail closed with a clear line, so make it `die` for any non-200/404 status or curl failure, and a skip-with-line only for 404, which is what a private or internal artifact returns). Other statuses, empty or non-XML bodies: `die`.
   - Gradle and Maven share one `ecosystem` value per tool: `maven` and `gradle`. Records are `{ecosystem, dir, path, package: "g:a", current, latest, major, blocked: false}` appended to `$tmp/deps.jsonl` only when latest differs from current and is newer. Current at or above latest yields no record.
   - Update the header comment (tools, network: `repo1.maven.org`, new ecosystems, skip behaviour).
5. `scanners/lts/outdated.jq`: no change needed (it takes `major`). Only touch it if the Maven record needs it; keep the title shape `<g:a> <cur> → <lat> (<path>)`.
6. `docs/proposal.md`: in the lts scanner paragraph (line starting `**The lts scanner**`) extend the outdated sentence to Java/Kotlin: poms and Gradle version catalogs/literal coordinates parsed with `yq`, Maven Central metadata only, pre-release filtering, `major` gives `medium`, unparseable Gradle scripts skipped with a stderr line, a malformed pom or catalog or any registry failure fails the run. Update the lts scanner table row (about line 240) sources: `maven-metadata.xml` from Maven Central. Keep the rest, and mind concurrent edits by #878-#884 to the same paragraph (rebase and merge text, do not overwrite).
7. `testdata/lts/` (new files, see test plan) and `testdata/lts/CAPTURE.md`: add a "Maven Central metadata fixtures" section (date, URLs, hand-reviewed). Also update the `regen.sh` only if the real captures are scripted; otherwise leave it.
8. `lts_test.go`: extend `newLtsEnv`'s fake curl, which maps a URL to `api/<last segment>.json`, to also serve `testdata/lts/maven/<artifact>.xml` for URLs ending in `maven-metadata.xml` (use the second-to-last segment, with `MAVEN_404`/`CURL_FAIL` switches). Add the cases below. `yq` must then be present in the env for these cases (`newLtsEnv(t, true)`); the helper already skips if `yq` is missing.

### Network inputs
None. The metadata fixtures are small hand-reviewed `maven-metadata.xml` files in the documented Maven Central shape. The worker has network and may replace them with real captures (`curl https://repo1.maven.org/maven2/<g>/<a>/maven-metadata.xml`) and record the date in CAPTURE.md, but nothing needs a checksum or a pinned tool.

### Test plan
Command: `make lint test` (Go tests in `internal/roles`; `go test ./internal/roles -run Lts`). No network.
- `maven pom literal and property versions` (`lts_test.go`, fixture `testdata/lts/maven/pom.xml`): deps with literal version, `${junit.version}` property, one with unresolved property (skip line), one `scope=import`/`dependencyManagement` (ignored), one single-`dependency` pom. Expect findings `outdated:maven:.:org.junit.jupiter:junit-jupiter-api` etc., severity low, one per dep.
- `maven major update is medium`: current 2.x, latest 3.x gives `medium`; same major gives `low`.
- `maven prerelease skipped`: metadata whose `<release>` is `5.0.0-RC1` and versions include `4.9.1`, `5.0.0-M2`, `5.0.0-SNAPSHOT`: latest must be `4.9.1`.
- `maven current already latest`: no finding.
- `maven nested module dir`: `svc/api/pom.xml` gives fingerprint `outdated:maven:svc/api:...`, group `maven:svc/api`, title with `(svc/api/pom.xml)`.
- `gradle version catalog`: `gradle/libs.versions.toml` fixture covering string, `module=`, `version.ref`, `group/name` forms; expect findings with `outdated:gradle:.:g:a`, `[plugins]` ignored.
- `gradle simple literal coordinates`: `build.gradle.kts` with `implementation("g:a:1.0")` is found; `implementation(libs.foo)`, `"g:a:$v"`, `"g:a:+"`, `project(":x")` are skipped.
- `gradle unparseable script skipped`: a script with only dynamic dependencies exits 0, stderr contains `Gradle script not parsed`, no failure and no finding.
- `gradle never runs wrapper`: a `gradlew` file in the fixture plus a fake `gradle`/`mvn` on PATH that fails the test if invoked.
- Fail closed (each: exit 1, empty stdout): curl failure, HTTP 500 for a metadata URL, non-XML/empty metadata, metadata with only pre-releases, a malformed `pom.xml`, a malformed `libs.versions.toml`.
- `maven 404 skipped with stderr line` (artifact not on Central): exit 0, stderr line, no finding for it.
- `bad coordinate not used in URL`: group containing `/` or `..` is skipped, and the fake curl records no request for it.
- `yq missing`: pom present, no yq: exit 2.
- `skip dirs`: `vendor/`, `node_modules/`, `testdata/` poms are ignored.
- jq golden tests (`TestLtsOutdatedGolden` style) for `maven.jq`, `gradle.jq`, `mavenlatest.jq`, including version comparator edge cases (`1.10` > `1.9`, `1.0.0.Final`, `-jre`/`-android` suffixes such as Guava `33.0-jre` are treated as stable).
- Existing eol and Go tests must still pass.

### Risk
Medium. The change is confined to the built-in lts role but touches the shared `scan` script that every ecosystem stage edits (#878-#884 touch the same file, Dockerfile and docs paragraph, so conflicts are likely). It is security-relevant (parses untrusted manifests, builds registry URLs from repo text; mitigated by name validation, no code execution and fail-closed). The live copy `.ard/scanners/lts/` is protected and is not edited, and no `.ard/`, `.github/` or Dockerfile change is planned, so no `merge.protected_paths` entry is hit. Version comparison heuristics may misjudge exotic qualifiers; this yields a wrong severity at worst.

### Size
L, roughly 600-900 changed lines, mostly tests and fixtures. Files: `internal/roles/scanners/lts/scan`, `maven.jq` (new), `gradle.jq` (new), `mavenlatest.jq` (new), `internal/roles/lts_test.go`, `internal/roles/testdata/lts/maven/*.xml` (new), `internal/roles/testdata/lts/maven/pom.xml` and `gradle/*` fixtures (new), `internal/roles/testdata/lts/CAPTURE.md`, `docs/proposal.md`.
