---
role: engineer
status: done
attempt: 1
---
Plans a new internal/deps package that merges the engineer's suggested blocked_by list with deterministic file-overlap and migration detection, and sets GitHub's Blocked by links through the effect layer with one explanatory comment, cycle checks and memory of removed links. Size L, risk medium because it adds a GitHub write path, a state migration and a new result-file key.

## Open issues
- The live prompts under `.ard/triage/` are protected, so syncing them is a separate human PR; the plan lists it as step 10 and leaves it out of the worker's change.
- GitHub does not say who removed a dependency. The plan detects a removal by comparing links ard added (kept in state) with the live Blocked by list; a maintainer should confirm that rule.
- The plan assumes the add-dependency API takes the blocker's numeric issue id, so the HTTP client looks it up first; the worker should check this against the API docs.
- File-overlap detection depends on file paths named in other plans; the plan ignores `.ard/` paths and common docs files to avoid chaining every issue. The exact ignore list is a design choice to review.
