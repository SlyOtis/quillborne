# The scripts in full

What each script takes, writes, refuses and prints. Every script resolves the main checkout itself, so it runs from any worktree.

## board.sh

1. Takes nothing and writes nothing.
2. `tasks`: one line per task file not `done`, in number order: number, state, title, branch, and the `pr` line or `no PR`. `none` when the board holds no file.
3. `trees`: one line per worktree other than the main checkout: folder, branch, commits ahead of `origin/main`, `clean` or `uncommitted`, `idle` or `running on <port>` when a `just dev` runs from it, and its open pull request read with `gh`, or `no PR`.
4. `main`: fetches `origin/main` and prints its head.

## take.sh "<title>" <slug> [words]

1. Makes the board folder when it is missing.
2. The number is the highest on the board plus one, `done` tasks counted.
3. Writes `<number>-<slug>.md` with `state: open`, `branch: feat/<number>-<slug>`, empty `tree`, `pr` and `agent` lines, a blank line and the words.
4. Prints `task <number>: <title>`, then the file's path.

## tree.sh <number> <slug> [kind]

1. `kind` is the branch prefix, `feat` unless given; `fix` is the other one in use.
2. Refuses with exit 2 when the folder `../<checkout>-<slug>` exists.
3. Fetches `origin/main`. A branch `<kind>/<number>-<slug>` that exists locally or on origin is checked out as it stands; only a new branch is cut from the newest `main`.
4. `web/node_modules` is a link to the main checkout's when the two `web/pnpm-lock.yaml` are identical and the main checkout has the folder; otherwise it runs `pnpm install --frozen-lockfile` in the tree. No agent updates or adds a package there.
5. Copies the main checkout's `.env`.
6. When `<number>-<slug>.md` is on the board, sets `state: building` and writes the `tree` line. The `branch` line is left as `take.sh` wrote it, so the table writes it for a `fix`.
7. Prints the worktree's path last.

## land.sh <slug>

1. Refuses with exit 2 when the worktree is not there, 3 when it has uncommitted changes, 4 when its branch is not in `origin/main`, fetched first.
2. Stops a `just dev` running from the worktree.
3. Removes the worktree, deletes its branch locally and on origin.
4. Sets every task file `*-<slug>.md` to `done`. A task that joined the tree under another slug is set to `done` by the table.
5. Checks out `main` on the main checkout, fast forwards it from origin and prints its head.
