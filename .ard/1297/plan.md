# Plan for #1297

## Implementation

### Steps
1. `docs/site/requirements.txt`: change line 2 from `mkdocs-material==9.8.2` to `mkdocs-material==9.8.3`. Change nothing else (the mkdocs pin and the commented `pymdown-extensions>=14.0` floor stay as they are). Reason: the lts scanner reports the exact pin one patch release behind.
2. Before committing, the worker confirms 9.8.3 exists on PyPI and that its metadata still allows `mkdocs==1.6.1` and `pymdown-extensions>=14.0`. If either is incompatible, stop and report instead of editing.
3. Optionally build the docs in a fresh virtualenv outside the repo (`pip install -r docs/site/requirements.txt`, then `mkdocs build --strict` from `docs/site`'s config location, if an mkdocs.yml exists). Do not commit any build output.

### Network inputs
None. The change edits a text pin; pip downloads in the optional build check are not repository files.

### Test plan
- Case `pin-updated`: `grep -n mkdocs-material docs/site/requirements.txt` shows exactly `mkdocs-material==9.8.3` (file: docs/site/requirements.txt).
- Case `docs-build`: a clean install of the requirements, then `mkdocs build --strict`, exits 0 (optional, needs network).
- Repository check: `make lint test` (no Go code changes, so it should be unaffected).
- Failure case: if pip's resolver reports a conflict with mkdocs 1.6.1 or pymdown-extensions, do not merge the pin.

### Risk
Low. Patch-level bump of a docs-only dependency. The file is not under merge.protected_paths. No public interface, migration, security-sensitive code or concurrency. Issue #1298 also edits this file (a different line), so whichever merges second may need a rebase.

### Size
S (one changed line). Files: docs/site/requirements.txt.
