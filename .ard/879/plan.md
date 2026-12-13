# Plan for #879

## Implementation

### Steps
1. **New `internal/roles/scanners/lts/pypi.jq`** (new). Pure jq, valid on jq 1.6, run as `jq -c -n --arg dir D --arg path P --slurpfile m manifest.json --slurpfile lock lock.json --slurpfile pypi pypi.json -f pypi.jq`. Input is one normalized manifest record, output is the `{ecosystem:"pypi", dir, path, package, current, latest, major, blocked}` records that `outdated.jq` already consumes (same shape as `gomod.jq`). It does:
   - `norm`: PEP 503 name (`ascii_downcase`, runs of `-_.` to `-`).
   - Parse requirement strings (PEP 508): name, extras, specifiers, environment markers dropped. Keep a requirement with `==`/`===` as pinned. Otherwise the current version is the lower bound (`>=`, `~=`, `^`, `>`), and the finding body says so. Poetry `^1.2` and `~1.2` lower bound is `1.2`. A requirement with no version is skipped with a stderr note, since there is nothing to compare.
   - Current version: lockfile entry for the normalized name, if any, else the pin, else the lower bound.
   - Latest: highest version in the PyPI response's `releases` map that is not a pre-release (regex on `a|b|rc|alpha|beta|c|pre|preview|dev` segments), is not a post-/local-only oddity, and has at least one non-yanked file (`yanked != true`). Do not use `info.version` blindly. It is only a cross-check, because it may be a pre-release or yanked.
   - `major`: the numeric first component of latest is greater than that of current.
   - `blocked`: the manifest specifier excludes latest (evaluate `==`, `<`, `<=`, `!=`, `~=`, `^`, `~`; if it cannot evaluate, `blocked:false`).
   - Version comparison: split on `.`, numeric components padded with zeros. Emit only where latest > current. Unparsable version raises `error("lts: ...")`.
2. **New `internal/roles/scanners/lts/pymanifest.jq`** (new). Turns the parsed manifest JSON into direct-dependency lists by kind: `requirements` (lines of text: skip comments, blank lines, `-r`/`-c`/`-e`/`--` options and URL/VCS/path requirements with a stderr note), `pep621` (`.project.dependencies`, every `.project["optional-dependencies"]` group, `.["dependency-groups"]` for uv/PDM direct groups, `.tool.uv["dev-dependencies"]`, `.tool.pdm["dev-dependencies"]`), `poetry` (`.tool.poetry.dependencies` minus `python`, plus `.tool.poetry.group.*.dependencies`; values are a string or an object with `.version`; skip entries with `git`/`path`/`url`), `pipfile` (`[packages]`, `[dev-packages]`; `"*"` means no constraint). Never reads transitive entries. Dev tools in groups count as direct dependencies of the manifest, as for Go.
3. **New `internal/roles/scanners/lts/pylock.jq`** (new). Reads `poetry.lock`, `uv.lock`, `pdm.lock` (all TOML, `[[package]]` with `name` and `version`) and `Pipfile.lock` (JSON, `default` and `develop` maps with `version: "==x"`) into a `{normalizedName: version}` map. Only used to look up the names the manifest declares.
4. **Edit `internal/roles/scanners/lts/scan`**:
   - Extend the `find` in step 1 with `-name 'requirements*.txt' -o -name pyproject.toml -o -name Pipfile`.
   - Add the kinds in step 2's `case` (no inputs.jsonl record needed, since refs.jq does not read them).
   - New step 7 after the Go block, before the final count: per manifest, convert to JSON (TOML via `yq -p toml -o json '.'`, requirements and Pipfile text through the jq program, Pipfile through `yq -p toml`), then locate the lockfile in the same directory, compute the package list, fetch each distinct normalized name once with `curl --proto =https --tlsv1.2 -sS --max-time 30 --retry 2 --max-filesize 10M -A ard-lts-scanner https://pypi.org/pypi/<name>/json` into `$tmp/pypi/<name>.json`. Validate the name against `[a-z0-9]([a-z0-9-]*[a-z0-9])?` before use, since it is untrusted. Fail closed (`die`) on a non-200 code, including 404, or on non-JSON. Append records to `$tmp/deps.jsonl` and pipe through `outdated.jq`, merging into the existing Go step so `outdated.jq` runs once. Move that call after the Python loop.
   - `need yq` also when a `pyproject.toml` or `Pipfile` or Python lockfile exists. Nothing in the project is executed: no `setup.py`, no pip, no build backend. PyPI only; a `--index-url` / `--extra-index-url` line in a requirements file or a `[[tool.poetry.source]]`/`[[tool.uv.index]]` entry is a private registry: `die "lts: private index in <path> is not supported"`.
   - Update the header comment (tools, network list: add pypi.org, findings).
