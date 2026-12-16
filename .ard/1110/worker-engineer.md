---
role: engineer
status: needs-human
attempt: 1
---
The review asks for the full mirror-only tick (plan steps 3 to 10) or a split of the issue. That is a large concurrency refactor of the triage loop, estimated at 1,500 to 2,500 changed lines. It does not fit this job's budget, and I did not want to leave a half-converted tick at the entry of the pipeline. I changed nothing this round.

## Open issues
- Recommended split: keep this PR as the 1m default plus the overrun watchdog (plan steps 1, 11, 12) and drop its claim to resolve the issue. File a follow-up for the mirror-only tick.
- Suggested order for the follow-up: (a) `mirror.Item.CreatedAt` and `Item.Issue()`, cached identity, and the unloaded-mirror guard in `Tick`; (b) candidates decided from the mirror and the live re-read in the claimed job; (c) sweep and fan-in moved off the tick, TickTimeout cut to 30s, and the repo-lock audit.
- The `.ard/config.yaml` comment still says 15m. A maintainer needs to change it by hand.
