# From the report to the landed branch

## Reading the report

1. Set the task's `state` to `review` and read the branch's diff against main, not the report.
2. A route, a verb and a state group move together, `cli.md`.
3. A thing a player sees has its records in `database/state/local.ndjson`, `setup.md` Local test data.

## The reviewer

1. A building agent runs the `debug` skill on its own surface before it reports done: the newest `main`, the lint and the type check, where each error is and whose, the fix forward.
2. When it reports done, and again before the merge, the `reviewer` runs on the branch: the `debug` skill on every surface, then the gate part by part, each failure as one line with the file and line of its cause, a timeout told from a failure by a rerun.
3. Every real failure is a bug task the `reviewer` puts on the board with `take.sh`; that task goes to the agent that holds the surface.
4. Nothing merges while its verdict is `failing`.

## The merge into verify/all

1. On the main checkout: `git merge --no-edit <branch>`, resolve what conflicts there, run `just check`.
2. Tell the user it is on http://localhost:5175.
3. Branches are aligned with each other there, locally. The server is never stopped for it; Vite reloads and air restarts the service as the merge lands.

## The pull requests

1. They are cut only on the user's word that what is on 5175 is right.
2. Each branch gets one through the `github` skill, never as a draft, with the body of `workflow.md` 7, and the table writes its number into the task's `pr` line.
3. It is brought up to date with main and merged once its gate is clean, `workflow.md` 6 and 11, one branch after another.
4. Then `land.sh <slug>`, which refuses a branch `origin/main` does not carry.
5. `land.sh` leaves the main checkout on `main`. Check out `verify/all` again and merge `main` and every branch still out into it, so it is the new `main` with the branches still out.
