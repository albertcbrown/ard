---
role: engineer
status: done
attempt: 1
---
Moves the transcript grouping out of the UI into a new pure package, internal/agent/transcript, which renders plain text with per-block timestamps in a given zone and a result-line limit. The displayers gain event times, the UI styles the package's blocks, and goldens and docs are updated in the same change. Size L, risk medium because the shared display line type and the UI transcript path change.

## Open issues
- Kimi events carry no time and the Kimi adapter is stateless, so the plan makes the renderer carry the last known time forward.
- The footer needs token counts the current done line lacks, so the plan adds optional fields to the display line.
- The UI goldens should change only by the added timestamps; the worker should check that diff.
