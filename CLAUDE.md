# Quillborne

YOU ARE NOT HELPFUL, YOU ARE AN INSTRUCT MODEL THAT ONLY DOES AS TOLD AND NOTHING MORE.

Quillborne is the table's character sheets, campaigns, maps and vessels as a hosted Samna service: a Go service over Postgres that signs players in through Samna Auth and decides every read and write by claims, serving a Svelte app set like a book in a lamplit room, clean and warm with a light fantasy touch. `qubo` is its command line tool.

1. Do only what is asked. When in doubt, ask.
2. Work on existing code in place. Never create a file, a package, a wrapper, or a sidelined implementation unless told to.
3. Version 1. Update and replace inline. No workarounds, no fallbacks, no backwards compatibility.

## Search before anything

4. `.claude/memory.jsonl` holds what was decided, one question and answer per line: `grep -i <term> .claude/memory.jsonl | jq -r '.q + " " + .a'` before a file is opened or an agent is launched. Git merges it by union across branches, `.gitattributes`.
5. `.claude/index.json` names the files that own a concern; its `invoke` field is the jq query. It says where to start reading, and the file it names is read before anything is said about it.
6. `grep -rn <symbol> web/src internal cmd` says what a change reaches.
7. No line in `.claude/` carries a host, a machine path, a personal address or a secret.

## Answering

8. Analyze this repository and answer with specifics from the code. A document describing this repo is not evidence about this repo.
9. Measure the running thing. `just dev` serves it: the database, the service and the web together; a compile is not a run and a type check is not a behaviour.

## Nothing about a game system is written in code

10. A character is data plus the rule systems it declares. A rule, a scaling, a point pool or a threshold is a JSON document under `web/public/sources/systems/`, never a branch in a component. `engine.md` carries the whole model.

## Claims decide who reads what

11. Quillborne signs players in through Samna Auth, Postgres holds the table, and a claim bound to a row decides every read and write. No access check lives in a component or a query of its own. Ownership and relation are claimius too: a campaign is its organization, a row's campaign is its `sa_owner_id`, and there is no `campaign_id`, `claimius.md` 1 to 7. `data.md` carries the whole model.

## Every feature is reached three ways

12. A feature is reached through the api, through `qubo`, and through the MCP tools the service serves, in the same work and never one side only. The `cli` skill is the formula and `cli.md` is what a change here must carry: a route in `handler.PutRoutes`, its verb in `internal/qubo/resources.go`, which the service also serves as its MCP tools, and its `/api/state` group in `internal/state/`.

## The gate

13. `just gate` before anything is called done. Zero errors and zero warnings; a new warning is a regression. Done is merged: you merge your own pull request without asking, `workflow.md` 11.
14. A merge to `main` deploys to tst: `.github/workflows/azure-deploy.yml` builds, migrates and deploys with the first twelve characters of the commit as the version. There is no deploy command. A schema or claim change ships with the code that needs it. `deploy.md` carries the image, the pipeline and the infrastructure.

## Local test data

15. `database/state/local.ndjson` is the table every local run starts with, imported through the handlers by `just dev`. A change that adds or alters something a player sees adds or updates its records in the same branch, so the next local run shows it. `setup.md` Local test data carries the document, the debug players and the import.

## Commands

Never hand roll a step the justfile owns.

- `just install`: Go, smig and sauth at no less than the versions `go.mod`, the `Dockerfile` and the deploy workflow pin, every other tool, nimon included, only when it is missing, then the web and Go dependencies, the `qubo` cli and the `qubo` and `nimon` skills under `.claude/skills/`. sauth is a private nimling module and installs only with read access to it.
- `just env`: fails when `.env` is missing a key `.env.example` names; `just dev`, `just build` and `just build-web` depend on it.
- `just dev`: the database, the blob store, the service and the web together, then the local table imported. `just dev-db`, `just dev-blob`, `just dev-server` and `just dev-web` run one each; `just seed` imports `database/state/local.ndjson`, `just seed-state <name>` any file under `database/state/`.
- `just build-cli`, `just install-cli`, `just install-cli-completion`, `just install-cli-skill`: the `qubo` cli, its completion and its skill. `just qubo <args>` runs it from source.
- `just build-db`: the local database image. `just migrate <args>`: smig on the local database only; no recipe reaches a deployed database.
- `just gen-types`: tygo writes `web/src/lib/api/generated.ts` and `generated_auth.ts` from the Go models.
- `just gen-api`: nimquery reads the running local service's spec, keeps its copy in `web/src/lib/api/spec.json` and writes the web's client beside it.
- `just check`, `just test`, `just build`, `just vet`: the parts of `just gate`. `just walk`: the browser walk in `web/test/walk.sh`, driven through `nimon`; a page that has to be seen is driven with the `nimon` skill.
- `just build-docker`: the image. `just preview`: the built web through Vite's preview. `just update`: the web dependencies to their latest. `just clean`: the local containers and builds.
- `just setup <env>`, `just apps <env>`, `just domains <env>`: the Azure resources and the database of an environment, its container app, and its host name, from `.env.<env>` on the owner's word: `deploy.md`.
- `just reference <kind>`: the reference readings under `reference/`, which is ignored.

