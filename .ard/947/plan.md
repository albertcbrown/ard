# Plan for #947

## Implementation

### Steps
1. Create `docs/site/kubernetes.md` (new), titled "Running on Kubernetes", in the house style of `docs/site/operations.md` and `docs/site/configuration.md` (operator voice, short sections, tables, relative links). Sections, with the sources to verify each against:
   - **What it is / when to use it**: the Local vs Kubernetes comparison table in `docs/proposal.md` ("Executors and the Reaper"). Bare Pods, no Job object; `pre` init container, isolated `agent` container, `post` container. Keep it to what an operator needs.
   - **Turning it on**: `executor: k8s` in `.ard/config.yaml` (`docs/site/configuration.md` row `executor`; `internal/config`). It is fixed for the life of `ard serve`: a later config with a different value is a config error, restart serve (proposal, "Serve wiring (#318)").
   - **Serve flags and environment variables**: a table from `internal/cli/cmd_serve.go:57-69` (flag, env var, default, meaning): `--k8s-namespace`, `--k8s-instance`, `--k8s-agent-image`, `--k8s-pod-image`, `--k8s-git-base` (default https://github.com), `--k8s-resources`, `--k8s-pre-budget` (5m), `--k8s-result-grace` (2m), `--k8s-build-namespace`, `--k8s-builder-image`, `--k8s-builder-uid`, `--k8s-role-image-repository`, `--k8s-role-image-push-secret`. Each flag falls back to `ARD_K8S_<NAME>`; a flag wins. Required flags and the digest-pin rule (`@sha256:`) come from `internal/servecmd/serve.go` (`newKubeExecutor`, about lines 682-760) and `cmd_serve.go:91`; the build-flag group is all-or-nothing (serve.go ~746). `--k8s-resources` keys: read `parseResources` (serve.go ~760) and list exactly those. Check whether the audit's "flags" list is complete and say so in the PR where it is not.
   - **Startup checks**: GitHub App auth required (a personal access token fails startup, also under `--dry-run`); missing required flag fails with exit 1. Verify in `internal/servecmd/serve.go` and `k8s_test.go`.
   - **Helm chart**: `deploy/charts/ard-serve` (read only, do not edit). Walk through `values.yaml`: `instance`, `image.digest`, `githubApp`, `modelCredential`, `storage` (ReadWriteOncePod needed for live), `executor.kind/jobsNamespace`, `agentImage.digest`, `apiServer`, `jobs.githubCIDRs` (`deploy/github-cidrs.sh`), `jobs.modelAPICIDRs`, `jobs.resources`, `jobs.quota`, `jobs.limitRange`, `roleImages.*`. Which render guards refuse an install: `templates/_helpers.tpl` (dryRun false needs k8s, digests, apiServer, githubCIDRs). Cluster requirements from the values.yaml comment (Kubernetes 1.30+, CNI enforcing `ipBlock.except`, CSI class for ReadWriteOncePod, Argo AppProject kinds if used). Verify the chart's ARD_K8S_* env against `templates/deployment.yaml:72-84`. Note the chart sets `ARD_K8S_BUILD_*`-style names; compare with the Go flags (`ARD_K8S_BUILD_NAMESPACE`, `ARD_K8S_BUILDER_*`, `ARD_K8S_ROLE_IMAGE_*`) and report any mismatch in the PR.
   - **Role images**: a short section linking `../runbooks/role-images.md` is outside `docs_dir`, so link it by absolute GitHub URL (https://github.com/albertcbrown/ard/blob/main/docs/runbooks/role-images.md) because `mkdocs.yml` has `strict: true`. Say that without `roleImages.enabled` a role Dockerfile is ignored under k8s and every role runs the agent image.
   - **Not supported yet / in progress under #54**: verify each item in code before listing: `roles_repo` in config (startup fails with k8s, serve.go), `agent: kimi` (configuration.md says unsupported on k8s), personal access tokens, the local-only `ARD_AGENT_IMAGE` (check it is unused under k8s), command-center host meters not shown (command-center.md:38). Anything referenced in the proposal as "later parts of #54" (e.g. `Status.Transient`, `closeout.CauseEvicted`) must be checked against the code (`grep CauseEvicted internal/`) and marked in progress only if not merged. The proposal line "Roles with a Dockerfile use it until in-cluster builds exist" is stale against the chart; follow the code and say so in the PR. Do not document `ard config keys` (#872).
   - **Operating it**: pod labels `ard/issue`, `ard/stage`, `ard/role`, `ard/job` and `kubectl get pods -n <jobs namespace> -l ...`; startup sweep deletes orphan pods and Secrets; low-disk pause counts only the controller's volumes; evicted pods get one automatic retry (verify the cause exists in code). Link `operations.md` and `security.md` for details.
2. `mkdocs.yml` (root): add a nav entry after the Operations group, e.g. `  - Running on Kubernetes: kubernetes.md`. Do not touch other keys.
3. Link the new page from pages that mention the topic (relative links `kubernetes.md`): `docs/site/configuration.md` (the `executor` row, and the `agent` row where it says not supported on `k8s`), `docs/site/operations.md` (the free-space paragraph that mentions the Kubernetes executor), `docs/site/command-center.md:38` (meters note), `docs/site/install.md` if it lists run targets. Re-grep `docs/site` for "Kubernetes" and "k8s" at the end and link each first mention.
4. Run `mkdocs build --strict` if mkdocs is installed (`docs/site/requirements.txt`); otherwise run `make lint test` and check that no link is broken by hand. If `internal/docscheck` checks docs (see `docs/layout.md`), run `go test ./internal/docscheck/...` and satisfy it. In the PR description list every place the audit/issue was wrong or the proposal is stale. Do not edit `docs/proposal.md`, `deploy/`, `.ard/` or `.github/`.

### Network inputs
None.

### Test plan
- `mkdocs build --strict` (docs/site, root mkdocs.yml): builds with the new nav entry and no broken links (expected: success).
- `go test ./internal/docscheck/...` if the package exists: still passes (expected: pass).
- `make lint test` (CLAUDE.md, Makefile): unchanged, passes.
- Manual: each flag/env name in the page matches `internal/cli/cmd_serve.go`; each value name matches `deploy/charts/ard-serve/values.yaml`; each default matches the code.
- Failure case: a link to `../runbooks/...` would break the strict build; use the absolute GitHub URL.

### Risk
Low. Docs only plus a `mkdocs.yml` nav line. `deploy/` is in `merge.protected_paths`; the worker must read it but not edit it, or the PR will wait for a human. Main risk is an unchecked claim about a feature still in progress under #54.

### Size
M. Files: `docs/site/kubernetes.md` (new, about 150-250 lines), `mkdocs.yml`, `docs/site/configuration.md`, `docs/site/operations.md`, `docs/site/command-center.md`, possibly `docs/site/install.md`.
