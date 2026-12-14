---
role: engineer
status: done
attempt: 1
---
Adds a regex filter (`/`), a highlight-only search mode (`ctrl+f`) and `n`/`N` match jumping to the shared log viewport on view 3, the job page and the scanner page, with early key capture, the `esc` order and the cache key change. The plan has ten steps with tests and goldens. Size L, risk medium because it touches shared viewport code and early key dispatch.

## Open issues
- Search mode is entered with `ctrl+f`, and `tab` inside the input switches filter and search. This was checked against the keymap registry; no clash found.
- The worker should confirm the grapheme-cluster library is already a direct or indirect dependency in go.mod before using it. No new dependency is expected.
- Only the docs/proposal.md view 3, job page and scanner page key lists are in this part. Marks (`m`) are left to part 5.
