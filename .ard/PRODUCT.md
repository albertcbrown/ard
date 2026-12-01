<!--
What the product is and who it is for. Owned by humans; agents read it but never edit it.
Optional: delete this file if you do not want it. A copy that still has only these headings counts as absent.
Keep it short: under about 150 lines.
Last reviewed: 2026-12-01
-->

# Product

ard (automated repository development) makes a GitHub repository maintain itself. Scanners file deduplicated issues, triage agents turn each issue into a plan, a worker agent implements it on a branch, reviewer agents critique the pull request, and a merger lands it once every review passes and checks are green.

One rule holds it together: a deterministic controller owns every GitHub and git side effect; agents only read and write files in a worktree. A misbehaving agent can fail its job but cannot corrupt the queue. GitHub labels prefixed `ard:` are the queue and the state machine, and `.ard/<issue#>/` is each issue's working memory and audit log.

It ships as a single `ard` binary (Homebrew cask or built from source), one `ard serve` process per target repository, running locally or on Kubernetes. Status: under active development, dogfooded on `albertcbrown/ard` itself (decided, #6).

Design source of truth: [docs/proposal.md](../docs/proposal.md). User docs: [docs/site](../docs/site).

# Users

- **Repository maintainers** who opt a GitHub repository in with an `.ard/` directory and run `ard serve` for it. Today that is the owner, on `albertcbrown/ard`; Phase 3 adds a second repository (proposal, Rollout).
- Their jobs, as the docs state them:
  - set up: credentials (GitHub App or personal access token), `ard init`, `ard setup`, `ard serve --dry-run`, then live;
  - decide what gets built: admit issues to triage (`label` intake), approve plans with `ard:approved`;
  - gate risky changes: approve pull requests that touch `merge.protected_paths`, and edit `.github/workflows/` themselves;
  - operate: retry failed jobs, hold or pause work (`ard:hold`, `ard:pause`, the pause file), watch spend and the daily digest.
- **Role authors** who write the prompts and scripts under `.ard/<type>/<name>/`; a role exists because its directory exists.

<!-- OWNER: fill in: any intended users beyond the owner's own repositories (other teams, outside adopters), if any. -->

# Goals

Success is measured by the rollout gates (proposal, Rollout):

| Metric | Target |
| --- | --- |
| Duplicate issues filed | 0 |
| Executor failure rate | under 10% of jobs |
| Scanner issues closed by an ard PR with no human code edits | 50% by the end of Phase 2 |
| Median time from `ard:pending` to a ready PR | under 1 working day |
| Cost per merged PR | measured from each issue's cost table; daily budget set from it |

Quality bar, from the invariants in [CLAUDE.md](../CLAUDE.md) and the proposal's Guardrails:

- every side effect goes through the controller and honours `--dry-run`;
- untrusted text (issue bodies, comments, PR text) reaches agents only as data files;
- committed logs and output are redacted and secret-scanned, failing closed;
- nothing reaches `main` outside `.ard/<issue#>/` without a human-merged pull request;
- every job has a dollar cap and a timeout, and the repository has a daily cap.

# Non-goals

- **Windows.** macOS and Linux only; the local executor relies on `flock` and POSIX process handling (CLAUDE.md, Stack).
- **Agents acting on GitHub or git.** Agents hold no GitHub token and never touch labels, comments, branches, commits or merges (CLAUDE.md invariants 1 and 2).
- **ard writing `main` outside `.ard/<issue#>/`.** Config, role directories and these context docs reach `main` only through a pull request a human merges (CLAUDE.md invariant 3).
- **Agents editing CI workflows.** `.github/` is rejected by the worker guard; a person edits workflows.
- **Merging protected-path changes without a human.** A pull request touching `merge.protected_paths` waits for a write-access human approval.
- **Agents writing or updating PRODUCT.md, VISION.md or TECH_STACK.md**, or ard validating their content (#291, Out of scope).
- **Git LFS for committed logs** (decided, #4; revisit only if `.git` growth demands it).
- **Following a renamed or transferred repository.** A redirect is a hard error; point ard at the new name (proposal, Guardrails).

<!-- OWNER: fill in: product-scope non-goals the design does not already state. -->
