---
role: engineer
status: done
attempt: 1
fetched:
  - url: https://pypi.org/pypi/requests/json
    date: 2026-12-13
    status: 200
    sha256: 88e973576339a5ae2826ed73ff9447c9438774369dfaffe2094d32b8e79d907e
    verified_by: none
    path: internal/roles/testdata/lts/pypi/requests.json
  - url: https://pypi.org/pypi/django/json
    date: 2026-12-13
    status: 200
    sha256: b2b07b3df1a6eba2a93dfc44a3d4d91b68bf7633259ce76ddd35d6ce71758bbb
    verified_by: none
    path: internal/roles/testdata/lts/pypi/django.json
  - url: https://pypi.org/pypi/flask/json
    date: 2026-12-13
    status: 200
    sha256: 86c5e4171d5af304684cabbc58e98964694877c729e8fcb2714814b07f2053a6
    verified_by: none
    path: internal/roles/testdata/lts/pypi/flask.json
  - url: https://pypi.org/pypi/pyyaml/json
    date: 2026-12-13
    status: 200
    sha256: 699f9c3918811ad815b4cfac1e5bf3e33d92fbf55997f0f3049a9b6b316c3a60
    verified_by: none
    path: internal/roles/testdata/lts/pypi/pyyaml.json
---
Adds the Python stage of the outdated-direct-dependency check to the built-in lts scanner. It reads requirements, pyproject (PEP 621, Poetry, PDM, uv) and Pipfile manifests as data, takes the current version from the lockfile, a pin, or the range's lower bound, and compares with PyPI metadata, ignoring pre-releases and yanked releases.

## Changes
- `scanners/lts/pymanifest.jq`, `pylock.jq`, `pypi.jq` (new): manifest parsing with PEP 503 names, lockfile lookup, PyPI comparison (latest, major, blocked, dedupe per directory and package).
- `scanners/lts/scan`: new step 9 (yq for TOML, one pypi.org request per validated name, fail closed, private index fails); manifests excluded from the reference extraction; yq required only when a pyproject.toml or Pipfile exists.
- `scanners/lts/outdated.jq`: optional `note` shown in the body (range lower bound); other output unchanged.
- `scanners/lts/Dockerfile`: comment only, no new tool.
- `testdata/lts/pypi/*` (recorded, trimmed PyPI answers), `python/*` (hand-written manifests and lockfiles), `regen.sh`, `CAPTURE.md`.
- `lts_test.go`: fake curl serves PyPI; new golden tests for the three jq programs and `TestLtsScanPython` with fail-closed cases; `roles_test.go` and `initcmd_test.go` embedded file lists.
- `docs/proposal.md`: lts table row and scanner paragraph.

## Testing
`go test ./internal/roles/` (all pass, about 2 minutes), `go test ./internal/initcmd/ ./internal/docscheck/` pass. Tests cover pre-release, dev, local, yanked (fully and partly) and empty releases, PEP 503 names, each manifest and lock type, blocked constraints, dedupe, skipped directories, and failures (404, 500, non-JSON, curl error, bad TOML or lock, private index, invalid name, missing yq exits 2).

## Open issues
- `make lint` stops on a gofmt parse error in existing `internal/roles/testdata/docs/skips/src/_x.go`, unrelated to this change. `mkdocs` is not installed here, so `make docs-check` was not run (docscheck tests pass).
- PyPI publishes no checksum, so fixtures are unverified (`verified_by: none`); they are `jq` output trimmed by `regen.sh` and need review.
- Version comparison in jq is approximate for exotic PEP 440 versions. A name locked twice takes the last lock entry.
- Sibling stages edit the same files, so merge conflicts are likely. A maintainer must copy the role to `.ard/scanners/lts/` after merge.
