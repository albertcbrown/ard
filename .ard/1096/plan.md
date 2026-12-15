# Plan for #1096

## Implementation

### Steps
1. `docs/site/requirements.txt`: change the line `idna>=3.15` to `idna>=3.22`. Keep the comment above it (`# idna: GHSA-65pc-fj4g-8rjx fixed in 3.15`) unchanged; it records the advisory fix version, which the new floor still covers. PyPI lists 3.22 as the latest release. Touch no other line (certifi and pymdown-extensions have their own issues, #1095 and #1094).

### Network inputs
None.

### Test plan
- Case `docs-requirements-resolve`: in a throwaway virtualenv outside the repo, run `pip install --dry-run -r docs/site/requirements.txt`. Expected: it resolves with idna >=3.22 and no conflicts.
- Case `docs-build`: if mkdocs is installed, run `mkdocs build` against the docs site config. Expected: the build succeeds. The Go test command (`go test ./...`) is unaffected by this change.
- Edge case: mkdocs 1.6.1 and mkdocs-material 9.8.2 pin no idna upper bound. A resolver conflict would be a failure case, and the worker should then report it.

### Risk
Low. This is a lower-bound bump in a docs-only requirements file. It is not a protected path, and it touches no public interface, migration, security code or concurrency. The only overlap is with #1095 and #1094, which edit the same file in other lines, so merge conflicts are possible.

### Size
S (1 changed line). File touched: `docs/site/requirements.txt`.
