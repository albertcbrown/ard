---
role: engineer
status: done
attempt: 1
---
Adds a new keys reference page with a nav entry and links, moves the existing action table out of the configuration page, and adds a test that fails when the page and the key registry disagree. Size M, risk low.

## Open issues
- The earlier note that `ard config keys` is still a stub is wrong. It has merged and is wired into the binary, and the plan documents it. The stub line in internal/cli/cli_test.go only covers the default handler.
- configuration.md already holds a full action table that matches the registry, so the plan moves it rather than writing a second copy.
- Another open issue also edits mkdocs.yml, so the nav line may need a small rebase.
- The proposal's pointer to the action names changes to the new page.
