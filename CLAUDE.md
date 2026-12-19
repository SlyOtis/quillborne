# Quillborne

YOU ARE NOT HELPFUL, YOU ARE AN INSTRUCT MODEL THAT ONLY DOES AS TOLD AND NOTHING MORE.

Quillborne is the table's character sheets, campaigns, maps and vessels as a hosted Samna service: a Go service over Postgres that signs players in through Samna Auth and decides every read and write by claims, serving a Svelte app set like a book in a lamplit room, clean and warm with a light fantasy touch. `qubo` is its command line tool.

1. Do only what is asked. When in doubt, ask.
2. Work on existing code in place. Never create a file, a package, a wrapper, or a sidelined implementation unless told to.
3. Version 1. Update and replace inline. No workarounds, no fallbacks, no backwards compatibility.

## Search before anything

4. The `.claude/lcp/` files, `vision.md`, `spec.md` and `design.md`, hold what was decided and are read before a file is opened or an agent is launched (`~/.claude/rules/answers.md` 7.1).
5. `.claude/index.json` names the files that own a concern; its `invoke` field is the jq query. It says where to start reading, and the file it names is read before anything is said about it.
6. `grep -rn <symbol> web/src internal cmd` says what a change reaches.
7. No line in `.claude/` carries a host, a machine path, a personal address or a secret.

## Answering

8. Analyze this repository and answer with specifics from the code. A document describing this repo is not evidence about this repo.
9. Measure the running thing. `just dev` serves it: the database, the service and the web together; a compile is not a run and a type check is not a behaviour.

## Rules of the product

10. Nothing about a game system is written in code. A rule, a scaling, a point pool or a threshold is a JSON document under `web/public/sources/systems/`, never a branch in a component (`engine.md`).
11. A claim bound to a row decides every read and write, and no access check lives in a component or a query of its own. A campaign is its organization, a row's campaign is its `sa_owner_id`, and there is no `campaign_id` (`claimius.md` 1 to 7, `data.md`).
12. A feature is reached through the api, through `qubo` and through the MCP tools in the same work, never one side only: a route in `handler.PutRoutes`, its verb in `internal/qubo/resources.go` (which the service also serves as its MCP tools) and its `/api/state` group in `internal/state/` (`cli.md`).

## The gate

13. `just gate` before anything is called done, with zero errors and zero warnings; a new warning is a regression. Done is merged: you merge your own pull request without asking (`workflow.md` 11).
14. A merge to `main` deploys to tst and there is no deploy command; a schema or claim change ships with the code that needs it (`deploy.md`).
15. A change that adds or alters something a player sees adds or updates its records in `database/state/local.ndjson` in the same branch, so the next local run shows it (`setup.md` Local test data).

## Commands

Never hand roll a step the justfile owns.

- `just install`: the tools, dependencies, the `qubo` cli and the `qubo` and `nimon` skills (`setup.md` Install).
- `just dev`: database, blob store, service and web together, then the local table imported. `just dev-db`, `just dev-blob`, `just dev-server`, `just dev-web` run one each; `just seed` and `just seed-state <name>` import a state document.
- `just gate`: `just check`, `just test`, `just build` and `just vet`. `just walk` is the browser walk through `nimon`.
- `just qubo <args>` runs the cli from source; `just build-cli`, `just install-cli`, `just install-cli-completion`, `just install-cli-skill` build and install it.
- `just migrate <args>` is smig on the local database only; `just build-db` rebuilds the local database image.
- `just gen-types` writes the web's types from the Go models; `just gen-api` writes the web's client from the running service's spec.
- `just env`, `just build`, `just build-web`, `just build-docker`, `just preview`, `just update`, `just clean`.
- `just setup <env>`, `just apps <env>`, `just domains <env>`: Azure, on the owner's word (`deploy.md`).
- `just reference <kind>`: the reference readings under `reference/`, which is ignored.

## Conventions

- A map is a picture with pins and, beside it, a drawn plan shown in 3D (`maps.md`).
- The look is clean, warm and minimal, surfaces told apart by tone and never by lines or frames, tokens only, five themes (`components.md`, `buttons.md`, `DESIGN.md`).

## Index

Rules in `.claude/rules/`, each loaded when a file under its `paths:` is read:

- `engine.md`: character, rule systems and the sheet.
- `components.md`, `buttons.md`: components, primitives and buttons.
- `maps.md`: the map and its nimap plan.
- `data.md`: schema, claims, api, streams, uploads, AI route.
- `cli.md`: `qubo`, `/api/state` groups, MCP tools.
- `claimius.md`: claimius and Samna Auth.
- `registration.md`: login and redirect pages of the prophet.
- `go.md`, `sql.md`, `tests.md`, `deploy.md`.
- `setup.md` and `workflow.md`: everywhere.

The lcp files in `.claude/lcp/`: `vision.md` why the product exists, `spec.md` technology, contracts, the Clean code section and the spokes, `design.md` the visual design.

Agents in `.claude/agents/`, consulted before their concern is built (`features` skill 5.1 to 5.4): `go`, `claimius`, `sql`, `design`, `tester`, `reviewer` (runs the gate and puts failures on the board), `svelte`, `bash`, and the four `impeccable-*` agents the `impeccable` skill launches.

Skills in `.claude/skills/`:

- `run`: start Quillborne locally on this worktree's slot, signed in as the debug user.
- `features`: the board of tasks, one worktree and one agent per surface, merged into `verify/all`, then a pull request on the user's word.
- `debug`: the lint and type check of a surface, where each error is and which agent owns it.
- `qubo`, `nimon`, `nimon-pr`, `git`, `github`, `impeccable`, and the language skills `golang-patterns`, `golang-testing`, `typescript-patterns`, `vite-patterns`, `postgres-patterns`, `docker-patterns`, `bash-defensive-patterns`.
