# Plan for #1394

## Design

### Approach

This is the P2 slice of the design in `.ard/1388/plan.md`: a controller-side feed with no agent, no model call and no GitHub call. It changes nothing in the label stages, pool or job table.

**When it runs.** `ard serve` starts it only when the command center is shown and the executor is local. The persona (#1395) does not exist yet, so do not gate on it. Gate on `ui.operator` only if that key is on the default branch when you start. It stops and is waited for before the state store closes.

**Sources.**
- `state.events` with id greater than meta `operator.events_cursor`, polled every second in bounded batches.
- `mirror.Subscribe`. The callback only does a non-blocking send to a buffered channel. On a full channel, drop and log `operator.feed_dropped`.
- Warn and error records from the `snapshot.Ring`, tracked by a new in-memory `Seq`. Drop messages starting `operator.`. All of the feed's own logs use that prefix.

**Cursor and restart.**
- First start (no meta key): set the cursor to the current maximum event id and replay nothing.
- A record from `state.events` carries `event_id`. Append the line first, then `SetMeta`. A failed append leaves the cursor where it is, to be retried.
- On open, drop a partial last line. The start cursor is the larger of the meta value and the highest `event_id` in `events.jsonl` (or in `events.jsonl.1` when the current file has none), so a crash between append and `SetMeta` gives no duplicate.
- If that value exceeds the database's maximum id (rebuilt state), use the database's maximum.
- The no-gap, no-duplicate guarantee covers `state.events` only. Mirror and ring records are best effort and are lost while serve is down.

**Redaction.**
- Build one redactor in `servecmd`: environment secrets, the GitHub token (as `newRedactor` does), the model credentials, `closeout.PathRules("", "", host)` and `redact.DefaultPII()`.
- For every string taken from an event: `Redactor.Text`, then `committer.NeutraliseRefs`, then `closeout.Sanitize`. Do this before JSON encoding.
- If `Text` errors or flags, drop the whole record, advance the cursor past it and log `operator.record_withheld` with the source and rule ids only.

**File.** `<state.Dir(...)>/agents/main/data/events.jsonl`, directories 0700 (`state.EnsureDir`), file 0600. Every line has `"untrusted":true`, time, source, kind, issue, tier and cleaned text, plus `event_id` for state records. Rotate at 5 MiB to `events.jsonl.1`, keeping one. Dry-run is separate because `state.Dir` is.

**Tiers.** A pure function returns `silent`, `shown` or `wake`. All three are written to the file; `silent` is never displayed. Nothing acts on `wake`.

| Input | Tier |
|---|---|
| `EventFailure` | `wake` if `failure` is configured, else `shown` |
| mirror `KindLabels` or `KindNew` whose `Added` has `labels.NeedsHuman` | `wake` if `needs_human` is configured, else `shown` |
| `closeout`, `retry`, `usage_limit`, `kill`, `gate`, `merge`, `review_round`, `review_rerequest`, `budget_capped`, `pr_watch` | `shown` |
| mirror `KindState`, other `KindNew` | `shown` |
| ring warn and error | `shown` |
| `claim`, `tick_error`, `host_untrusted`, `digest`, `limits_notice`, other mirror changes, unknown kinds | `silent` |

**Config.** Add only `operator.wake`. Default `[failure, needs_human]`; those are the only two values. `[]` is valid and means nothing wakes; null takes the default. An unknown value or unknown key under `operator` is a config error. Read it from the current resolved config, so a reload applies. The other `operator.*` keys belong to later slices.

**Pane.** The dock (#1393) is not on the default branch at design time. If it still is not when you start, add no UI code. If it has landed, give the pane the cleaned `shown` and `wake` records through a small interface declared in `internal/ui`, pass text through `Clean`, and render dim batched lines as the UX section says.

**Not in this slice.** Wake timers and rate limits, the context exporter, turns, sessions, budget and persona.

### Affected modules

- `internal/operator` (new): record type, feed loop, cursor, tier function, `events.jsonl` writer. It takes its store, ring, redactor and wake list through small interfaces or funcs.
- `internal/state/events.go`: new `EventFilter.AfterID` and new `Store.MaxEventID`. No migration.
- `internal/snapshot/events.go`: new `Event.Seq`, assigned in `Ring.Append`.
- `internal/servecmd`: new `operator.go`, wired in `serve.go` (mirror subscription, ring, lifetime).
- `internal/config` (`raw.go`, `types.go`, `defaults.go`, `render.go`, `keys.go`): new `operator.wake`.
- `internal/ui`: only if the dock has landed.
- Docs: `docs/proposal.md` (observability, operator), `docs/site/configuration.md` (`operator.wake`, stating that nothing wakes yet), `docs/site/operations.md` (file location and redaction), `docs/layout.md` (`internal/operator`).
- Tests: restart with no duplicate or gap (including a crash between append and `SetMeta`), planted secret and `@mention` in `events.jsonl`, table test of tiers, config validation.

### ADR
ADR needed: no. It follows the #1388 design and reverses no recorded decision.
## UX

### Flows

**This slice adds no key, command, flag, screen, help row or config screen row.** It narrows the UX in `.ard/1388/plan.md` to the feed.

**Config.** The owner may set the list below. Omitted or null gives the default, `[]` is valid, and a repeated value counts once. The resolved config output shows `operator.wake` like other keys. `docs/site/configuration.md` states that nothing wakes an agent yet.

```yaml
operator:
  wake: [failure, needs_human]
```

**Dock not on the default branch.** The only visible results are `events.jsonl` and the log messages below. Add no UI code.

**Dock on the default branch.** `shown` and `wake` records appear in the pane's history; `silent` ones never do. Do not change the dock's states, hints or keys, and show nothing where the dock shows a one-line hint instead of a history.

- Every feed line is dim. `wake` looks the same as `shown`, because nothing wakes yet.
- Records for one issue within 30 s of the line's first record join that line. Records with no issue join each other the same way.
- A line appears with its first record and updates in place. Its time is the first record's, in the display zone.
- One record: `HH:MM  #1342  <item>`. Several: `HH:MM  #1342  3 events: <item> · <item> · <item>`. With no issue, leave out `#1342` and its spacing.
- Identical items merge as `<item> ×3`. The count before `events:` counts records. Show at most 3 distinct items, oldest first, then `· +2 more` (the number of records not shown).
- Long lines wrap with a hanging indent. Use `|` for `·` and `x` for `×` when `m.ascii`.
- Lines follow the dock's scrolling and `↓ N new` behaviour. The history starts empty on each serve start; `events.jsonl` is not read back into the pane.

### Messages

**Config errors**, in the existing `<file>: <key>: <message>` form, all reported together:

| Input | Key | Message |
|---|---|---|
| `operator: on` | `operator` | `must be a mapping with wake` |
| `operator: {budget: 1}` | `operator.budget` | `unknown key (want wake)` |
| `wake: failure` | `operator.wake` | `must be a list of strings` |
| `wake: [failure, retry]` | `operator.wake[1]` | `unknown value "retry" (want failure or needs_human)` |

A null `operator:` is valid. A non-string element gets the decode error at `operator.wake[i]`, as other string lists do.

**Item text.** This is also the `text` field in `events.jsonl`, without time or issue number. State records start with `<stage>:<role> ` when both are set (with one set, that one alone; with neither, nothing). A `: <value>` or other data field that is missing or empty is left out with its punctuation.

| Source | Item |
|---|---|
| `failure` | `failed: <reason>` |
| `closeout` | `closed out` |
| `retry` | `retried: <reason>` |
| `usage_limit` | `stopped at a usage limit` |
| `kill` | `killed: <reason>` |
| `gate` | `triage gate: <verdict>` |
| `merge` | `merged PR #<pr>` |
| `review_round` | `review round <round> <phase>` |
| `review_rerequest` | `review re-requested` |
| `budget_capped` | `daily budget reached` |
| `pr_watch` | `PR watch: <transition>` |
| any other state kind | the kind name |
| mirror, `ard:needs-human` added | `needs-human added` |
| mirror `KindNew` | `new` |
| mirror `KindState` | `closed` or `reopened` |
| other mirror changes | `<kind> changed` |
| ring warn | `warn: <msg>` |
| ring error | `error: <msg>` |

A mirror `KindNew` that has `ard:needs-human` uses `needs-human added`. Ring `Attrs` are not included. Each item is one line (newlines and tabs become spaces), at most 200 characters ending in `…`, cut after redaction. The pane also passes it through `Clean`.

**Log messages** (slog message and attributes; never any record text):

- `operator.not_started` (info): `reason="no command center"` or `reason="needs executor local"`
- `operator.record_withheld` (warn): `source`, `rules`
- `operator.feed_dropped` (warn): `source=mirror`
- `operator.feed_error` (warn): `op` (`poll`, `open`, `append`, `rotate` or `cursor`), `err` (redacted). Log once when an `op` starts failing, not on every one-second retry.

### Design files
none (the pane mock-ups in `.ard/1388/design/operator-pane.md` still apply)
## Docs

Document only what this PR ships: a feed written to disk, no agent, no model call, nothing wakes. Follow `## Design` and `## UX`; where the built code differs, document the code. Do not describe the persona, turns, budget or other `operator.*` keys.

### Docs to change

- `docs/site/configuration.md`, "Global keys" table: add a row with `operator.wake` in backticks in the first column (`internal/docscheck` matches it against `config.Keys()`), default `[failure, needs_human]`. It says: these are the only two values (a failed job; `ard:needs-human` added); they set which feed events are marked to wake the operator; nothing wakes an agent yet; `[]` means none; omitted or null gives the default; a reload applies it.
- `docs/site/operations.md`, "Logs and state": add an "Operator event feed" bullet covering:
  - it runs only with the command center and executor local;
  - its sources are stored controller events, issue mirror changes and warn and error log records;
  - the file is `~/.ard/state/<owner>/<repo>/agents/main/data/events.jsonl` (`state-dryrun/` under `--dry-run`), mode 0600, rotated to `events.jsonl.1` at 5 MiB, one kept;
  - text is redacted and refs and mentions are neutralised, every line is marked untrusted, and a record the scan flags or cannot redact is dropped and logged as `operator.record_withheld`;
  - stored events resume after a restart without duplicates or gaps (the first start replays nothing), while mirror changes and log records are best effort and are lost while serve is down.
- `docs/proposal.md`:
  - "Configuration" YAML: add `operator: { wake: [failure, needs_human] }` with a comment that nothing wakes yet.
  - "Guardrails", "Observability" bullet: add the feed (three sources, cursor and restart guarantee, file location, redaction and untrusted marking, the `silent`, `shown` and `wake` tiers).
  - "Guardrails": add a short "Operator event feed" bullet just before "Observability": controller code with no agent, model call or GitHub call, outside the label stages and pool; nothing acts on `wake` yet.
- `docs/layout.md`: add an `internal/operator/` line (operator event feed: cursor, redaction, tiers, `events.jsonl`).
- `docs/site/command-center.md`: only if the dock pane is on the default branch when you start. In its pane section, add that feed events appear as dim lines, batched per issue within 30 s, that `silent` events are not shown, and that the history starts empty on each serve start.

### Docs not changed

- `docs/site/command-center.md` when the dock pane has not landed: nothing new is on screen.
- `docs/site/keys.md`: no new key or action.
- `docs/site/security.md`: no agent reads the feed yet; the operator's isolation belongs with the agent slice.
- `docs/site/troubleshooting.md`: the feed adds no user-facing failure that needs a fix.
- `README.md`, `docs/site/getting-started.md`, `docs/site/roles/index.md`, `docs/site/kubernetes.md`: they concern the operator pane or persona, which other slices ship.
- `CLAUDE.md`, `.ard/PRODUCT.md`, `.ard/config.yaml`: human-owned; the default needs no config entry.
## Implementation

Follows `## Design`, `## UX` and `## Docs` above. The dock (#1393/#1422) is now on the default branch (`internal/ui/operator.go`, `ui.operator` key, `Model.WithOperator`, `opPaneRows`). Step 9 and the command-center doc line therefore apply.

### Steps

1. `internal/state/events.go`: add `AfterID int64` to `EventFilter` (apply `id > ?` in the existing list query) and new `func (s *Store) MaxEventID(ctx context.Context) (int64, error)` (0 when empty). Reason: the cursor polls by id; no migration. Tests in `internal/state` events test file.
2. `internal/snapshot/events.go`: add `Seq uint64` to `Event`, assigned under the lock in `Ring.Append` from a new counter field; add new `func (r *Ring) Since(seq uint64) []Event` returning events with `Seq > seq`, oldest first. Reason: the feed tracks ring position without duplicates.
3. `internal/config` (`raw.go`, `types.go`, `defaults.go`, `render.go`, `keys.go`): add `operator.wake` (`Operator{Wake []string}`), default `[failure, needs_human]`, null takes default, `[]` valid, duplicates counted once; validation errors exactly as in `## UX` (`operator`, `operator.budget`, `operator.wake`, `operator.wake[1]`). Register in `Keys()` and the resolved render output. Reason: the tier function reads it; `internal/docscheck` matches keys against docs.
4. `internal/operator` (new package): `Record` type (untrusted:true, time, source, kind, issue, tier, text, event_id); `Classify(source, kind string, needsHumanAdded bool, wake []string) Tier` with tiers `silent|shown|wake` per the Design table; item text builder per the UX table (one line, max 200 chars ending in `…`, cut after redaction); `Writer` for `events.jsonl` (dirs 0700 via `state.EnsureDir`, file 0600, drop partial last line on open, rotate at 5 MiB to `events.jsonl.1`, keep one, `MaxEventID`-style scan for highest `event_id` in current or rotated file); `Feed` with `Run(ctx)` polling `state.events` every second in bounded batches, a buffered channel for mirror events (non-blocking send, drop and log `operator.feed_dropped`), ring polling by `Seq` (skip messages starting `operator.`). Cursor: first start with no meta key `operator.events_cursor` sets it to the current max id; append line first, then `SetMeta`; start cursor is max(meta, highest file `event_id`), clamped to the database maximum. Redaction through a function passed in: `Redactor.Text`, then `committer.NeutraliseRefs`, then `closeout.Sanitize`; on error or flag drop the record, advance the cursor, log `operator.record_withheld` (source, rule ids only). `operator.feed_error` logged once per failing `op`. Dependencies through small interfaces (store, ring, redact func, wake func); check `internal/architecture` test for allowed imports of the new package and add it where required.
5. `internal/servecmd/operator.go` (new) and `serve.go`: build the redactor (env secrets, GitHub token as `newRedactor` does, model credentials, `closeout.PathRules("", "", host)`, `redact.DefaultPII()`), start the feed only when the command center is shown and the executor is local (else log `operator.not_started` with the reason), subscribe to the mirror, pass the ring and `state.Dir(...)/agents/main/data`, read `operator.wake` from the current resolved config on each classify so reload applies, stop and wait before the store closes.
6. `docs/site/configuration.md`: `operator.wake` row in Global keys.
7. `docs/site/operations.md`: "Operator event feed" bullet under Logs and state.
8. `docs/proposal.md` (Configuration YAML, Guardrails "Operator event feed" bullet and Observability bullet) and `docs/layout.md` (`internal/operator/` line).
9. `internal/ui/operator.go` (conversation area in `opPaneRows`; the pane shows the persona hint when there is no persona, so feed lines stay hidden then) and a new `internal/ui` feed file: small interface for cleaned `shown` and `wake` records, dim batched lines per `## UX` (30 s per issue, `×N`, at most 3 distinct items, `· +N more`, ascii fallbacks), wired from `servecmd`; add a paragraph to `docs/site/command-center.md`.
10. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/operator/... ./internal/state/... ./internal/snapshot/... ./internal/config/... ./internal/servecmd/... ./internal/docscheck/...`).
- `internal/operator` `TestCursorRestartNoDupNoGap`: append events, run feed, stop, add more events, restart on same dir and store; the file has each `event_id` exactly once and in order.
- `TestCrashBetweenAppendAndSetMeta`: file has id N, meta says N-1; restart emits no duplicate of N.
- `TestFirstStartReplaysNothing`; `TestCursorAboveDBMax` (rebuilt state uses database max); `TestPartialLastLineDropped`.
- `TestRedaction`: planted token-like secret and `@mention`/`#123` ref in event data, mirror and ring text; `events.jsonl` contains neither, every line has `"untrusted":true`, file mode 0600.
- `TestWithheldRecord`: redactor that flags or errors; record absent, cursor advanced, log has rule ids only.
- `TestClassifyTiers` (table): each row of the Design table, with wake configured `[failure,needs_human]`, `[]` and `[failure]`; unknown kinds are silent.
- `TestItemText` (table): each UX item, empty fields, newline and 200-character truncation.
- `TestRotate` at 5 MiB; `TestMirrorFullChannelDrops`; `TestRingSkipsOperatorPrefix`.
- `internal/snapshot`: `Seq` monotonic, `Since`. `internal/state`: `AfterID`, `MaxEventID` empty and non-empty.
- `internal/config`: defaults, null, `[]`, duplicates, the four error messages, render, reload. `internal/docscheck` passes with the new key.
- `internal/servecmd`: feed not started without command center or with non-local executor; started otherwise.
- Step 9 UI tests for batching, ×N, +N more, ascii, hidden when dock shows the hint.

### Risk
Medium. New package that writes redacted untrusted data to disk (security-sensitive; the redaction path is the key control), a new config key (public interface), and a background goroutine tied to serve lifetime (concurrency, shutdown before store close). No migration and no protected paths (nothing under `.github/`, `CLAUDE.md` or the `merge.protected_paths` list).

### Size
L. About 900 to 1,400 changed lines, including tests and docs. Files: `internal/state/events.go`, `internal/snapshot/events.go`, `internal/config/{raw,types,defaults,render,keys}.go`, new `internal/operator/*.go`, `internal/servecmd/{operator.go,serve.go}`, `docs/site/{configuration,operations}.md`, `docs/proposal.md`, `docs/layout.md`, plus tests; with the dock landed, `internal/ui` and `docs/site/command-center.md`.
## Requirements

### Requirements

- While `ard serve` shows the command center with the local executor, the controller keeps a feed of what is happening: stored controller events, issue mirror changes and warn and error log records. No agent, model call or GitHub call is involved.
- The feed is appended to the operator's `events.jsonl` in the per-repo state directory, redacted, with refs and mentions neutralised and every line marked untrusted.
- After a restart, stored events continue where they left off. Mirror changes and log records are best effort.
- The owner can set `operator.wake` to choose which of `failure` and `needs_human` are marked as waking the operator. Nothing wakes yet.
- If the dock pane is on the default branch when work starts, it shows the feed as dim, batched lines. If not, this change adds no UI.

Item wording, tiers, file format and messages are as in `## Design` and `## UX`.

### Acceptance criteria

1. With the command center shown and the executor local, a new stored event, a mirror change and a warn or error log record each add a line to `events.jsonl`; no persona or `.ard/agents/` file is needed.
2. Without the command center, or with a non-local executor, the feed does not start and `operator.not_started` is logged with the reason.
3. The first start replays no earlier stored events.
4. A test shows that across a restart, including a crash between writing a line and saving the cursor, every later stored event that is not withheld appears exactly once, in order.
5. A test with a planted secret and `@mention` shows that neither appears as written in `events.jsonl`, that issue refs are neutralised, that every line has `"untrusted":true` and that the file mode is 0600.
6. A record that the redactor flags or cannot redact is not written, `operator.record_withheld` is logged without its text, and later records are still processed.
7. A table test covers the classification of every row of the `## Design` tier table as `silent`, `shown` or `wake`, including with `wake` configured as both values, one value and `[]`.
8. `operator.wake` defaults to `[failure, needs_human]` when omitted or null, accepts `[]`, rejects unknown values and unknown keys under `operator` with the `## UX` messages, and applies on config reload.
9. No record, of any tier, starts an agent, model call, GitHub call or job.
10. If the dock pane is on the default branch, `shown` and `wake` records appear in it as dim, batched lines per `## UX`, and `silent` records do not. Otherwise no `internal/ui` change is made.
11. `docs/proposal.md`, `docs/site/configuration.md`, `docs/site/operations.md` and `docs/layout.md` are updated as `## Docs` lists, and say that nothing wakes an agent yet.

### Out of scope

- Any agent, session, persona, starter tree, turn, budget or model setting, and any `operator.*` key other than `wake`.
- Waking anything, wake batching or rate limits, and the context exporter.
- Dock layout, keys, focus, zoom or the `ui.operator` switch.
- Any operator action on issues, jobs or GitHub.
- A no-gap guarantee for mirror changes or log records.