5. **Edit `internal/roles/scanners/lts/Dockerfile`**: no new tool, since `yq` v4.54.3 (already pinned by version and checksum) reads TOML and `curl` and `jq` are present. Only update the header comment to say yq also parses pyproject, Pipfile and lock files. Do not change the `ARG` pins.
6. **Fixtures** under `internal/roles/testdata/lts/pypi/` (see Network inputs) and manifest fixtures under `internal/roles/testdata/lts/python/` (hand-written): `requirements.txt`, `pyproject-pep621.toml`, `pyproject-poetry.toml`, `pyproject-uv.toml` with `uv.lock`, `poetry.lock`, `Pipfile` and `Pipfile.lock`. Extend `internal/roles/testdata/lts/CAPTURE.md` with a "PyPI fixtures" section: date, URLs, `jq .` only, and the pre-release/yanked cases chosen.
7. **Edit `internal/roles/lts_test.go`**: add `TestLtsPypiGolden` (jq program level) and extend `ltsEnv` so the fake `curl` serves `https://pypi.org/pypi/<name>/json` from `testdata/lts/pypi/<name>.json` (404 for an unknown name), and the `yq` real binary is used or a fake like the go one if yq is missing in CI (follow how Chart.yaml tests do it). Add scan-level cases in `TestLtsScanHermetic`.
8. **Edit `docs/proposal.md`**: the scanner table row for lts (line ~240) and the "The lts scanner" paragraph (line ~259): add "PyPI JSON API for outdated direct Python dependencies (requirements, pyproject PEP 621/Poetry/PDM/uv, Pipfile; lockfile version else range lower bound)". Keep `make docs-check` green.

### Network inputs
The worker (role engineer, network: true) records these in its run; nothing is fetched in unit tests. No publisher checksum file exists for PyPI JSON, so there is nothing to pin; each file is stored as `jq .` output of one response, reviewed by hand, date recorded in CAPTURE.md.
- `https://pypi.org/pypi/requests/json` → `internal/roles/testdata/lts/pypi/requests.json` (normal case; trim `releases` to a few versions plus a pre-release if present, keeping the shape).
- `https://pypi.org/pypi/django/json` → `internal/roles/testdata/lts/pypi/django.json` (new major vs. old lock, pre-releases such as `rc`/`b`).
- `https://pypi.org/pypi/flask/json` → `internal/roles/testdata/lts/pypi/flask.json`.
- `https://pypi.org/pypi/pyyaml/json` → `internal/roles/testdata/lts/pypi/pyyaml.json` (name normalisation case `PyYAML`).
If a real release with a yanked file is not available in these, hand-edit one release's file entry to `"yanked": true` and say so in CAPTURE.md.

### Test plan
Command: `go test ./internal/roles/ -run Lts` then `make lint test`.
- requirements `requests==2.0.0` vs latest 2.x: one finding, low, file `internal/roles/lts_test.go`.
- requirements `django>=3.2`, no lock: current `3.2`, body says range lower bound, severity medium (newer major).
- PEP 621 with optional group: both groups produce findings; `[dependency-groups]` too.
- Poetry `^1.0` with `poetry.lock` pin 1.4.0: current is 1.4.0 (lock beats range); `blocked` true when the caret excludes latest.
- uv project with `uv.lock`: lock version used; transitive packages in the lock are not reported.
- Pipfile + `Pipfile.lock`.
- Pre-release: PyPI has `5.0rc1` newer than `4.2.1`: latest is `4.2.1`. Yanked: newest release's files all yanked is ignored.
- PEP 503: `PyYAML`, `Foo_Bar.baz` map to `pyyaml`, `foo-bar-baz`; fingerprint uses the normalized name.
- Fingerprint `outdated:pypi:<dir>:<pkg>`, group `pypi:<dir>`, title with arrow, never `high`; manifest in a subdirectory; `vendor`/`node_modules`/`testdata` ignored.
- Edge: `-r other.txt`, `-e .`, URL requirement, markers `; python_version<"3.9"`, extras `pkg[extra]`, no version (skipped).
- Fail closed (exit 1, empty stdout): PyPI 404, 500, non-JSON body, unparsable lock, private `--index-url`. Missing `yq` exits 2.
- Up-to-date dependency produces no finding.

### Risk
Medium. The jq PEP 440 handling is approximate (epochs, post and local versions are handled conservatively), and the scanner closes issues on absence, so a parsing slip silently closes findings; fail-closed paths cover errors. It runs no project code. Protected paths: none touched (`.ard/` is not edited; a maintainer copies the role to `.ard/scanners/lts/` in a follow-up). Sibling stages edit the same `scan` and `Dockerfile`, so expect merge conflicts. No migrations or concurrency.

### Size
L. Files: `internal/roles/scanners/lts/{pypi.jq,pymanifest.jq,pylock.jq,scan,Dockerfile}`, `internal/roles/lts_test.go`, `internal/roles/testdata/lts/{CAPTURE.md,pypi/*,python/*}`, `docs/proposal.md`.
