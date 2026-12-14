# Plan for #951

## Implementation

### Steps
1. `docs/site/install.md`, line 7 (the Docker bullet in the requirements list): replace "(the cve, docs and lint scanners)" with the nine roles verified from `internal/roles/**/Dockerfile`. Scanners: cve, docs, error-codes, lint, lts, missing-tests, trufflehog, trufflehog-history. Reviewer: security-review. Suggested text: "Docker, only for roles that ship a `Dockerfile`: the cve, docs, error-codes, lint, lts, missing-tests, trufflehog and trufflehog-history scanners and the security-review reviewer. The other starter roles (the architecture scanner, the eng-review, license-review and product-manager-review reviewers, and the triage and worker roles) run as host subprocesses." Before writing, re-run `find internal/roles -name Dockerfile` and `ls internal/roles/*/*` to confirm the list, and confirm the triage and worker directories have no Dockerfile.
2. Optional, same line: link to `roles/index.md`, which already explains that a role with a `Dockerfile` runs in Docker. Do not add a new page, so `mkdocs.yml` stays untouched.
3. In the PR, note the audit claim was checked and holds: nine Dockerfiles, matching the issue. Keep the wording consistent with #950 (lts scanner docs); the two do not edit the same file.

### Network inputs
None.

### Test plan
- Docs-only, so there are no code tests. Run `find internal/roles -name Dockerfile` and check each role is named in the new line and that no role without a Dockerfile is listed as needing Docker.
- If the docs site builds locally (`mkdocs build --strict`, when mkdocs is installed), confirm the page still builds and the link resolves.

### Risk
Low. One line of operator documentation, with no code, config or protected paths.

### Size
S. Files: `docs/site/install.md`.
