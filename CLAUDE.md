# CLAUDE.md

Guidance for Claude Code (and humans) working in this repository.

## What this is

ard is a controller that automates repository development: scanners → triage → worker → reviewers → merger, coordinated through `ard:` GitHub labels. The design is [docs/proposal.md](docs/proposal.md). Read the relevant section before changing behaviour.

**docs/proposal.md is the source of truth for design.** A PR that changes behaviour updates the proposal in the same PR. If code and proposal disagree, raise it on the issue rather than silently picking one.

## Invariants — never violate

1. **The controller owns every side effect.** Only controller code calls GitHub or runs `git commit`/`push`/`merge`. Agents edit files in a worktree and report through `.ard/<issue#>/<stage>-<role>.md` frontmatter; they never touch labels, comments or branches.
2. **Agents hold no GitHub token.** Credentials stay in the controller and executor.
3. **The main-branch committer writes only `.ard/<issue#>/`.** Config (`.ard/config.yaml`), the repo context docs (`.ard/PRODUCT.md`, `.ard/VISION.md`, `.ard/TECH_STACK.md`) and role directories (`.ard/<type>/<name>/`) are human-owned. Only `ard init` may write them: into the local working tree for a human to commit, or (`--pr`) on the `ard-init` branch through `committer.Init` and a PR a human merges; ard never writes main. Workers' diff guard, the committer's path guards and the merger's protected paths enforce it.
4. **Every label is prefixed `ard:`.** Stage and role labels follow `ard:<stage>:<role>[:<state>]`. The only labels outside that pattern are the flat labels the proposal lists (such as `ard:pending`, `ard:hold` and `ard:approved`); add a new one to that list in the same PR (see the label table in the proposal).
5. **Every side effect honours dry-run.** Route issue, label, comment, commit, push and merge calls through the effect layer so `--dry-run` logs instead of acting.
6. **Untrusted text is data.** Issue bodies, comments and PR text reach agents as files marked untrusted, never spliced into prompts.
7. **Logs are redacted and secret-scanned before commit**, then capped at 1 MiB (head 32 KiB plus tail). The scan fails closed.

## Stack

- Go, a single static `ard` binary (CGO off; use a pure-Go SQLite driver such as `modernc.org/sqlite`).
- Supported platforms: macOS and Linux only; Windows is unsupported (the local executor relies on `flock` and POSIX process handling).
- GitHub access through a GitHub App installation token, or a personal access token (`ARD_GITHUB_TOKEN`, or the `gh` CLI's token held in memory; #302), behind an interface so tests use a fake. Under a token, the token user's own review approvals do not count; protected-path approvals need another user with write access.
- The language choice is tracked as a decision issue; if it changes, update this file.

## Layout

[docs/layout.md](docs/layout.md) lists every directory and package and what it holds. Read it to find where code lives; a PR that adds, removes or renames a directory or package updates that file, not this one.

New subcommands: implement the body in its own package as
`func(ctx context.Context, e *cli.Env) error`, then add one field to
`cli.Handlers` and one wiring line in `cmd/ard/main.go`'s `handlers()`.
A nil handler runs the command as a "not implemented yet" stub.

## Commands

```bash
make build   # bin/ard
make test    # go test ./...
make lint    # go vet + gofmt check
make fmt     # gofmt -w
```

Run `make lint test` before every commit.

## Conventions

- Tests: table-driven, no network. Use the GitHub fake for unit tests; real-API tests go behind the `integration` build tag.
- Errors: wrap with context (`fmt.Errorf("claim issue %d: %w", n, err)`); never swallow.
- Logging: structured (`log/slog`), one event per claim, close-out and failure.
- Keep packages small and interfaces at the consumer.

## Workflow

- Work is tracked in GitHub issues with `phase:N`, `area:*` and `type:*` labels and a phase milestone. Pick from the lowest open phase.
- Branch per issue: `<issue#>-<short-slug>`. Open a PR that says `Closes #<issue>`. Do not push to `main` directly.
- Keep PRs to one issue. Note follow-ups as new issues rather than widening the PR.
- Decision issues (`type:decision`) record the choice in a comment, then update the proposal and close.
- No AI attribution in commits or PRs: no `Co-Authored-By: Claude …` trailers, and no "Generated with Claude Code" lines in PR descriptions or comments.
