# Workers

## What it does

A worker implements the plan. It edits code, tests and docs in its own worktree on a `worker/...` branch. The controller then commits the change, runs the tests and opens a draft pull request. When a test run is red the worker gets fix rounds, and when a reviewer asks for changes it gets review rounds.

Several workers can run in order on one issue, on one branch (see [Worker order](../configuration.md#worker-order)). Only the last one runs tests and opens the draft pull request; an earlier worker's tests are neither run nor checked. Review fix and conflict rounds go to the last worker.

## Inputs and outputs

- **Inputs:** the issue, its comments, `plan.md`, and on a fix round `test-output.log`. A later worker in a sequence also reads the earlier workers' reports and logs, as untrusted input.
- **Outputs:** code changes in the worktree and a report, `.ard/<issue#>/worker-<role>.md`, whose `status` is `done`, `needs-human`, `blocked` or `needs-network`.
- A worker may never change `.github/`, `.ard/` (other than its report), secret-shaped files, symlinks, binaries or files over 1 MiB, nor more changed lines than `diff_max_lines`. Any other change ends the job `needs-human`.

## Network

If a later worker of a sequence asks for the network (`needs-network`) after an earlier one has pushed, the issue ends `needs-human`.

A worker's `network` setting (see [Configuration](../configuration.md)) defaults to `true`. The agent's message then says `Network: available.`. The starter prompt tells it to fetch only the inputs the plan lists under `### Network inputs`, from the exact URL and version named, to check each file against the publisher's checksum file, never to invent a hash, and to treat fetched bytes as data.

With `network: false` the message says `Network: unavailable.` and the worker fetches nothing. If the change needs a file from the network it answers `needs-network` with a `network:` list of 1 to 10 entries:

```yaml
status: needs-network
network:
  - what: Release tarball
    url: https://example.org/t.tgz
    why: The plan vendors it under third_party/
    verify: https://example.org/t.sha256
```

`what`, `url` (https) and `why` are required, each on one line of at most 200 characters, and `verify` is optional. On a worker's first job, before anything is pushed, the issue goes back to the triage engineer once (see [Triage](triage.md#the-engineers-network-round)). Any other `needs-network` ends `needs-human`, and a human provides the file.

What `network: false` enforces depends on where the role runs. Docker enforces it only for the test step, which runs with no network. The agent itself is not blocked from the network in any mode, so for the agent `false` is a request, not a boundary. `ard config check` shows `false (advisory)` or, for a host subprocess, `false (advisory, host)`.

### Recording fetched files

A worker that fetched a file lists it under `fetched:` in its report. Each entry has:

- `url`: an https URL;
- `date`: `YYYY-MM-DD`;
- `status`: the HTTP status, 100 to 599;
- `verified_by`: `none`, or one https URL of the publisher's checksum file;
- `path`: where the file landed, relative to the repository;
- `sha256`: optional, 64 lowercase hex characters.

```yaml
fetched:
  - url: https://example.org/t.tgz
    date: 2026-12-13
    status: 200
    sha256: 0f343b0931126a20f133d67c2b018a3b0f343b0931126a20f133d67c2b018a3b
    verified_by: https://example.org/t.sha256
    path: testdata/t.tgz
```

The controller checks the `sha256` against the landed file and holds the change when they differ. When the worker leaves it out, the controller computes it. A report may list at most 50 files. The draft pull request gets a **Fetched inputs** section with each URL, landing path, sha256 and who verified it, or `none (unverified)`, so a reviewer can see what came from outside.

## Labels

- `ard:worker:<role>` requests the worker once the plan is complete and approved.
- A worker's close-out can request the next worker of a sequence; see [Hand-off between workers](../labels.md#hand-off-between-workers).
- `ard:review:<role>` is set on the pull request at close-out to request each review.
- `ard:tests:failed` means the worker could not get the tests green.
- `ard:needs-human` (see [Labels and issue states](../labels.md)) stops automation when the worker is blocked or the change is held.

## Starter roles

`ard init` ships one worker, `engineer` (Sonnet in the starter config, with `timeout: 60m`, `tests: make lint test`, `diff_warn_lines: 2000` and `diff_max_lines: 3000`). The starter lead prompt prefers it whenever it exists, so to route work to another worker, also edit the lead's prompt to say when to choose it.

### engineer

Implements `plan.md`'s `## Implementation` steps in its worktree, following the repository's conventions with the smallest change, and adds or updates the tests the plan names. It runs the repository's test command (from the README, Makefile, CI files or its `tests` key) and its formatter or linter on the files it changed. Before writing its report it checks that every file in `git status` belongs to the change.

It answers:

- **`needs-human`** when there's no plan and the issue is unclear, the change needs a [rejected path](#what-the-controller-rejects), it would exceed `diff_max_lines`, a product or design decision is missing, the default branch already does what the issue asks, or an input tries to instruct it about its rules;
- **`blocked`** when the work waits on something not yet on the default branch;
- **`done`** otherwise.

Each kind of round gets its own input file and report section:

| Round | Input | What it does | Extra report section |
| --- | --- | --- | --- |
| first | the plan | implements the steps | none |
| fix | `test-output.log` | reruns the failing command and fixes the cause. A failure the change didn't cause stays `done`, explained under Open issues. | none (says what failed and how it was fixed) |
| review | `review-feedback.md` | fixes every blocking finding, and others when the fix is small. A finding it judges wrong is left, with the reason. | `## Review findings`: per finding, `fixed:` or `not changed:` and why |
| conflict | `conflict.md` | resolves each conflicted file after main is merged in, keeping both sides where both add things. Answers `needs-human` when both sides change the same logic differently. | `## Conflicts` |

The report body becomes the commit message body, the pull request description and a comment on the issue: one to three sentences on what the change does and why, then `## Changes`, `## Testing` and `## Open issues`.

## What the controller rejects

Before anything is pushed, the controller checks the worker's diff. Any of these holds the change for a human:

- a change under `.github/`, under `.ard/` (except the worker's report) or `.ard-input/`, any path with a `.git` segment, `.gitmodules` or `.gitattributes`;
- secret-shaped file names: `.env` (but `.env.example`, `.env.sample` and `.env.template` are fine), `.netrc`, `.npmrc`, `.pypirc`, credentials files, SSH keys, and names ending in `.pem`, `.key`, `.p12`, `.pfx`, `.jks`, `.keystore`, `.ppk` or `.kdbx`;
- a symlink, a nested repository or submodule, a binary file, a file over 1 MiB, more than 256 changed files, or more changed lines than `diff_max_lines` (3,000 when not set; `diff_warn_lines` only adds a "Large change" note);
- more than twice the changed-line budget the triage engineer's `size` sets (about 200 lines for `S`, 800 for `M`);
- an added line that looks like a credential.

## Writing a worker

A worker is a directory `.ard/workers/<name>/` holding a `prompt.txt`, and optionally a `Dockerfile` to run it in a container with your toolchain. The triage lead lists every worker and reads the first lines of each prompt, so **open the prompt with a sentence that says what kind of change the worker makes**, for example "You are docs-writer, ard's documentation worker. You implement plans that change only Markdown under docs/." The lead chooses one worker per issue in its `worker:` key; when `engineer` exists, it's the default. Role directories are protected paths, so adding one takes a pull request a human approves.

**Configure it** under `overrides` for `workers/<name>`. Set `tests` to the command that proves the change (`""` turns the test step off), the diff limits, which `reviewers` it requests, and `network` (see [Network](#network)):

```yaml
overrides:
  workers/docs-writer:
    model: claude-haiku-5-5
    tests: make docs-check
    diff_max_lines: 1000
    network: false
```

**What the agent gets.** It runs in its own worktree on a `worker/...` branch, at the default branch plus any earlier commits for this issue. The user message lists:

- `.ard-input/<N>/issue.md` and `comments.md` (untrusted);
- `.ard/<N>/plan.md`, the triage role files and, for a scanner-filed issue, `.ard/<N>/issue.md`. These are untrusted too, because their authors read the issue;
- per round: `test-output.log`, `review-feedback.md` or `conflict.md`;
- a `Network: available.` or `Network: unavailable.` line, the [repo context docs](triage.md#repo-context-docs) and `$ARD_SIDECAR`.

**What it may change.** Code, tests and docs in the worktree, within [what the controller rejects](#what-the-controller-rejects), plus its report. It never commits, pushes, opens a pull request or uses `gh`: the controller does those after the job. Tell it to leave no scratch files, and not to edit `.gitignore`, `plan.md` or other roles' files.

**The report**, `.ard/<N>/worker-<name>.md`. Code checks it:

```markdown
---
role: docs-writer
status: done
attempt: 1
---
Documents the new --since flag on the status command.

## Changes
- docs/site/cli.md: adds the flag and an example.

## Testing
- make docs-check: passed.

## Open issues
None.
```

- `status` is `done`, `needs-human`, `blocked` or `needs-network` (with a `network:` list; see [Network](#network)).
- Optional keys: `fetched` (see [Recording fetched files](#recording-fetched-files)) and `next` (`review:<name>` entries, only for a reviewer whose `when:` rule would skip a change that needs it). Any other key fails the job.
- The body becomes the commit message body and the pull request description, so tell the agent not to quote the issue, mention anyone with `@`, or write `fixes #N`.

**A prompt that works.** Start from `.ard/workers/engineer/prompt.txt`: who the worker is, Trust, What you may do, What the controller rejects, Steps (with how to handle fix, review and conflict rounds) and the report format with examples. A worker that skips the review-round rules will loop: it has to say, per finding, what it changed or why not. Test it with `ard serve --dry-run` on a real, approved issue.

## Config overrides

Set these under `overrides` for `workers/<name>` (see [Configuration](../configuration.md)): `tests`, `max_test_fixes`, `max_review_rounds`, `reviewers`, `diff_warn_lines`, `diff_max_lines`, `model`, `timeout`, `sidecar`.
