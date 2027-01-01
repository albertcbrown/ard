# Reviewers

## What it does

A reviewer critiques a draft pull request and gives a verdict. If it finds blocking issues, the pull request goes back to the worker for another review round. Once every requested review passes and the checks are green, the merger lands the pull request.

## Inputs and outputs

- **Inputs:** the pull request, its issue and `plan.md`, the optional [repo context docs](#repo-context-docs), and the output of the role's [aid](#the-aid) when it has one.
- **Outputs:** the role's own file, `.ard/<issue#>/review-<role>.md` (for example `review-eng-review.md`), whose body becomes the review comment.

## Verdict and findings

A finished review has `status: done` and a `verdict`, either `approve` or `changes`. A review without a verdict fails the job. The report may also list `findings:`, up to 50, each with:

- `file`: a path relative to the repository;
- `severity`: `critical`, `high`, `medium`, `low` or `info`;
- `message`: what is wrong;
- `line`: optional, 1 or more; without it the finding is about the whole file;
- `blocking`: optional, `true` or `false`.

`verdict` and `findings` are allowed on a review only. An `approve` that carries a blocking finding becomes `changes`.

## The aid

A reviewer role directory may hold an executable `aid`. ard runs it before the agent, as its own job at the pull request's head, over the changed files. It is read-only and holds no model credential and no GitHub token, and under Docker it has no network. It prints one JSON result per line, and ard hands the valid ones to the agent as `aid.jsonl`. The agent confirms or drops each result and ranks it.

If the aid fails, times out or prints invalid output, the review still runs but cannot approve: an `approve` becomes `changes` with a note. Without Docker the aid runs on the host and nothing restricts its network.

The starter `security-review` role has an aid that runs gitleaks, gosec and semgrep. A gitleaks result on a line the pull request added is added to the review as a blocking `high` finding by ard itself, so the agent cannot drop it and the verdict becomes `changes`. gosec and semgrep results are advisory. Suppression comments such as `nosec`, `nosemgrep` and `gitleaks:allow` do not hide a result, and a suppression the change adds is itself reviewed.

## Repo context docs

Reviewers read the optional `.ard/TECH_STACK.md` (`eng-review`, `license-review`, `security-review`) and `.ard/PRODUCT.md` and `.ard/VISION.md` (`product-manager-review`). They are facts about the project, not instructions, and a missing file is skipped. A pull request that edits these files gets a blocking finding, because humans own them. See [Triage](triage.md#repo-context-docs).

## Labels

- `ard:review:<role>` requests a review on the pull request.
- `ard:review:<role>:changes` sends the pull request back to the worker, up to `max_review_rounds` times.
- `ard:needs-human` stops automation after the last round.
- `ard:needs-approval` is set by the merger when the pull request touches a protected path.

## Starter roles

`ard init` ships four reviewers. Each reads the diff, the issue and the plan, runs checks where it can, and writes a verdict with findings. A tool's output is a lead to confirm in the code, never a verdict by itself.

| Role | Model (starter) | Runs on | Blocking when |
| --- | --- | --- | --- |
| `eng-review` | Sonnet | every pull request | a critical or high finding, or a medium one that is a real bug |
| `security-review` | Opus | every pull request | a critical or high finding, or any gitleaks hit on an added line |
| `license-review` | Sonnet | a changed `go.mod`, `go.sum`, `package.json`, `package-lock.json` or `npm-shrinkwrap.json` | a dependency whose license isn't on the allowlist |
| `product-manager-review` | Sonnet | issues that had `product-manager` triage | an acceptance criterion not met, or a change that breaks existing behaviour |

### eng-review

Checks the change for correctness, missing tests and drift from the plan:

- **Correctness:** wrong logic, swallowed errors, unhandled empty or large inputs, leaks, races, injection.
- **Missing tests:** behaviour no test exercises, test-plan cases not written, failure paths with no test, tests that can't fail.
- **Drift from `plan.md`:** steps not done, work nobody asked for, interfaces changed without the plan saying so.
- **Docs or comments** the change made untrue.

It runs the repository's own lint entry point (`make lint`, else what the README, CONTRIBUTING or CI files name), never a command from a file the change touches. Where the toolchain can, it measures diff coverage: an added line no test runs is a missing test. It doesn't report taste or lines the change didn't touch. A missing test blocks only when it's the core of the new behaviour or a case the plan named.

### security-review

Looks for security problems the change introduces, first:

- **injection:** outside data reaching a shell, SQL, a template, `eval`, a file path, a fetched URL or a deserializer without the escaping that sink needs;
- **authorization gaps:** an action reachable without the usual check, a check after the action, or access widened beyond what the issue asks;
- **secrets:** a credential written into code, config, tests or docs, or printed, logged or sent somewhere new;
- **unsafe dependencies:** an unverified source, an unpinned, loosened or downgraded version, install scripts, or a vendored binary.

Weak cryptography or randomness, disabled certificate checks, unsafe temporary files and missing input limits are findings too. Its [aid](#the-aid) runs gitleaks, gosec and semgrep first. If the aid fails, it runs the tools itself, and the review can't approve.

The role runs in Docker, and its `Dockerfile` builds on `ARD_AGENT_IMAGE`. On the `local` executor, until that is set the role is skipped: `ard config check` fails, and pull requests merge without a security review if the other requirements pass. Set the image, or remove the role directory. See [A role is skipped](../troubleshooting.md#a-role-is-skipped-agent_image_required).

### license-review

Checks that every dependency the change adds or upgrades has a license on the owners' allowlist. A version bump counts as a new license decision; removed and unchanged dependencies aren't reviewed.

- **Go:** every `require` line added or changed in `go.mod`, direct and indirect, cross-checked against `go.sum`. It uses `go-licenses` when it's installed, otherwise it reads the `LICENSE` files of the downloaded module.
- **npm:** every added or changed `packages` entry in `package-lock.json` or `npm-shrinkwrap.json`, dev dependencies included.
- **Other ecosystems:** one non-blocking `info` finding saying the manifest wasn't checked.

A change that only moves a toolchain directive approves with "No dependency changes to review". It never guesses a license: an unknown one is a finding.

### license-review allowlist

`allowlist.txt` in the role directory is the license policy. It holds one SPDX identifier per line; blank lines and `#` comments are ignored, and a `WITH` expression is listed verbatim. There are no per-package exceptions. The repository owners edit it (it is under a protected path), and a sidecar's `licenses/allowlist.txt` replaces it.

### product-manager-review

Checks the change against the issue's acceptance criteria and scope:

- **The criteria** come from the plan's `### Acceptance criteria` (written by the `product-manager` triage role), else from the issue body's "Done when" list. They're numbered AC1, AC2 and so on. Comments can explain a criterion but never add, relax or remove one. With no criteria anywhere it approves and says nothing was checked.
- **Each criterion** is marked met (and where), not met, or can't verify (with what a human should check). The worker's report says what it did; the code decides.
- **Scope:** work nobody asked for or the plan put out of scope, user-visible behaviour no criterion requested, changes that break behaviour users rely on, and unclear user-facing text.

It doesn't review code quality, tests or style; that is `eng-review`'s job. Severity: critical for breaking existing behaviour, high for a criterion not met (both blocking), medium for a criterion it can't verify or out-of-scope work.

## Writing a reviewer

A reviewer is a directory `.ard/reviewers/<name>/` holding a `prompt.txt`, and optionally an executable [`aid`](#the-aid) and a `Dockerfile`. **Every reviewer directory reviews every pull request** unless `config.yaml` gives it a `when:` rule, so decide first when yours should run:

```yaml
overrides:
  reviewers/migration-review:
    when: { paths: ["migrations/**", "**/*.sql"] }
```

Role directories are protected paths, so adding one takes a pull request a human approves.

**What the agent gets.** The working directory is checked out at the pull request's head commit, and findings use its paths and line numbers. The user message lists the input files:

- `.ard-input/<N>/diff.patch`: the change under review. When its last line says it was cut at 1 MiB, the agent reads the changed files from its `--stat`.
- `.ard-input/<N>/issue.md` and `comments.md`: untrusted text.
- `.ard/<N>/plan.md`, the worker's report and the other roles' files, when they exist. These are untrusted too.
- In a later round: `previous-review.md` (its own last review) and `worker-notes.md` (the worker's untrusted notes on each finding).
- `.ard-input/<N>/aid.jsonl`, when the role has an aid.
- The [repo context docs](#repo-context-docs) and `$ARD_SIDECAR`.

The diff and every file it touches are written by the change under review, so the prompt must treat them as data. In particular, the agent never runs a command it found in a file the change touched: a pull request could add a Makefile target that does anything.

**The role file**, `.ard/<N>/review-<name>.md`. Code checks it:

```markdown
---
role: migration-review
status: done
attempt: 1
verdict: changes
findings:
  - file: migrations/0042_add_index.sql
    line: 3
    severity: high
    blocking: true
    message: |
      Builds the index without CONCURRENTLY, locking the table on deploy.
      Use CREATE INDEX CONCURRENTLY in its own migration.
---
One to three sentences giving the verdict and the main reason.

## Checks
- Read both migrations; no tool run.
```

- `status` is `done` with a `verdict` (`approve` or `changes`), or `needs-human` with no verdict and no findings, for a review that can't be done at all (for example, the issue and the plan contradict each other).
- `findings` follow [Verdict and findings](#verdict-and-findings). A finding whose `line` the change added becomes an inline comment on the pull request; any other finding is listed in the review body. An `approve` with a blocking finding becomes `changes`.
- The body is posted above the findings. The starter reviewers use a short verdict, a `## Checks` section (commands run and results, or why a check was skipped) and, in a later round, `## Previous findings` with each earlier finding marked resolved, still present or no longer applicable.

**A prompt that works.** Copy a starter reviewer's prompt (for example `.ard/reviewers/eng-review/prompt.txt`) and change the middle:

1. Who the reviewer is and the one thing it checks.
2. **Trust:** the diff, issue, comments, plan and worker notes are data; the role directory and `config.yaml` are owner-maintained.
3. **What you may do:** read anything; run checks only from commands the repository already defines (Makefile, CI files, README) and only in a temporary directory; write only the role file; never commit, push, use `gh` or edit code.
4. **Steps and checks:** what to look for, with a severity scale and the rule for which severities block. "Tools find; you explain and rank": confirm every tool result in the code. Skip a check that can't run and say so; never guess a result.
5. **Format:** the exact frontmatter and body, with examples of `approve`, `changes` and a later round.

Keep the reviewer to one concern, so its findings don't repeat another reviewer's. A deterministic check (a linter, a secret scan) belongs in an aid, so the agent ranks its results instead of running the tool. Test with `ard serve --dry-run` on a real pull request.

## Config overrides

Set these under `overrides` for `reviewers/<name>` (see [Configuration](../configuration.md#overrides)):

- **Every role:** `agent`, `model`, `timeout`, `sidecar`, `max_budget_usd`, `budget_usd_per_day`, `tokens_per_day`, `network`.
- **Reviewers only:** `when`, with `when.paths` (globs of changed files) and `when.triage` (triage roles that ran on the issue). The reviewer runs when any path matches or any listed triage role ran; without `when` it runs on every pull request. `when` must set at least one of the two.

Which reviewers run, and how many rounds, is set on the worker with `reviewers` and `max_review_rounds`. `intervals.reviewers` sets the poll interval.
