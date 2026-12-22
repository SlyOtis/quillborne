---
description: How work reaches Quillborne when more than one person or session works on it
---

# Way of working

1. Every change reaches `main` through a pull request. Nothing is pushed to `main`, and the ruleset on `main` refuses it. Anyone with write access merges a pull request, and no approval is needed.
2. Many people work on this repo, so work is cut small: one concern, one branch, one pull request, small enough to be read in one sitting and merged the same day. A small pull request merges before `main` moves under it; a large one conflicts with everyone else's.
3. A commit is one step that works, made as soon as it works and pushed with it, so the branch on the remote is the work as it stands. Before it writes, an agent consults the specialists under `.claude/agents/` the change touches, and a specialist's "this is not a pattern" goes to the user.
4. One concern, one branch, `feat/<slug>` or `fix/<slug>`, cut from the newest `origin/main` after a fetch. Open the pull request, never as a draft.
5. A pull request stays inside its concern. A finding outside it is a branch and a pull request of its own, never a change folded in.
6. Before a pull request is opened, it is up to date with `main` and `just gate` is clean: zero errors and zero warnings.
7. A commit message is one line, under 72 characters, saying what the change does, with no number prefix. The body of a pull request is one short paragraph on what the change does and a numbered list of the files it changes with one line each, and no issue line.
8. A deploy happens only by a merge to `main`. A Samna Auth app change and a deployed database are the owner's: a contributor never runs `sauth` writes or smig against a deployed environment.
9. No secret, credential, personal address, host or machine path is committed, in code or in a rule. `.env` holds the values and stays local.
10. `.claude/rules/`, `.claude/skills/` and `.claude/index.json` are shared. Settings under `.claude/` stay on each machine and are ignored.
11. Done is merged on the remote. Once the pull request is up to date with `main` and its gate is clean, its author merges it with `gh pr merge --merge` without asking, then checks out `main`, pulls it from the remote and removes the branch. The next branch is cut from that pull. What other people built arrives only by pulling `main`: branches are never merged into each other locally, and a branch that fell behind takes `origin/main` by merge before it goes on.
