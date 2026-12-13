# Plan for #879

## Implementation

Refreshed against main (Go, JavaScript and Ruby stages are in). The scan script now ends with step 8 (Ruby) and then one `outdated.jq` call; Python is a new step 9 placed before that call, appending to `$tmp/deps.jsonl`. Follow the Ruby stage's shape (`gemlock.jq` plus `rubygems.jq`, one curl per distinct name, fail closed).

### Steps
1. **New `internal/roles/scanners/lts/pymanifest.jq`** (new). Input: one manifest record `{kind, dir, path, json|text}`. Output: direct-dependency records `{package(normalized), constraint, pinned?, group}` or `{skip: "..."}`. Normalise names per PEP 503 (`ascii_downcase`, runs of `-_.` to `-`). Kinds:
   - `requirements` (`requirements*.txt`, text): skip comments, blanks, `-r`/`-c`/`-e`/`--` options and URL/VCS/path requirements (skip record with a stderr note). `--index-url`, `--extra-index-url` or `-i` lines mean a private index: emit `{fatal: ...}` so the scan dies.
   - `pep621`: `.project.dependencies`, every `.project["optional-dependencies"]` group, `.["dependency-groups"]` (string entries only; `{include-group}` objects ignored), `.tool.uv["dev-dependencies"]`, `.tool.pdm["dev-dependencies"]` groups.
   - `poetry`: `.tool.poetry.dependencies` minus `python`, plus `.tool.poetry.group.*.dependencies`, plus legacy `dev-dependencies`; value is a string or an object with `.version`; skip `git`/`path`/`url` entries.
   - `pipfile`: `[packages]` and `[dev-packages]`; `"*"` means no constraint; skip `git`/`path`.
   - PEP 508 parsing: name, extras, specifiers; environment markers dropped; a requirement with no version is skipped with a note.
   - `[[tool.poetry.source]]`, `[[tool.uv.index]]`, `[[source]]` with a non-pypi URL: fatal (private index).
2. **New `internal/roles/scanners/lts/pylock.jq`** (new). Reads `poetry.lock`, `uv.lock`, `pdm.lock` (TOML converted to JSON by yq, `.package[] | {name, version}`) and `Pipfile.lock` (JSON `default`/`develop`, `version` like `==1.2.3`) into `{normalizedName: version}`. Used only to look up names the manifest declares, so transitive packages never appear. Skip uv's virtual workspace root entry.
3. **New `internal/roles/scanners/lts/pypi.jq`** (new). Run as `jq -c -n --slurpfile deps py.jsonl --slurpfile lock lock.json --slurpfile pypi pypi.json -f pypi.jq` (`$pypi`: name to the `/pypi/<name>/json` body). Emits `{ecosystem:"pypi", dir, path, package, current, latest, major, blocked}` records for `outdated.jq`, only where latest > current.
   - Current: lockfile version, else `==`/`===` pin, else the range's lower bound (`>=`, `~=`, `^`, `~`, `>`); a bound-only `current` must be said in the finding body (extend `outdated.jq` with an optional `note` field, shown in the body, a small additive change; keep `outdated.jq`'s other golden output unchanged).
   - Latest: highest version in `.releases` that is not a pre-release or dev release (segments `a|b|rc|alpha|beta|c|pre|preview|dev`) and has at least one file and none with `yanked == true` (all files yanked means the release is yanked). `info.version` is only a cross-check, never trusted blindly. Local versions (`+x`) ignored.
   - Version compare: numeric components padded with zeros, epoch and post handled conservatively. Unparsable current or latest: `error("lts: ...")` so the scan fails closed.
   - `major`: first numeric component of latest > that of current. `blocked`: the manifest specifier excludes latest (`==`, `<`, `<=`, `!=`, `~=`, `^`, `~`; if not evaluable, false). Valid on jq 1.6; for a name absent from `$pypi` raise an error.
4. **Edit `internal/roles/scanners/lts/scan`**:
   - In step 1's `find`, add `-name 'requirements*.txt' -o -name pyproject.toml -o -name Pipfile`; add `Pipfile`, `pyproject.toml`, `requirements*.txt` to the `case` in step 2 as `continue` (like `Gemfile`), so `refs.jq` does not see them.
   - `need yq` also when a `pyproject.toml`, `Pipfile`, `poetry.lock`, `uv.lock` or `pdm.lock` exists (lockfiles are read next to a manifest only; include them in `find` as `-name poetry.lock -o ...` is not needed, test with `[ -f ]` per manifest directory).
   - New step 9 after the Ruby block and before the `outdated.jq` call: per manifest, convert to JSON (`yq -p toml -o json '.'` with errors captured, as in the Chart.yaml branch; requirements as `jq -R -s` text), run `pymanifest.jq`, print skip records to stderr, `die` on fatal ones. Find the lock in the manifest's directory. Validate each distinct normalised name against `[a-z0-9]([a-z0-9-]*[a-z0-9])?`, at most 100 characters (untrusted), then fetch `https://pypi.org/pypi/<name>/json` with the same curl flags as the other stages (`--max-filesize 10M`, `-A ard-lts-scanner`) into `$tmp/pypi/<name>.json`; `die` on a non-200, a curl failure or a non-JSON body (404 included, as for Ruby). Merge into one object and run `pypi.jq`, appending to `$tmp/deps.jsonl`.
   - Never runs pip, setup.py or a build backend. Update the header comment (stage description, pypi.org in the network list, yq now also for TOML manifests).
