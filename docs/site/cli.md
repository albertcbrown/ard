# Command line

`ard` is a single binary. Every command takes the [global flags](#global-flags), and `ard <command> --help` prints its own help.

| Command | What it does |
| --- | --- |
| [`ard serve`](#ard-serve) | Run the controller loops, with the command center in a terminal |
| [`ard init`](#ard-init) | Write the starter `.ard/` directory, or open a PR with it |
| [`ard setup`](#ard-setup) | Check the repository setup and apply the fixes |
| [`ard config check`](#ard-config-check) | Validate `.ard/config.yaml` and the role directories |
| [`ard config keys`](#ard-config-keys) | Print the effective command-center key map |
| [`ard labels sync`](#ard-labels-sync) | Create or update the `ard:` labels |
| [`ard rebuild-state`](#ard-rebuild-state) | Rebuild a scanner's state database from GitHub |
| [`ard version`](#ard-version) | Print the ard version |
| `ard help [command]` | Print help for a command |

## Global flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--repo owner/repo` | resolved from config | The target repository |
| `--config path` | `.ard/config.yaml` in the target repo | The config file to read |
| `--dry-run` | off | Log every side effect (issues, labels, comments, commits, pushes, merges) without performing it |
| `--log-level level` | `info` | `debug`, `info`, `warn` or `error` |
| `-v`, `--version` | | Print the version and exit |
| `-h`, `--help` | | Print help and exit |

## ard serve

Runs the controller: scanners, triage, workers, reviewers and the merger, coordinated through `ard:` labels. It reads its configuration from `origin/main`, not from your working tree. In a terminal it draws the [command center](command-center.md), where you approve, hold, retry, pause and run jobs now. Only one `ard serve` runs per repository.

```sh
ard serve --repo owner/repo             # every loop, command center in a terminal
ard serve --dry-run                     # log what it would do; change nothing
ard serve --loops scanners,triage       # only these loops (no merging, no workers)
ard serve --no-ui > serve.log           # plain log lines, for a service or a pipe
```

| Flag | Meaning |
| --- | --- |
| `--loops a,b,...` | Run only these loops. The default is every loop; `costs` and `disk` always run. Names: `scanners`, `stale`, `triage`, `workers`, `reviewers`, `reviewfix`, `merger`, `prwatch`, `janitor`, `reaper`, `costs`, `budget`, `disk`, `limits`, `digest`, `summary`, `approvals`, `mirror`. See [Operations](operations.md). |
| `--ui` | Always draw the command center. It fails without a terminal, or with `TERM` empty or `dumb`. |
| `--no-ui` | Never draw it; print plain log lines. |

Without `--ui` or `--no-ui`, it draws the command center only when stdin and stdout are a terminal. Send `SIGUSR1` to make every loop run one tick now.

The `--k8s-*` flags configure the Kubernetes executor and are read only when the config sets `executor: k8s`. Each has an `ARD_K8S_*` environment variable fallback, which the Helm chart sets. See [Running on Kubernetes](kubernetes.md).

| Flag | Environment variable | Meaning |
| --- | --- | --- |
| `--k8s-namespace` | `ARD_K8S_NAMESPACE` | Namespace job pods run in |
| `--k8s-instance` | `ARD_K8S_INSTANCE` | `app.kubernetes.io/instance` label of this install |
| `--k8s-agent-image` | `ARD_K8S_AGENT_IMAGE` | Agent image, pinned by `@sha256:` digest |
| `--k8s-pod-image` | `ARD_K8S_POD_IMAGE` | Image of the pre and post containers, pinned by digest |
| `--k8s-git-base` | `ARD_K8S_GIT_BASE` | Git host base URL (default `https://github.com`) |
| `--k8s-resources` | `ARD_K8S_RESOURCES` | Resource overrides, for example `cpu=1,memory=2Gi` |
| `--k8s-pre-budget` | `ARD_K8S_PRE_BUDGET` | Time budget of the clone step (default `5m`) |
| `--k8s-result-grace` | `ARD_K8S_RESULT_GRACE` | Grace for the result after the agent ends (default `2m`) |
| `--k8s-build-namespace` | `ARD_K8S_BUILD_NAMESPACE` | Namespace of role image builder pods; empty turns role images off |
| `--k8s-builder-image` | `ARD_K8S_BUILDER_IMAGE` | Rootless BuildKit image, pinned by digest |
| `--k8s-builder-uid` | `ARD_K8S_BUILDER_UID` | UID the builder runs as |
| `--k8s-role-image-repository` | `ARD_K8S_ROLE_IMAGE_REPOSITORY` | Registry path role images are pushed to |
| `--k8s-role-image-push-secret` | `ARD_K8S_ROLE_IMAGE_PUSH_SECRET` | Name of the registry push Secret in the build namespace |

## ard init

Writes the starter `.ard/` tree: `config.yaml`, the starter role directories, templates for the [repo context docs](roles/triage.md#repo-context-docs), and `.ard/ard-init.lock` with the hash of each starter file. Nothing takes effect until the tree is merged, because `ard serve` reads `origin/main`.

```sh
ard init --dry-run                                   # show what it would write
ard init                                             # write into the local clone, for you to commit
ard init --pr                                        # open a PR from branch ard-init instead
ard init --pr --replace .ard/triage/lead/prompt.txt  # also reset this edited starter file
```

| Flag | Meaning |
| --- | --- |
| `--pr` | Open a pull request from branch `ard-init` instead of writing the local tree. |
| `--replace path` | Replace this edited starter file with the starter. Repeatable; needs `--pr`. |

Rerunning it after an upgrade updates only starter files you haven't edited. It never overwrites an edited file (it prints a diff against the starter instead) and never deletes. It is the only command that writes `.ard/` configuration or role files. See [Upgrades](operations.md#upgrades).

## ard setup

Checks the repository's setup and applies the fixes: it creates the `ard:` labels (never deleting one), and checks the App's permissions, the ruleset on `main` and the App's bypass. Rerun it until no row is drift or manual. See [Getting started](getting-started.md).

```sh
ard setup --create-gh-app --dry-run   # preview the App manifest and URL; creates nothing
ard setup --create-gh-app             # create ard's GitHub App, then run the checks
ard setup                             # check and fix
ard setup --check                     # report only; exit 2 on drift
```

| Flag | Meaning |
| --- | --- |
| `--check` | Report only. Exits with code 2 when anything has drifted. |
| `--create-gh-app` | Create ard's GitHub App with the manifest flow, then run the checks. |
| `--app-name name` | App name for `--create-gh-app` (default `ard-<owner>-<repo>`). |
| `--key-file path` | Private key path for `--create-gh-app` (default `~/.ard/keys/<slug>.pem`). |
| `--force` | Overwrite an existing key file. |
| `--print-workflow` | Print the bot-commits audit workflow embedded in ard, and exit. |

## ard config check

Validates `.ard/config.yaml` and the role directories, prints the resolved configuration, and reports every problem with its file and key.

```sh
ard config check                              # the working tree
git fetch && ard config check --ref origin/main   # what ard serve will read
```

| Flag | Meaning |
| --- | --- |
| `--ref ref` | Validate the config at a commit instead of the working tree. |

## ard config keys

Prints the effective [command-center key map](keys.md) in config syntax, ready to copy into a file. A trailing comment on each entry says where it comes from: `default`, `repo` (`.ard/config.yaml`) or `local` (`.ard/config.local.yaml`). See [Configuration](configuration.md#ard-config-keys).

## ard labels sync

Creates or updates the `ard:` labels on the repository. It is `ard setup` limited to labels, and never deletes a label.

## ard rebuild-state

```sh
ard rebuild-state <scanner>
ard rebuild-state <scanner> --dry-run   # print the report; write nothing
```

Rebuilds a scanner's state database from the hidden markers on its GitHub issues, open and closed, replacing its findings and suppressions in one transaction. The run history is kept. Any configured scanner can be rebuilt, LLM scanners included.

Stop `ard serve` first: it holds the leader lock, and the command refuses to run while it does. The dry-run state database holds synthetic issues that aren't on GitHub, so it is never rebuilt.

## ard version

Prints the version. A release build prints its tag. A local build prints what Go records from git, for example `v0.1.622+dirty` when the tree has uncommitted changes, or `dev` when no version is known. `make build VERSION=v1.2.3` sets it explicitly.

## Environment variables

Set these in the environment of `ard serve`:

| Variable | Meaning |
| --- | --- |
| `ARD_GITHUB_APP_ID`, `ARD_GITHUB_INSTALLATION_ID`, `ARD_GITHUB_PRIVATE_KEY_FILE` or `ARD_GITHUB_PRIVATE_KEY` | Act as a GitHub App. See [Getting started](getting-started.md). |
| `ARD_GITHUB_TOKEN` | Act as a personal access token instead. With neither set, ard uses a logged-in `gh` CLI's token, kept in memory. |
| `CLAUDE_CODE_OAUTH_TOKEN` or `ANTHROPIC_API_KEY` | The model credential passed to agent jobs. The OAuth token wins when both are set. |
| `ARD_AGENT_AUTH` | `oauth` or `apikey`, to force one credential. |
| `ARD_AGENT_IMAGE` | Default container image for agent jobs on the `local` executor. Also read by `ard config check`. |
| `ARD_TIMEZONE` | Display time zone for this machine; wins over `display.timezone`. |
| `ARD_K8S_*` | Fallbacks for the `--k8s-*` flags of `ard serve`. |

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success |
| 1 | A runtime error, printed on stderr |
| 2 | A usage error (an unknown command or flag), or `ard setup --check` found drift |
