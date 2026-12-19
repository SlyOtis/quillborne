---
name: features
description: Take features in as they arrive in one session, keep the local board of them, give each surface one worktree and an agent that builds every task on it together, and merge the moment it works. Use when the user hands over a feature, a fix or a list of them, when a feature is to run beside another, when an agent reports its work done, when a pull request from a worktree is to be verified and merged, or when the user asks what is in motion.
argument-hint: "[board|take <title> <slug>|tree <number> <slug>|land <slug>]"
allowed-tools: Bash(bash .claude/skills/features/scripts/*), Bash(gh *), Bash(git *), Bash(just *), Agent, SendMessage, Read, Grep, Glob
---

# Features

One session is the table: it takes the features in, keeps the board, hands the features of one surface to one agent in one worktree, merges what comes back into the main checkout locally, and cuts the pull requests once the user has seen it. The agents build; the table never builds a feature itself while agents are out, so it is free to listen for the next one. The base is the global `tasks` skill, `~/.claude/skills/tasks/SKILL.md`; this skill adds worktrees, the `verify/all` merge and pull requests on top of it. The board is local, one file per task under `.claude/tasks/features/`, and `workflow.md` says how work reaches `main`.

There is one server: the main checkout on http://localhost:5175, always running, on the local branch `verify/all`, the newest `main` with every finished task branch merged into it, so the user sees all the work together. A worktree never starts a server, a stack, Vite or a container; its tests build and drop their own database on the main checkout's Postgres.

## The scripts

```
bash .claude/skills/features/scripts/board.sh                          the tasks not done, the worktrees and main's head
bash .claude/skills/features/scripts/take.sh "<title>" <slug> [words]  a task file, numbered after the last, with the user's words
bash .claude/skills/features/scripts/tree.sh <number> <slug> [fix]     the worktree ../quillborne-<slug> on feat/<number>-<slug> from the newest main; the task turns building
bash .claude/skills/features/scripts/land.sh <slug>                    after the merge to main: the worktree and its branch removed, the main checkout on main and pulled; the task turns done
```

A task file is `title`, `slug`, `state` (`open`, `building`, `review`, `done`), `branch`, `tree`, `pr`, `agent`, a blank line and the user's words. `take.sh` writes it, `tree.sh` and `land.sh` move its state, and the table writes `pr`, `agent` and `review` with `sed -i ''`. No agent in a worktree updates or adds a package: `web/node_modules` there is the main checkout's.

Read [references/scripts.md](references/scripts.md) when a script refuses, for a `fix` branch or a branch that already exists, and when several tasks share one tree.

## Intake

1. Every feature the user hands over becomes a task before anything else: `take.sh` with a short title, a slug and the user's words as said, nothing inferred. A list is one task per item in the order given, and a task that cannot start before another says so in its words. Nothing goes to GitHub for a task.
2. Keep listening. Between every step below, read what the user said since and take it in the same way; a new feature never waits for the one in flight.
3. Order the board by what the user said first, then by what blocks what. Tasks on the same files, page or surface share one worktree, one agent, one branch and one pull request and are fixed together; one that arrives for a surface an agent already holds joins that agent through `SendMessage` with the new words and its own task number, never a second tree. Only surfaces apart get a worktree each and run side by side.

## Handing a task to an agent

4. `tree.sh <number> <slug>`, then one `Agent` of the named type for the surface (`go`, `design`, `svelte`, `bash`, `sql`, `claimius`, `tester`), `general-purpose` only for work no named agent covers, with `isolation` unset because the tree is already made; its name goes into the task's `agent` line. Read [references/brief.md](references/brief.md) before writing a brief: what it carries, in order, and which specialist each path calls for.
5. What a brief rests on is checked against git, never memory, as `~/.claude/skills/clean-code/SKILL.md` says; `~/.claude/hooks/read_gate.sh` appends the working tree to the brief.

## The specialists

5.1. Six agents under `.claude/agents/` each own one concern and its rule file: `go`, `claimius`, `sql`, `design`, `tester` and `reviewer`.
5.2. The brief names which of them the task touches.
5.3. The building agent consults each named specialist, through `Agent` with that name, before it writes, with the task's words and the files it means to change, and again at every case the brief did not settle. It builds what the specialist answers or hands that part over, and never guesses where a specialist exists.
5.4. A specialist's "this is not a pattern" is a stop: the building agent changes nothing for that part and reports the line unchanged, the table takes it to the user, and no agent settles it between themselves.

## When an agent reports

Read [references/verify.md](references/verify.md) when a report comes back: what to check in the diff, the reviewer's run, the merge and the pull requests step by step.

6. Set the task to `review` and read the branch's diff against main, not the report.
7. Merge the branch into `verify/all` on the main checkout, run `just check`, and tell the user it is on http://localhost:5175. The server is never stopped for it. Then `bash ~/.claude/skills/tasks/scripts/task.sh board merged verify/all` lists every task whose branch is on `verify/all` and still says `building`; each is moved to `review`, so `building` means an agent still has work out and `review` means it is on 5175 waiting for the user's word.
7.1. The `reviewer` runs on the branch when the agent reports and again before the merge; each real failure is a bug task on the board, and nothing merges while the verdict is `failing`.
8. On the user's word that what is on 5175 is right, each branch gets its pull request through the `github` skill and is merged once its gate is clean, one after another. Then `land.sh <slug>`, and `verify/all` is the new `main` with the branches still out merged into it again.
9. A feature that comes back wrong goes back to the same agent through `SendMessage` with what is wrong in the user's words, never rebuilt by the table.

## Several sessions

10. Another session in the same checkout is told once, through `SendMessage`, which files it owns and which are this session's; each commits only its own, and a change to a file the other owns is handed over. A branch two sessions share has one pull request.

## Hand over

11. Tell the user, per task: its number, the branch, the pull request and its state, and what, if anything, waits on them. The board is `board.sh`; nothing is restated from memory.