5. **Edit `internal/roles/scanners/lts/Dockerfile`**: no new tool (yq v4.54.3 pinned by checksum reads TOML; jq and curl are present). Comment only: say the Python check uses yq for pyproject, Pipfile and lock files and curl for PyPI, with no new pin. Do not change `ARG`s.
6. **Fixtures**: PyPI responses under `internal/roles/testdata/lts/pypi/` (see Network inputs); hand-written manifests under `internal/roles/testdata/lts/python/` (`requirements.txt`, pep621, poetry, uv, pdm and Pipfile projects with their lockfiles). Extend `internal/roles/testdata/lts/CAPTURE.md` with a "PyPI fixtures" section (date, URLs, `jq .` only, trimming, which pre-release/yanked cases were used or hand-edited).
7. **Edit `internal/roles/lts_test.go`**: add `TestLtsPymanifestGolden`, `TestLtsPylockGolden`, `TestLtsPypiGolden` (use `ltsJQ`, `writeTemp`), and `TestLtsScanPython` modelled on `TestLtsScanJS`/the Ruby scan case: extend the fake `curl` in `newLtsEnv` to serve `https://pypi.org/pypi/<name>/json` from `testdata/lts/pypi/<name>.json` (404 otherwise, with the recorded failure modes 500 and non-JSON), and use `newLtsEnv(t, true)` for yq (skips when a system yq cannot be hidden). Add the `Pipfile`/`pyproject.toml` without yq case (exit 2) to the table at `lts_test.go:542`.
8. **Edit `docs/proposal.md`**: the lts row of the scanner table (line ~240) and the "The lts scanner" paragraph (line ~259), adding a Python paragraph after the Ruby one: manifests, lockfile-else-range-lower-bound rule, PyPI JSON API, pre-release/yanked skipping, PEP 503, fingerprint `outdated:pypi:<dir>:<package>`, `group` `pypi:<dir>`, severity, private index and registry failure fail closed, yq needed only for TOML manifests. Run `make docs-check` if present.

### Network inputs
The worker (role engineer, network: true) records these during its run; unit tests never fetch. PyPI publishes no checksum file for its JSON API, so nothing is pinned; each file is `jq .` output of one response, trimmed to a few releases keeping the shape, reviewed by hand with the date recorded in CAPTURE.md.
- `https://pypi.org/pypi/requests/json` → `internal/roles/testdata/lts/pypi/requests.json` (normal case, worker)
- `https://pypi.org/pypi/django/json` → `internal/roles/testdata/lts/pypi/django.json` (new major vs an old pin, `rc`/`b` pre-releases, worker)
- `https://pypi.org/pypi/flask/json` → `internal/roles/testdata/lts/pypi/flask.json` (worker)
- `https://pypi.org/pypi/pyyaml/json` → `internal/roles/testdata/lts/pypi/pyyaml.json` (PEP 503 case `PyYAML`, worker)
If no real release with a yanked file is available, hand-edit one file entry to `"yanked": true` and say so in CAPTURE.md.

### Test plan
Command: `go test ./internal/roles/ -run Lts`, then `make lint test`.
- requirements `requests==2.0.0`: one finding, low, title `requests 2.0.0 → <latest> (requirements.txt)` (`TestLtsScanPython`).
- requirements `django>=3.2`, no lock: current `3.2`, body notes range lower bound, severity medium (`TestLtsPypiGolden`).
- PEP 621 with an optional group and `[dependency-groups]`: all groups report (`TestLtsPymanifestGolden`).
- Poetry `^1.0` with `poetry.lock` at 1.4.0: current 1.4.0, `blocked` true when the caret excludes latest.
- uv with `uv.lock` and PDM with `pdm.lock`: lock version used, transitive lock entries not reported (`TestLtsPylockGolden`).
- Pipfile with `Pipfile.lock`; Pipfile `"*"` constraint.
- Pre-release `5.0rc1` newer than `4.2.1`: latest is `4.2.1`. Newest release fully yanked: ignored; partly yanked: kept.
- PEP 503: `PyYAML` and `Foo_Bar.baz` map to `pyyaml` and `foo-bar-baz`; fingerprint uses the normalised name.
- Fingerprint `outdated:pypi:<dir>:<pkg>`, group `pypi:<dir>`, never `high`; manifest in a subdirectory; `vendor`, `node_modules`, `testdata` skipped; two manifests in one directory do not duplicate the fingerprint (dedupe in pypi.jq).
- Edge: `-r other.txt`, `-e .`, URL requirement, marker `; python_version<"3.9"`, extras `pkg[extra]`, requirement without version (skipped with note).
- Fail closed (exit 1, empty stdout): PyPI 404, 500, non-JSON, unparsable lock or TOML, private `--index-url`, private `[[tool.poetry.source]]`. Missing `yq` with a pyproject exits 2.
- Up-to-date dependency: no finding.

### Risk
Medium. The jq PEP 440 handling is approximate, and the scanner closes issues on absence, so a parsing slip silently closes findings; the fail-closed paths and golden tests mitigate that. It runs no project code and makes requests only to pypi.org, with package names validated before use in a URL. A small additive change to `outdated.jq` (optional note) touches a shared program all stages use. Protected paths: none touched (`.ard/` and `.github/` are not edited; a maintainer copies the role to `.ard/scanners/lts/` after merge). Sibling stages (#881-#884) edit the same `scan`, `lts_test.go`, `CAPTURE.md` and `docs/proposal.md`, so expect merge conflicts. No migrations or concurrency.

### Size
L. Files: `internal/roles/scanners/lts/{pymanifest.jq,pylock.jq,pypi.jq,outdated.jq,scan,Dockerfile}`, `internal/roles/lts_test.go`, `internal/roles/testdata/lts/{CAPTURE.md,pypi/*,python/*}`, `docs/proposal.md`.
