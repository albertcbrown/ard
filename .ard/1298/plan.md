# Plan for #1298

## Implementation

### Steps
1. `docs/site/requirements.txt`: change the last line `pymdown-extensions>=14.0` to `pymdown-extensions>=14.0.1`. Keep the existing GHSA comment lines. Update the comment line `# raised to 14.0 to track the latest major release` to `# raised to 14.0.1 to track the latest release`. This is the only edit; the scanner reads the lower bound.
2. Do not touch `mkdocs-material` (`==9.8.2` pin): issue #1297 handles it, and it edits the same file, so whichever lands second needs a rebase.

### Network inputs
None.

### Test plan
- Case `docs-build-strict`: install `docs/site/requirements.txt` into a venv, then run `make docs-check` (`mkdocs build --strict -d /tmp/ard-site`, then `go test ./internal/docscheck/...`). Expected: both pass.
- Case `bound-parsed`: `pip install --dry-run -r docs/site/requirements.txt` resolves pymdown-extensions at 14.0.1 or later.
- Repository test command: `make test`. No Go tests change.
- Failure case: if the strict build warns with 14.0.1, report it rather than weakening the build.

### Risk
Low. It is a patch release of a docs-only dependency, and the file is not in merge.protected_paths. It has no public interface, migration, security or concurrency impact.

### Size
S (about 2 changed lines). Files: `docs/site/requirements.txt`.
