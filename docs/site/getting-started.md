# Getting started

This takes a repository from nothing to a first triaged issue. Run the `ard` commands from a clone of the target repository, or pass `--repo owner/name`.

## 1. Create and install the GitHub App

ard acts as a GitHub App, or as a personal access token (`ARD_GITHUB_TOKEN`), or, when neither is set, as the token of a logged-in `gh` CLI (kept in memory for the session). A token acts as its user: protected-path PRs then need approval from a different write-access user, and the bot-commit audit cannot tell ard's commits from yours. Use a fine-grained, single-repo token with an expiry. `ard serve` checks the credentials against the repository before any loop starts. The App is the default path; the quickest way to create one with the right permissions is the manifest flow:

```sh
ard setup --create-gh-app --dry-run   # preview the manifest and URL; creates nothing
ard setup --create-gh-app
```

ard opens a page on a loopback-only local server, you confirm the App on GitHub once, and ard stores the private key in `~/.ard/keys/<slug>.pem` (mode 0600; change it with `--key-file`, overwrite with `--force`). It then prints the install link, waits for you to install the App on the repository, prints the `ARD_GITHUB_*` lines to add to ard's environment, and runs the normal setup checks. The App name defaults to `ard-<owner>-<repo>`; override it with `--app-name`.

### Fallback: create the App by hand

Create an App you own and give it exactly these repository permissions:

| Permission | Access |
| --- | --- |
| Contents | Read and write |
| Issues | Read and write |
| Pull requests | Read and write |
| Checks | Read and write |
| Commit statuses | Read |
| Metadata | Read |

Do **not** grant `workflows`. Without it GitHub itself rejects any push that edits `.github/workflows/`. Install the App on the target repository, then note the App ID and installation ID and download the private key (a `.pem` file; keep it mode 0600).

Give `ard serve` the App through its environment: `ARD_GITHUB_APP_ID`, `ARD_GITHUB_INSTALLATION_ID` and the key as `ARD_GITHUB_PRIVATE_KEY_FILE` (a path) or `ARD_GITHUB_PRIVATE_KEY`.

## 2. Initialise the repository

```sh
ard init
```

`ard init` writes the starter `.ard/` tree into your local clone: `config.yaml`, the starter role directories and the operator persona in `.ard/agents/main/` (`prompt.txt` and `rules.md`), which humans own. The persona is installed and validated but not yet run. It also writes `.ard/ard-init.lock`, the hash of each starter file it wrote or found already identical to the starter. Review the files, commit them on a branch and merge them by pull request. Merge with **Squash** or a **merge commit**, never fast-forward or rebase. To have ard open the pull request for you, run `ard init --pr` instead; it opens the `ard-init` PR.

`ard init` also looks at the repository root to choose the command the worker runs to test its changes (`tests:` for `workers/engineer`): a `Makefile` with a `test` target (and `lint` if present) gives `make test` or `make lint test`; then `go.mod` gives `go vet ./... && go test ./...`; a `package.json` with a `test` script gives `npm test`; `pyproject.toml`, `setup.cfg` or `pytest.ini` give `python -m pytest`; `Cargo.toml` gives `cargo test`. If none is found it keeps `make test`, adds a comment and prints a warning. It prints what it detected, also with `--dry-run`. Check the value in `.ard/config.yaml` before you merge. Without a `go.mod` at the root it does not write the Go-only scanners (`lint`, `missing-tests`, `docs`) and says which it skipped. It detects only on the first run: when `.ard/config.yaml` exists, its `tests:` value is kept.

Nothing takes effect until the tree is merged, because `ard serve` reads its configuration from `origin/main`. `ard init` also adds `.ard/config.local.yaml` to `.gitignore`, so a personal key map is never checked in. It adds the line only when it is not already there. It also writes the three context docs, `.ard/PRODUCT.md`, `.ard/VISION.md` and `.ard/TECH_STACK.md`, but only when they are missing; it never updates one afterwards.

