---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/serve.go"
    line: 473
    severity: low
    message: |
      With `ui.operator: off` the feed still runs and writes `events.jsonl`, and the docs do not say so.
      The plan's Design says to gate on `ui.operator` if the key is on the default branch, which it is, while AC1 names only the command center and local executor. An owner who turned the operator off may not expect the file. Either gate the feed on the key, or state in `operations.md` and the `ui.operator` row that it only hides the pane.
  - file: "internal/servecmd/operator.go"
    line: 55
    severity: low
    message: |
      After downtime with many stored events, the pane can silently miss the newest ones.
      The feed starts before the UI reads the channel and catches up from the saved cursor. Once 256 records are waiting, later (newer) ones are dropped from the pane, although the file keeps them. Caught-up lines also show only the time of day, so events from an earlier day can look like today's. Consider sending the pane only records from this serve run, or keeping the newest when full.
  - file: "internal/ui/opfeed.go"
    line: 97
    severity: low
    message: |
      A batched line can list its items newest first.
      Items are kept in arrival order. An earlier record that now joins a line (for example a stored event picked up after a mirror change) is listed after the newer one, while the line takes the earlier record's time. The plan's UX says items show oldest first. Consider ordering items by record time.
---
Approved: the acceptance criteria are met as far as reading the code shows, and the remaining findings are non-blocking. The batching gap from the previous round is fixed, and no tests were run in this review.

## Acceptance criteria
- AC1 met: stored events, mirror changes and warn/error ring records are all appended, with no persona check.
- AC2 met: `operator.not_started` is logged with either reason.
- AC3 met: with no saved cursor the feed starts at the current maximum event id.
- AC4 met: restart and crash-before-cursor-save handling and tests are present.
- AC5 met: redaction, ref and mention neutralising, the untrusted mark and mode 0600 are implemented and tested.
- AC6 met: flagged or failed records are withheld, logged without text, and processing continues.
- AC7 met: the tier table test covers the Design rows and the `wake` variants.
- AC8 met: the default, `[]`, the four error messages and reload are handled.
- AC9 met: the feed only reads, writes its file and cursor, and sends to the pane.
- AC10 met: shown and wake records appear as dim lines, silent ones do not, and a record up to 30 s earlier than a line's first record now joins it (internal/ui/opfeed.go line 86).
- AC11 met: the four listed docs are updated and say nothing wakes yet.

Criteria from the plan's Requirements. There was no worker report in `.ard/1394/`.
