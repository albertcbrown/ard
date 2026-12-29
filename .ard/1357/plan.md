# Plan for #1357

## Implementation

### Steps
1. `docs/site/requirements.txt`: change the last line `pymdown-extensions>=14.0.1` to `pymdown-extensions>=14.1`, and the comment `# raised to 14.0.1 to track the latest release` to `# raised to 14.1 to track the latest release`. Keep the GHSA comment lines. PyPI lists 14.1 as the latest release (Python >=3.11.5), and mkdocs-material 9.8.3 requires only `pymdown-extensions>=11.0.1`, so the pinned `mkdocs==1.6.1` and `mkdocs-material==9.8.3` stay as they are.

### Network inputs
None.

### Test plan
- Case `docs-build-strict`: install `docs/site/requirements.txt` into a venv, then run `make docs-check` (`mkdocs build --strict -d /tmp/ard-site`, then `go test ./internal/docscheck/...`). Expected: both pass.
- Case `bound-parsed`: `pip install --dry-run -r docs/site/requirements.txt` resolves pymdown-extensions to 14.1 or later.
- Repository test command: `make test`. No Go tests change.
- Failure case: if the strict build warns with 14.1, report it and do not weaken the build.

### Risk
Low. It is a minor release of a docs-only dependency. The file is not a protected path, and the change touches no public interface, migration, security-sensitive code or concurrency.

### Size
S (about 2 changed lines). Files: `docs/site/requirements.txt`.
