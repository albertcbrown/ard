<!--
The languages, tools and constraints of this repository. Owned by humans; agents read it but never edit it.
Optional: delete this file if you do not want it. A copy that still has only these headings counts as absent.
Keep it short: under about 150 lines.
Last reviewed: 2026-12-01
-->

# Languages and runtimes

- **Go**, the version in [go.mod](../go.mod) (decided, #9). One static `ard` binary, built with `CGO_ENABLED=0`.
- **POSIX `sh` and `jq`** for script scanners under `internal/roles/scanners/` (some add `yq` or a small stdlib-only Go helper).
- **git 2.47.0 or newer** on the host ([docs/site/install.md](../docs/site/install.md)).
- **The `claude` CLI** as the default agent, pinned to `claude.TestedVersion` (`internal/agent/claude/adapter.go`).

# Frameworks and libraries

The decided set (#9; proposal, Stack):

- `github.com/spf13/cobra` (and `pflag`): the CLI.
- `gopkg.in/yaml.v3`: config.
- `modernc.org/sqlite`: controller and scanner state; pure Go, so CGO stays off.
- `github.com/google/go-github` v88 with `github.com/bradleyfalzon/ghinstallation/v2`: the GitHub API and App auth.
- `log/slog`: structured logging.
- `golang.org/x/tools`: the architecture test only.
- `internal/gitx`: git through the git CLI, not a Go git library.

Also direct dependencies in go.mod: `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2` and `github.com/charmbracelet/x` (the `ard serve` command center, `internal/ui`); `github.com/bmatcuk/doublestar/v4` (path globs in `internal/config`); `github.com/oklog/ulid/v2` (ids in `internal/state`); `golang.org/x/time` (rate limiting in `internal/github`).

Dependency rules the repository states: no dependency that needs CGO. GitHub access stays behind an interface so tests use the fake.

<!-- OWNER: fill in: banned dependencies (with reason) and which new dependencies need asking first. -->

# Build and test

Commands are in [CLAUDE.md](../CLAUDE.md) (Commands) and the [Makefile](../Makefile): `make build`, `make test`, `make lint`, `make fmt`; run `make lint test` before every commit. Real-API tests sit behind the `integration` build tag. Targets that need Docker, network or a cluster (`chart-test`, `image-test`, `kind-e2e`, `release-check`, the fixture regenerators) are not part of `make test`. CI and release are described in the proposal's Delivery section and [docs/runbooks/release.md](../docs/runbooks/release.md).

# Conventions

See [CLAUDE.md](../CLAUDE.md) (Conventions, Workflow, New subcommands) and [docs/layout.md](../docs/layout.md) for where code lives. In short: table-driven tests with no network, errors wrapped with context and never swallowed, `log/slog` events per claim, close-out and failure, small packages with interfaces at the consumer, one issue per branch and PR.

# Constraints

- **Invariants.** The seven in [CLAUDE.md](../CLAUDE.md) are never violated; docs/proposal.md is the source of truth for design.
- **Platforms.** macOS and Linux only (darwin and linux, arm64 and amd64 releases); Windows is unsupported.
- **Runtime targets.** The local executor (host subprocess or `docker run`) and the Kubernetes executor; Docker only for roles that ship a `Dockerfile`.
- **External services.** The GitHub API through a GitHub App installation token or a personal access token; the model API through the agent CLI's credential (`ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN`); images on `ghcr.io/albertcbrown/ard`; the endoflife.date API (lts scanner); the `albertcbrown/homebrew-tap` cask.
- **Data stores.** SQLite files under `~/.ard/` on the host; `.ard/<issue#>/` in the repository. No external database.
- **License.** GPL-3.0 ([LICENSE](../LICENSE)).
