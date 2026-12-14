# Running on Kubernetes

With `executor: k8s`, `ard serve` runs each job as a bare Pod in a cluster instead of as a process or `docker run` container on the host that runs `ard serve`. The controller itself still runs as one `ard serve` process, usually from the Helm chart described below.

Each job Pod has three steps. A `pre` init container clones the repository and fetches the inputs. An isolated `agent` container runs the agent CLI. A `post` container collects the result. There is no Job object: ard creates, watches and deletes the Pods itself.

## Turning it on

Set the executor in `.ard/config.yaml`:

```yaml
executor: k8s
```

The executor is fixed for the life of `ard serve`. If a later config on `origin/main` names a different executor, that is a config error: restart `ard serve`. See [Configuration](configuration.md) for the other keys.

## Serve flags and environment variables

Every cluster setting is a flag of `ard serve` with an environment variable of the same name. A flag wins over its variable. A flag or variable that is empty or unset means its default.

| Flag | Environment variable | Default | Meaning |
| --- | --- | --- | --- |
| `--k8s-namespace` | `ARD_K8S_NAMESPACE` | none, required | Namespace the job Pods run in |
| `--k8s-instance` | `ARD_K8S_INSTANCE` | none, required | The `app.kubernetes.io/instance` label of this install; ard only touches Pods that carry it |
| `--k8s-agent-image` | `ARD_K8S_AGENT_IMAGE` | none, required | Image of the `agent` container, pinned by `@sha256:` digest |
| `--k8s-pod-image` | `ARD_K8S_POD_IMAGE` | none, required | Image of the `pre` and `post` containers, pinned by `@sha256:` digest |
| `--k8s-git-base` | `ARD_K8S_GIT_BASE` | `https://github.com` | Git host base URL the `pre` step clones from |
| `--k8s-resources` | `ARD_K8S_RESOURCES` | built-in sizes | Comma-separated `name=quantity` overrides for the agent container: `cpu` and `memory` (requests), `memory-limit`, `ephemeral-storage` (limit). Any other name is an error |
| `--k8s-pre-budget` | `ARD_K8S_PRE_BUDGET` | `5m` | Time budget of the clone step |
| `--k8s-result-grace` | `ARD_K8S_RESULT_GRACE` | `2m` | How long the result may take to arrive after the agent ends |
| `--k8s-build-namespace` | `ARD_K8S_BUILD_NAMESPACE` | empty: role images off | Namespace of the role image builder Pods |
| `--k8s-builder-image` | `ARD_K8S_BUILDER_IMAGE` | none | Rootless BuildKit image, pinned by digest |
| `--k8s-builder-uid` | `ARD_K8S_BUILDER_UID` | none | User id the builder runs as |
| `--k8s-role-image-repository` | `ARD_K8S_ROLE_IMAGE_REPOSITORY` | none | Registry path role images are pushed to |
| `--k8s-role-image-push-secret` | `ARD_K8S_ROLE_IMAGE_PUSH_SECRET` | none | Name of the registry push Secret in the build namespace |

The four builder settings (`--k8s-builder-image` to `--k8s-role-image-push-secret`) are all required once `--k8s-build-namespace` is set, and unused otherwise. An image that is not pinned by digest is refused.

### Startup checks

`ard serve` refuses to start, with exit code 1, when the config says `executor: k8s` and:

- the credential is a personal access token. The Kubernetes executor mints scoped read tokens for each job, which needs a GitHub App. This also applies under `--dry-run`;
- a required flag is missing, an image is not pinned by digest, or `--k8s-resources` has an unknown name;
- the cluster is not reachable with the controller's credentials.

The model credential reaches the jobs through `ard serve`'s own environment: only `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN` is forwarded, into a Secret made for each job.

## The Helm chart

The chart `deploy/charts/ard-serve` installs `ard serve` for one repository and, with the Kubernetes executor, the jobs namespace around it: Pod Security `restricted`, NetworkPolicies, a quota, a limit range, a Role for the controller and a ValidatingAdmissionPolicy. It sets the `ARD_K8S_*` variables above from its values. The cluster needs Kubernetes 1.30 or later, a CNI that enforces egress `ipBlock.except`, and a CSI StorageClass that supports `ReadWriteOncePod`. If an Argo CD AppProject deploys the chart, it must allow the jobs namespace and the cluster-scoped `Namespace`, `ValidatingAdmissionPolicy` and `ValidatingAdmissionPolicyBinding` kinds.

