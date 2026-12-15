# Plan for #1095

## Implementation

### Steps
1. `docs/site/requirements.txt`: change line `certifi>=2026.10.18` to `certifi>=2026.11.20`. Leave the comment above it (the advisory fixed in 2026.10.18) unchanged, since it is still true and the new floor covers it. Do not touch the idna or pymdown-extensions lines (sibling issues).
2. Before editing, the worker confirms 2026.11.20 exists on PyPI (`pip index versions certifi` or the PyPI JSON page). If it does not exist, stop and report.

### Network inputs
None. The change is a version string; pip fetches it at docs build time.

### Test plan
- Case: docs drift test. Input: edited requirements.txt. Expected: `make test` passes (Makefile line 74 says the docs drift test is part of it).
- Case: `make lint test` before commit.
- Optional: `pip install -r docs/site/requirements.txt` in a throwaway venv resolves with certifi >= 2026.11.20.
- Failure case: version not on PyPI, so keep the old floor and report.

### Risk
Low. Docs-only dependency floor; the file is not in merge.protected_paths. The workflow in .github/workflows/docs.yml installs this file but is not changed.

### Size
S. Files touched: `docs/site/requirements.txt` (1 line).
