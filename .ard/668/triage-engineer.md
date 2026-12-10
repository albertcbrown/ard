---
role: engineer
status: done
attempt: 1
---
Adds an optional per-loop outcome report and a bounded open-issues cache, then derives blocking reasons, the idle reason and the "needs you" items into the snapshot that the UI draws, with the glossary on the help screen. The plan has ten steps with a fixture test for every reason. Size L, risk medium because it touches the controller loop interface and concurrent tick state.

## Open issues
- The exact reason wording and the full-screen help come from the parent issue and a sibling slice; if that help has not landed, the glossary goes into the current help block.
- The plan reuses the loops' existing searches to fill the cache, so no new GitHub call is added. The merger's diff-guard hold and the per-loop skip reasons are mapped from existing log reasons, so a maintainer should check the wording.