| Value | What it does |
| --- | --- |
| `instance.name`, `instance.repo` | Name of this install (a DNS label of at most 42 characters) and the `owner/name` repository it serves |
| `instance.dryRun` | `true` by default: side effects go to a ledger. `false` is refused unless the live requirements below are met |
| `instance.loops` | The controller loops to run (`ard serve --loops`). The default is `scanners, stale, reaper` |
| `image.repository`, `image.digest` | The ard image; also used for the `pre` and `post` containers. The digest is required |
| `githubApp.secretName` | Secret with `ARD_GITHUB_APP_ID`, `ARD_GITHUB_INSTALLATION_ID` and `private-key.pem`; `githubApp.externalSecret` creates it with External Secrets instead |
| `modelCredential.secretName`, `.env`, `.key` | Secret holding `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN`. Required for a live install |
| `storage.size`, `.storageClassName`, `.accessMode` | The controller's home volume. A live install needs `ReadWriteOncePod`, because the leader lock is a file lock on it |
| `executor.kind` | `local` (default; nothing else renders) or `k8s` |
| `executor.jobsNamespace` | Empty means `ard-jobs-<instance.name>`; it must differ from the release namespace |
| `agentImage.repository`, `agentImage.digest` | The agent image. The digest is required with `k8s` |
| `apiServer` | The kube-apiserver endpoints, each `{cidr, port}`. `kubectl get endpoints kubernetes -n default` lists them. Required with `k8s` |
| `jobs.githubCIDRs` | GitHub's IPv4 CIDRs, reachable from every job Pod on TCP 443. `deploy/github-cidrs.sh` prints them. Required with `k8s` |
| `jobs.modelAPICIDRs` | The model API's IPv4 CIDRs for roles with `network: false`. Empty means those roles cannot reach the model API |
| `jobs.resources` | Passed as `--k8s-resources` |
| `jobs.quota`, `jobs.limitRange` | Quota and per-container limits in the jobs namespace. The defaults are sized for `max_pods` 3 |
| `roleImages.*` | Role images; see below |

A live install (`instance.dryRun: false`) is refused at render time unless `executor.kind` is `k8s`, both digests are set, `apiServer` and `jobs.githubCIDRs` are non-empty, `modelCredential.secretName` is set and `storage.accessMode` is `ReadWriteOncePod`. Stale CIDR entries fail closed: Pods cannot reach an address that is no longer listed, so refresh the list when GitHub's ranges change.

## Role images

Without role images, a role's `Dockerfile` is ignored under `executor: k8s` and every role runs the agent image. With `roleImages.enabled: true` in the chart, `ard serve` builds a role's `Dockerfile` in the cluster, in a separate build namespace, with rootless BuildKit. It pushes `<repository>/<type>-<name>` to a registry, and job Pods pull the image by digest. The registry packages must be public. Only the builder Pods hold the push credential. The setup steps are in the [role images runbook](https://github.com/albertcbrown/ard/blob/main/docs/runbooks/role-images.md).

## Operating it

Job Pods carry the labels `ard.albertcbrown/issue`, `ard.albertcbrown/stage`, `ard.albertcbrown/role` and `ard.albertcbrown/job`:

```sh
kubectl get pods -n <jobs namespace> -l ard.albertcbrown/issue=123
```

- At startup ard deletes this repository's job Pods and Secrets that no running job owns.
- The low-disk pause counts only the controller's own volumes, not the clone. See [Operations](operations.md#low-disk).
- A Pod that was evicted, deleted or never scheduled fails the job with cause `evicted`, and ard retries it once. See [the Reaper and failure causes](operations.md#the-reaper-and-failure-causes).
- The [security model](security.md) describes what a job Pod can reach.

## Not supported yet

Kubernetes support is tracked in #54.

- `roles_repo` in `.ard/config.yaml` is a config error with `executor: k8s`.
- The `kimi` agent is not supported with `executor: k8s`.
- A personal access token cannot be used; the executor needs a GitHub App.
- `ARD_AGENT_IMAGE` applies to the `local` executor only; under `k8s` use `--k8s-agent-image`.
- [The command center](command-center.md) does not show its host meters, because jobs do not run on the host.
