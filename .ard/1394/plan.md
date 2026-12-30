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
