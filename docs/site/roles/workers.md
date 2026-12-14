# Workers

## What it does

A worker implements the plan. It edits code, tests and docs in its own worktree on a `worker/...` branch. The controller then commits the change, runs the tests and opens a draft pull request. When a test run is red the worker gets fix rounds, and when a reviewer asks for changes it gets review rounds.

## Inputs and outputs

- **Inputs:** the issue, its comments, `plan.md`, and on a fix round `test-output.log`.
- **Outputs:** code changes in the worktree and a report, `.ard/<issue#>/worker-<role>.md`, whose `status` is `done`, `needs-human`, `blocked` or `needs-network`.
- A worker may never change `.github/`, `.ard/` (other than its report), secret-shaped files, symlinks, binaries or files over 1 MiB, nor more changed lines than `diff_max_lines`. Any other change ends the job `needs-human`.

## Network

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
- `ard:review:<role>` is set on the pull request at close-out to request each review.
- `ard:tests:failed` means the worker could not get the tests green.
- `ard:needs-human` (see [Labels and issue states](../labels.md)) stops automation when the worker is blocked or the change is held.

## Starter roles

`engineer`.

## Config overrides

Set these under `overrides` for `workers/<name>` (see [Configuration](../configuration.md)): `tests`, `max_test_fixes`, `max_review_rounds`, `reviewers`, `diff_warn_lines`, `diff_max_lines`, `model`, `timeout`, `sidecar`.
