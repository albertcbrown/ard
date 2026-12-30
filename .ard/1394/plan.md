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
