# ard — automated repository development

ard makes a GitHub repository maintain itself. Scanners file deduplicated issues, triage agents turn each issue into a plan, a worker agent implements it on a branch, reviewer agents critique the PR, and a merger lands it once every review passes.

**Documentation:** <https://albertcbrown.github.io/ard/> (sources in [docs/site](docs/site)).

> **Status:** under active development. The design lives in [docs/proposal.md](docs/proposal.md), and the work is tracked as [GitHub issues](https://github.com/albertcbrown/ard/issues) grouped into phase milestones.

## How it works

One rule holds the system together: **a deterministic controller owns every GitHub and git side effect; agents only read and write files in a worktree.**

One `ard` process per repository runs a set of loops that share a small pool of job slots (default 3):

| Loop | Every | What it does |
| --- | --- | --- |
| Scanners | 4 h | Find problems (CVEs, outdated components, lint, docs, missing tests…), file or update issues, close what is fixed |
| Triage | 15 min | Role agents (lead, PM, architect, designer, doc planner, engineer) turn an issue into `plan.md` |
| Workers | 5 min | Implement the plan on `worker/<role>-<issue#>-<slug>`, run tests, open a draft PR |
| Reviewers | 5 min | Role agents (security, license, eng, PM) review the PR and request fixes |
| Merger | 5 min | Squash-merge PRs whose reviews all passed and whose checks are green |
| Reaper | 1 min | Mark dead or overdue jobs `ard:executor:failed`, keep their evidence 24 h |
| PR watch | 5 min | Watch open PRs and keep them moving (`intervals.prwatch`) |
| Approvals | 1 min | Notice `ard:approved` and cleared blockers (`intervals.approvals`) |
| Digest | daily | Post a status summary as a comment on the status issue |
| Stale | periodic | Close scanner issues untouched for `stale.inactive_for` (default 30 days) |
| Mirror | 30 s | Mirror the issue list for the command center |

Smaller loops (janitor, budget and limits notices, review fixes) are listed with the `--loops` names in [Operations](docs/site/operations.md). In a terminal `ard serve` draws the [command center](docs/site/command-center.md).

GitHub labels prefixed `ard:` are the queue and the state machine. `.ard/<issue#>/` in the target repository holds each issue's plan, per-role summaries and full agent logs.

## Configuration by convention

A target repository opts in with an `.ard/` directory. A role exists because its directory exists:

```
.ard/
├── config.yaml          # global settings and overrides only
├── scanners/<name>/     # scan (executable) or prompt.txt; optional Dockerfile, scripts
├── triage/<name>/       # prompt.txt; optional Dockerfile, scripts
├── workers/<name>/      # prompt.txt; optional Dockerfile, scripts
├── reviewers/<name>/    # prompt.txt; optional Dockerfile, scripts
├── agents/main/         # operator persona (prompt.txt, rules.md); installed, not yet run
└── <issue#>/            # per-issue output and logs, written only by ard
```

See [Configuration](docs/proposal.md#configuration) in the proposal for the full schema and defaults.

## Getting started

Pick credentials: a GitHub App (see Getting started), a personal access token in `ARD_GITHUB_TOKEN` (a fine-grained, single-repo token with an expiry is best), or nothing, in which case `ard serve` uses a logged-in `gh` CLI's token for the session. `ard serve` checks the credentials against the repository before it starts any loop. Then install the App if you use one, run `ard init`, commit and merge the tree, run `ard setup`, fix any manual rows it reports, try `ard serve --dry-run`, then go live. See [Getting started](docs/site/getting-started.md).

## Install

With Homebrew (macOS and Linux):

```bash
brew install --cask albertcbrown/tap/ard
ard version
```

Upgrade with `brew upgrade --cask albertcbrown/tap/ard` (or plain `brew upgrade`). `brew uninstall --cask ard` removes the binary only; it leaves `~/.ard/` (state, locks, pause files) alone, so delete that directory by hand if you want it gone.

The cask depends on the `git` formula. You still need the `claude` CLI and a model credential (`CLAUDE_CODE_OAUTH_TOKEN` or an API key) in the environment.

The binary is not yet signed or notarized, so the cask clears the macOS quarantine flag after install (the cask's `postflight_steps`). This is an accepted risk; see [Guardrails](docs/proposal.md#guardrails). Notarization is the follow-up.

Each release archive has a build provenance attestation: `gh attestation verify ard_<version>_<os>_<arch>.tar.gz -R albertcbrown/ard`.

Building from source still works; see Development below and [Install](docs/site/install.md).

## Development

Requires Go (see `go.mod`).

```bash
make build   # builds bin/ard
make test    # go test ./...
make lint    # go vet and a gofmt check
```

Contributor and agent guidance is in [CLAUDE.md](CLAUDE.md).

## License

[GPL-3.0](LICENSE)
