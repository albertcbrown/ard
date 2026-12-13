---
role: engineer
status: done
attempt: 1
inputs:
  - path: internal/roles/testdata/lts/pypi/requests.json
    provider: worker
    url: https://pypi.org/pypi/requests/json
  - path: internal/roles/testdata/lts/pypi/django.json
    provider: worker
    url: https://pypi.org/pypi/django/json
  - path: internal/roles/testdata/lts/pypi/flask.json
    provider: worker
    url: https://pypi.org/pypi/flask/json
  - path: internal/roles/testdata/lts/pypi/pyyaml.json
    provider: worker
    url: https://pypi.org/pypi/pyyaml/json
---
Adds Python outdated-dependency checks to the lts scanner: new jq programs parse requirements, pyproject (PEP 621, Poetry, PDM, uv) and Pipfile manifests with their lockfiles, and the scan script compares them with PyPI metadata, ignoring pre-releases and yanked releases. Size L, risk medium because a parsing slip would silently close findings; no new tool pin is needed since the pinned yq reads TOML.

## Open issues
- PyPI fixtures are recorded by the worker with no publisher checksum; they must be reviewed by hand.
- Sibling language stages edit the same scan script, so merge conflicts are likely.
- A maintainer must copy the built-in role to the protected live scanner directory after merge.
