---
role: engineer
status: done
attempt: 1
---
Adds three test functions in internal/ui: one calling WithRelated by name, one table test for blockerRow, and one that reaches jobScrollBy by remapping the log scroll keys so the job page handles them itself. Size S, risk low because no production code changes.

## Open issues
- jobScrollBy is only reached when the log-screen scroll keys are remapped, since the log handler takes those keys first by default. A maintainer may want to treat it as dead code instead; the plan tests it through a remap.
- Issues 984 and 985 also touch internal/ui tests, so merges may conflict.
