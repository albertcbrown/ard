---
role: product-manager-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/opfeed.go"
    line: 86
    severity: high
    blocking: true
    message: |
      AC10 not met in part: records for one issue that arrive together often land on separate pane lines instead of one batched line.
      A record joins a line only when its time is at or after the line's first record (d >= 0). Each poll emits mirror changes first, stamped with the poll time, and stored events afterwards, stamped with their earlier event time (kept to whole seconds). So a `needs-human added` change and a stored event for the same issue, picked up in the same poll, give d < 0 and start a second line. The plan's UX says records for one issue within 30 s of the line's first record join that line.
      Fix: also join a record whose time is up to 30 s before the line's first record (keeping the earlier time on the line), or deliver each poll's records in time order. Cover the mirror-then-stored-event case in a test.
  - file: "internal/servecmd/serve.go"
    line: 473
    severity: low
    message: |
      With `ui.operator: off` the feed still runs and writes `events.jsonl`, and the docs do not say so.
      The plan's Design says to gate on `ui.operator` if the key is on the default branch, which it is, while AC1 names only the command center and local executor. An owner who turned the operator off may not expect the file. Either gate the feed on the key, or state in `operations.md` and the `ui.operator` docs that it only hides the pane.
  - file: "internal/servecmd/operator.go"
    line: 55
    severity: low
    message: |
      After downtime with many stored events, the pane can silently miss the newest ones.
      The feed starts before the UI reads the channel and catches up from the saved cursor. Once 256 records are waiting, later (newer) ones are dropped from the pane, although the file keeps them. Caught-up lines also show only HH:MM, so events from an earlier day look like today's. Consider sending the pane only records from this serve run, or keeping the newest when full.
  - file: "docs/site/command-center.md"
    line: 115
    severity: low
    message: |
      The pane section still says it has "an empty conversation area", which the new Event feed bullet contradicts.
      Reword it to say the area shows the event feed when the persona is present, and that nothing can be sent yet.
---
Needs changes: the pane's batching splits records for the same issue in a common arrival order, so AC10 is only partly met. The other criteria are met as far as reading the code shows; no tests were run.

## Acceptance criteria
- AC1 met: stored events, mirror changes and warn/error ring records are all appended, with no persona check.
- AC2 met: `operator.not_started` is logged with either reason.
- AC3 met: with no saved cursor it starts at the current maximum event id.
- AC4 met: restart and crash-before-cursor-save tests are present.
- AC5 met: the planted secret, `@mention`, closing ref, untrusted mark and 0600 mode are tested.
- AC6 met: flagged or failed records are withheld, logged without text, and processing continues.
- AC7 met: the tier table test covers the Design rows and the `wake` variants.
- AC8 met: default, `[]`, the error messages and reload are handled.
- AC9 met: the feed only reads, writes its file and cursor, and sends to the pane.
- AC10 not met: dim lines appear and `silent` records are excluded, but batching is incomplete.
- AC11 met: the four listed docs are updated and say nothing wakes yet.

Criteria from the plan's Requirements. There was no worker report in `.ard/1394/`.
