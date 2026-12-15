# Plan for #1094

## Implementation

### Steps
1. `docs/site/requirements.txt`: change `pymdown-extensions>=11.0.1` to `pymdown-extensions>=14.0`. Keep the four GHSA comment lines above it unchanged (all fixes are covered by >=14.0), and add the line `# raised to 14.0 to track the latest major release`. Reason: the issue asks for the 14.0 bound; mkdocs-material 9.8.2 declares `pymdown-extensions>=11.0.1` with no upper cap, so no mkdocs-material bump is needed.
2. `mkdocs.yml` (repo root, not docs/site): no change expected. The superfences `custom_fences` entry with `fence_code_format` (line 19) is the only pymdownx use; verify it still resolves in 14.0. Edit only if the strict build fails.
3. Verify in a fresh venv: `pip install -r docs/site/requirements.txt`, then `make docs-check`. If the build breaks and cannot be fixed in mkdocs.yml, stop at the highest compatible major and record it in the PR.

### Network inputs
None. (pip installs for verification only; no file lands in the repository.)

### Test plan
- `make docs-check` (`mkdocs build --strict -d /tmp/ard-site` then `go test ./internal/docscheck/...`): the build succeeds with no warnings and the mermaid fence renders as a `<div class="mermaid">`.
- `pip install -r docs/site/requirements.txt` resolves pymdown-extensions 14.x on Python 3.12 (14.0 needs Python >=3.11.5; docs.yml uses 3.12).
- `make test` for the docs drift test.
- Failure case: if the strict build fails on the custom fence, fix mkdocs.yml or cap the version.

### Risk
Low. Docs-only dependency, no Go code. Not a protected path as far as the plan shows; `.github/workflows/docs.yml` is untouched. Issues 1095 and 1096 also edit this file, so expect a rebase.

### Size
S. Files: `docs/site/requirements.txt` (and `mkdocs.yml` only if needed).