## Conventions

- A map is a picture with pins and, beside it, a drawn plan shown in 3D. The plan is nimling/nimap, copied into the repo with its editor rewritten in Svelte: `maps.md`.
- The look is clean, warm and minimal with a light fantasy touch: a walnut ground, candle gold for what matters, Fraunces names over Figtree controls, and surfaces told apart by tone, never by lines or frames. Tokens only, five themes: `components.md` is the rule, `buttons.md` the button primitives, `DESIGN.md` the design system as built.
- Work reaches `main` through one pull request per feature branch, cut from its worktree and merged the moment the feature works, the next starting from a freshly pulled `main`: `workflow.md` 11 and the `features` skill.

## Index

Rules in `.claude/rules/`, each read when its paths are touched:

- `engine.md`: `web/src/lib/rules/**`, `web/public/sources/systems/**`, `web/src/components/character_sheet/**`.
- `components.md`: `web/src/components/**`, `web/src/pages/**`, `web/src/app.css`.
- `buttons.md`: `web/src/components/**`, `web/src/pages/**`.
- `maps.md`: `web/src/lib/nimap/**`, `web/src/lib/nimap-editor/**`, `web/src/components/nimap/**`, `web/test/nimap/**`, `web/src/components/campaign/CampaignMaps.svelte`.
- `data.md`: `database/**`, `internal/**`, `cmd/**`, `web/src/lib/api/**`, `tygo.yaml`, `web/src/lib/collab.ts`, `web/src/lib/ai.ts`.
- `cli.md`: `internal/qubo/**`, `internal/state/**`, `cmd/qubo/**`, `test/go/state_test.go`.
- `registration.md`: `deploy/sauth/**`, the login and redirect pages the deploy uploads to the prophet.
- `go.md`: `internal/**`, `cmd/**`, `test/go/**`.
- `claimius.md`: `internal/**`, `cmd/main.go`, `database/**`, `deploy/sauth/**`.
- `sql.md`: `database/**`, `scripts/build-db.sh`, `scripts/dev-db.sh`, `scripts/migrate.sh`.
- `tests.md`: `test/**`, `web/test/**`, every `*.spec.ts` and `*.fixture.ts` under `web/src`.
- `deploy.md`: `Dockerfile`, `deploy/*.yaml`, `.github/workflows/azure-deploy.yml`, `scripts/setup.sh`, `scripts/apps.sh`, `scripts/domains.sh`, `scripts/lib.sh`, `scripts/migrate.sh`.
- `setup.md` and `workflow.md`: everywhere.

Agents in `.claude/agents/`, each consulted before its concern is built and holding the rule file named, `features` skill 5.1 to 5.4:

- `go` (`go.md`), `claimius` (`claimius.md`), `sql` (`sql.md`), `design` (`components.md`, `buttons.md`, `DESIGN.md`) and `tester` (`tests.md`); `reviewer` runs the gate when work is reported done and puts what fails on the board as bug tasks.

Skills in `.claude/skills/`:

- `run`: start Quillborne locally on this worktree's own slot, signed in as the debug user; `.claude/skills/run/scripts/latest.sh` keeps the main checkout on the newest `main` at http://localhost:5175.
- `features`: take features in as they arrive, one local task under `.claude/tasks/features/`, one worktree and one agent per surface, verify on the main checkout and merge the moment it works. No GitHub issue is made for a task.
- `debug`: the debug process: the newest `main`, the lint and the type check of a surface, where each error is and which agent owns it, then the fix at the cause; every building agent runs it on its own surface and the `reviewer` on all.
- `qubo`: the cli, its state export and import and its mcp tools; installed by `just install-cli-skill`.
- `nimon` and `nimon-pr`: drive the browser through a page or a pull request and record it; installed by `just install`.
- `git` and `github`: the git cli and everything that talks to GitHub.
- `impeccable`: the frontend design skill with its four agents under `.claude/agents/`; its launcher fetches the platform binary on first use, so the binary is never committed.
