<!--
Where the project is heading. Owned by humans; agents read it but never edit it.
Optional: delete this file if you do not want it. A copy that still has only these headings counts as absent.
Keep it short: under about 150 lines.
Last reviewed: 2026-12-01
-->

# Vision

Start on one repository (`albertcbrown/ard`, dogfooding) with a human approval gate, and widen only when the numbers say the loop is trustworthy (proposal, Rollout). The stated path:

- **Phase 2, all roles:** every triage role, all four reviewers, review fix rounds, the merger and the remaining scanners. Gate 3: half of scanner issues merge with no human code edits.
- **Phase 3, scale:** the Kubernetes executor on the "spark" cluster, a second repository, a shared roles repository, budgets and the daily digest, limits-aware scheduling, and more agent adapters.
- **Phase 4, docs and site:** user documentation published as a GitHub Pages site.
- **Phase 5, distribution:** versioned releases and a Homebrew cask.

<!-- OWNER: fill in: the direction beyond Phase 5 (12-24 months), and the bets this direction rests on. -->

# Principles

As the repository states them ([CLAUDE.md](../CLAUDE.md) invariants, proposal Guardrails):

1. **The controller owns every side effect.** Agents edit files and report through their role file; code, not prompts, sets labels, comments, commits, pushes and merges.
2. **Controls sit in code and permissions, not in prompts.** Agents read text strangers can write, so guards, path checks and tokens enforce the rules.
3. **Untrusted text is data.** It reaches agents as files marked untrusted, never spliced into a prompt.
4. **Fail closed.** The secret scan, the result untar and the budget gate refuse on doubt.
5. **Humans own the rules.** Config, role directories and these context docs are human-owned; ard only proposes them, in a pull request a human merges.
6. **Dry-run first.** Every side effect honours `--dry-run`, and each phase starts in dry-run or behind a human gate.
7. **Widen on evidence.** A phase ends at a measured gate, not a date.

<!-- OWNER: fill in: confirm or reorder this list into priority order for trade-offs; the repository does not state one. -->

# Roadmap

Work is tracked as GitHub issues in phase milestones, and the rule is to pick from the lowest open phase (CLAUDE.md, Workflow). [docs/TODO.md](../docs/TODO.md) lists the open issues per phase. At this review the open gates are #26 (Gate 1 soak) and #53 (Gate 3), and Phase 3's main items are the Kubernetes executor (#54), the agent image and role images (#55, #245), the kimi adapter (#56) and limits-aware scheduling (#63).

<!-- OWNER: fill in: near-term priorities beyond phase order, if any. -->

# Out of scope

Product-scope non-goals are in [PRODUCT.md](PRODUCT.md).

<!-- OWNER: fill in: directions the project will not take, with the reason, and the open strategic questions. -->