On the `local` executor, set `ARD_AGENT_IMAGE` (build the image with `make agent-image`) or remove `reviewers/security-review`: that role builds on the agent image and is skipped without it. `ard init` prints a note when this applies.

To see what `ard init` would write without writing anything, run:

```sh
ard init --dry-run
```

With `--pr`, the dry run prints `dry-run: would open a PR` instead of opening it.

[Rerunning `ard init` after an upgrade](operations.md#upgrades) updates only files you have not edited, never touches an edited file (it prints a diff against the starter instead) and never deletes.

## 3. Run setup

```sh
ard setup
```

`ard setup` creates the `ard:` labels (it never deletes one) and checks the App's permissions, the ruleset on `main` and the App's bypass, the App permissions (no `workflows` or administration) and the merge settings. It creates the labels only when every policy check is green. It prints one row per check: `permissions`, `labels`, `ruleset`, `app-permissions` and `merge-settings`, then a `workflow` row (the workflow to add by hand) and an `ARD_BOT_LOGIN` row (the bot login to set), each with a status such as ok, changed, drift or manual.

To report without changing anything, run `ard setup --check`. It exits with code 2 when anything has drifted.

## 4. Fix any manual rows

A row that setup cannot fix or read for itself prints as `manual: <name>: <fix>`. The text after the name is the exact fix, so do what it says. The usual ones:

- `ruleset`: if `main` has a ruleset, it must require a pull request and let only the ard App bypass it. ard commits its own files under `.ard/<issue#>/` straight to `main`, and without the bypass those pushes fail with a `GH013` ruleset rejection.
- `app-permissions`: remove any permission the row names from the App.
- `merge-settings`: turn off rebase merging, as the row says.

Also audit the bot's commits. `ard setup` sets the repository variable `ARD_BOT_LOGIN` to the App's `<slug>[bot]` login. Add a workflow that fails when a bot commit changes anything outside a single `.ard/<issue#>/` directory. The example is [.github/workflows/bot-commits.yml](https://github.com/albertcbrown/ard/blob/main/.github/workflows/bot-commits.yml). The App cannot write workflows, so you add this one yourself: `ard setup --print-workflow > .github/workflows/bot-commits.yml`, then open a PR.

Rerun `ard setup` until no row is drift or manual. `ard config check` prints the resolved configuration and reports every problem with its file and key.

## 5. Store the model credential

Set `CLAUDE_CODE_OAUTH_TOKEN` (a subscription token from `claude setup-token`) or `ANTHROPIC_API_KEY` in the environment of `ard serve`. By default the token wins when both are set; `ARD_AGENT_AUTH` set to `oauth` or `apikey` forces one. The value is passed to the agent job and is never logged. If you use a subscription, turn off extra usage in the account so a usage limit is not billed as overage.

## 6. Dry run, then go live

Try a dry run first. It logs every side effect without performing it:

```sh
ard serve --dry-run
```

Then start it for real:

```sh
ard serve
```

When stdin and stdout are a terminal, the [command center](command-center.md) opens. Pass `--no-ui` for plain log output, or `--ui` to open it even when they are not a terminal.

## 7. File and label a first issue

File an issue describing a small change. With the default `intake.mode: label`, add the `ard:pending` label to admit it. Within one triage interval (1 minute by default) triage writes `.ard/<issue#>/plan.md` and the issue gains a triage-done label. If `require_approval` is on, add `ard:approved` to let a worker start.

While triage is queued or running, the issue shows in the Intake column of view 2 (Agents) of the [command center](command-center.md#2-agents). If the plan lists open blockers, ard adds `ard:waiting` once the issue is planned and approved. When the blockers close, ard removes `ard:waiting` and re-plans the issue; add `ard:approved` again to let a worker start. See [Labels and issue states](labels.md) and [Blocked by](labels.md#blocked-by).

If nothing happens, see [Troubleshooting](troubleshooting.md).
