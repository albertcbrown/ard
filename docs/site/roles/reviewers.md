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

- `eng-review`: reviews the code change.
- `security-review`: reviews for security problems, with an [aid](#the-aid).
- `license-review`: runs only when a dependency manifest or lockfile changes (`go.mod`, `go.sum`, `package.json`, `package-lock.json`, `npm-shrinkwrap.json`). See [its allowlist](#license-review-allowlist).
- `product-manager-review`: runs only when the issue had `product-manager` triage. To also run it for some paths, add `paths` to its `when`, for example `when: { triage: [product-manager], paths: ["web/**"] }`.

### license-review allowlist

`allowlist.txt` in the role directory is the license policy. It holds one SPDX identifier per line; blank lines and `#` comments are ignored, and a `WITH` expression is listed verbatim. There are no per-package exceptions. The repository owners edit it (it is under a protected path), and a sidecar's `licenses/allowlist.txt` replaces it.

## Config overrides

Set these under `overrides` for `reviewers/<name>` (see [Configuration](../configuration.md#overrides)):

- **Every role:** `agent`, `model`, `timeout`, `sidecar`, `max_budget_usd`, `budget_usd_per_day`, `tokens_per_day`, `network`.
- **Reviewers only:** `when`, with `when.paths` (globs of changed files) and `when.triage` (triage roles that ran on the issue). The reviewer runs when any path matches or any listed triage role ran; without `when` it runs on every pull request. `when` must set at least one of the two.

Which reviewers run, and how many rounds, is set on the worker with `reviewers` and `max_review_rounds`. `intervals.reviewers` sets the poll interval.
