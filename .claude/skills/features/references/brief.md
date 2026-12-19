# The brief and the specialists

## The brief, in this order

1. The worktree path, and that every command runs from it.
2. The task number and the user's words for the feature, nothing inferred.
3. The files it owns and the files it must not touch.
4. The contract it must not break: `~/.claude/skills/clean-code/SKILL.md`, the api spec as served and `data.md` Claims decide every read and write.
5. The mechanism it must reuse, named by path.
6. The specialists the task touches, from the table below; the agent that builds is the type for its surface, `SKILL.md` 4.
7. That it never starts a server, a stack, Vite or a container, and checks with `just check` and the specs of what it touched.
8. That it commits on its branch with one line saying what the change does, pushes the branch and opens no pull request.
9. That it reports the branch head, the files it changed, every new name and what it could not do.
10. That once it reports it is finished and waits on nothing in the background.

No verification, screenshot or test step beyond the gate unless the user asked for one. The brief names the diff, never a section: a brief that names a section produces that section.

## What a brief points at

1. A brief points an agent at the lines it needs, `file:line` or a named section, never at a large file whole. `DESIGN.md` is never read whole: the brief names the section, `Do's and Don'ts` and the one of what is built (`Colors`, `Typography`, `Layout`, `Components` or `Themes`).
2. A brief never tells an agent to read the rules, `CLAUDE.md`, `setup.md` or `workflow.md`: a path-scoped rule loads when the agent reads a file its `paths:` match and the other three are in every agent's context. Where a rule matters it is named by file and section, such as `claimius.md` 1 to 7.

## The specialists

Each is an agent under `.claude/agents/` owning one concern and its rule file; the rule loads itself when the agent reads a file it scopes.

| Agent | Concern | Rule file | Named in the brief for |
|---|---|---|---|
| `go` | the service's Go | `go.md` | anything under `internal/` or `cmd/` |
| `claimius` | Samna Auth, the middleware and who reads what | `claimius.md` | anything that decides who reads or writes |
| `sql` | the tables and smig | `sql.md` | anything under `database/` |
| `design` | components and the look through impeccable | `components.md`, `buttons.md`, `DESIGN.md` | anything under `web/src/components`, `web/src/pages` or `web/src/app.css` |
| `tester` | what a change is tested with | `tests.md` | every task that adds or changes logic |
| `reviewer` | runs the gate and locates what fails | | run by the table, `verify.md` |
| `svelte` | Svelte written to a pointed task | | Svelte under `web/` that is no design work |
| `bash` | bash written to a pointed task | | anything under `scripts/` |
