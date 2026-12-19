---
description: How work reaches Quillborne when more than one person or session works on it
---

# Way of working

1. Every change reaches `main` through a pull request. Nothing is pushed to `main`, and the ruleset on `main` refuses it. Anyone with write access merges a pull request, and no approval is needed.
2. Work starts from a task on the board of the `features` skill, one file under `.claude/tasks/features/`, numbered after the last. Before starting, read the board for the same concern; when a task holds it, the work joins that task instead of starting a second one. A new concern is taken as its own task first, and no GitHub issue is made for it.
3. A task is held by the agent whose worktree builds it; its `agent` line says who. A task that arrives for a surface an agent already holds joins that agent and its branch, never a second tree. Before it writes, that agent consults the specialists under `.claude/agents/` the task touches, and a specialist's "this is not a pattern" goes to the user: `features` skill 5.1 to 5.4.
4. One task, one branch, `feat/<number>-<slug>`, cut from the newest `main`. Open the pull request, never as a draft.
5. A pull request stays inside its task. A finding outside it is a new task, never a change folded in.
6. Before a pull request is opened, it is up to date with `main` and `just gate` is clean: zero errors and zero warnings.
7. A commit message is one line, under 72 characters, saying what the change does, with no number prefix. The body of a pull request is one short paragraph on what the change does and a numbered list of the files it changes with one line each, and no issue line.
8. A deploy happens only by a merge to `main`. A Samna Auth app change and a deployed database are the owner's: a contributor never runs `sauth` writes or smig against a deployed environment.
9. No secret, credential, personal address, host or machine path is committed, in code or in a rule. `.env` holds the values and stays local.
10. `.claude/rules/`, `.claude/skills/` and `.claude/index.json` are shared. Tasks and settings under `.claude/` stay on each machine and are ignored.
11. Every feature is a task on the board of the `features` skill, built on its own branch `feat/<number>-<slug>` in its own worktree cut from the newest `main`, where no server runs. The moment it works and `just check` is clean, the branch is pushed and merged locally into `verify/all` on the main checkout, the one server on http://localhost:5175, where the branches are aligned with each other and the user sees all of it together. On the user's word that it is right, each branch gets its pull request, is brought up to date with `main`, merged with `gh pr merge --merge` once its gate is clean, and its worktree and branch are removed; `verify/all` is then the new `main` with the branches still out merged into it again.
