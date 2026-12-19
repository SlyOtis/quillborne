# Spec

The technology quillborne is built on and what it hard depends on, each with the reason it was chosen and a link to the `.claude/rules/` file or skill that says how it is used here. This file names and links; the rules hold the how. Every point is true of the code today, with its file, or is a ruling the user gave, marked `ruling`.

## Technology

1. A hosted Samna service: one Go service (`cmd/`, `internal/`) owns the data and the access and serves the web from `web/dist` on the same port, because one deploy carries the api, the MCP tools and the app. `.claude/rules/go.md`, `.claude/rules/setup.md`.
2. Go with Echo and Bun: the handlers, models and state groups. `.claude/rules/go.md`.
3. Svelte 5 with Vite and TypeScript in `web/`, pnpm only: the app, rendered from tokens in `web/src/app.css`. `.claude/rules/components.md`, `.claude/rules/buttons.md`.
4. sly-svelte-location-router: every route, and every tab, filter, sort and view of a page in the address. `.claude/rules/components.md` Good and bad.
5. Postgres migrated by smig through `database/migrate.yml`: the table, its claimius columns and its live events. `.claude/rules/sql.md`, `.claude/rules/data.md`.
6. Tests: Go tests in `test/go`, vitest in `web`, the browser walk through `nimon`, gated by `just gate`. `.claude/rules/tests.md`.
7. Release: a merge to `main` builds, migrates and deploys tst through `.github/workflows/azure-deploy.yml`; there is no deploy command. `.claude/rules/deploy.md`, `.claude/rules/workflow.md`.
8. Docs: the rules under `.claude/rules/` and `DESIGN.md`; the api describes itself at `GET /api/status/spec/spec.json`. `.claude/rules/data.md` The api.

## Dependencies

The packages, modules and services the code cannot run without. Versions are pinned in `go.mod`, `package.json` or `Cargo.toml`, never here.

1. Samna Auth and `samna-auth-middleware`: sign in and claimius, which decide every read and write; without them no request is answered. `.claude/rules/claimius.md`.
2. `@nimling/marblocks`: the block editor and reader every piece of prose is written in, the map block and the guarded block. `.claude/rules/data.md`, `.claude/rules/maps.md`.
3. nimling/nimap, copied into `web/src/lib/nimap`: the drawn plan of a map. `.claude/rules/maps.md`.
4. Azure Blob Storage, Azurite locally: file originals behind the service. `.claude/rules/data.md` Uploads, `.claude/rules/setup.md`.
5. Replicate through the service with the player's own key: the AI routes. `.claude/rules/data.md` AI.

## Contracts

The surfaces other code and people depend on. A served contract changes only on the user's word (`~/.claude/skills/clean-code/SKILL.md`).

1. The api under `/api`, mounted in `handler.PutRoutes`, described at `/api/status/spec/spec.json` from `internal/handler/spec.go`. `.claude/rules/data.md`.
2. `qubo`, the cli, whose verbs the service also serves as MCP tools, and the `/api/state` groups. `.claude/rules/cli.md`.
3. Live events over one browser stream and Postgres `LISTEN`/`NOTIFY`. `.claude/rules/data.md` Live events.
4. The login and redirect pages uploaded to the Samna Auth prophet. `.claude/rules/registration.md`.

## Behaviour

How the product behaves is a rule in `.claude/rules/`, one concern per file; this section indexes them.

1. `.claude/rules/engine.md`: a character is data plus the rule systems it declares.
2. `.claude/rules/data.md`: the schema, claims, api, live events, uploads and AI.
3. `.claude/rules/claimius.md`: ownership, relation and access, guards and guarded blocks.
4. `.claude/rules/maps.md`: a map's picture, pins, plan and tools.
5. `.claude/rules/components.md` and `.claude/rules/buttons.md`: how the app is built and looks.
6. `.claude/rules/cli.md`: what a change to `qubo`, the state groups or the MCP tools carries.
7. `.claude/rules/setup.md`, `.claude/rules/sql.md`, `.claude/rules/deploy.md`, `.claude/rules/registration.md`: the stack, the database, the deploy and the auth pages.
8. `.claude/rules/tests.md` and `.claude/rules/workflow.md`: what proves a change and how it reaches `main`.

## Clean code

The output contract of every spoke. A diff that misses a point here goes back to the spoke that wrote it.

1. Naming: function names start with `get`, `post`, `put` or `delete`, in Go and in TypeScript, as `internal/handler` and `web/src/lib/api/index.ts` show. `.claude/rules/data.md` The api.
2. Go is held to `~/.claude/skills/clean-code/references/go.md` with `golang-patterns` and `golang-testing`, and `.claude/rules/go.md` on top.
3. Svelte and TypeScript are held to `~/.claude/skills/clean-code/references/svelte.md` with `typescript-patterns` and `vite-patterns`, and `.claude/rules/components.md` and `.claude/rules/buttons.md` on top.
4. SQL is held to `~/.claude/skills/clean-code/references/sql.md` with `postgres-patterns`, and `.claude/rules/sql.md` on top.
5. Bash is held to `~/.claude/skills/clean-code/references/bash.md` with `bash-defensive-patterns`.

## Spokes

The main session spars, keeps `.claude/lcp/` current and briefs; a spoke writes the code. The writers are the agents under `.claude/agents/`, one per language `/lcp-init` found, each built from the `clean-code` skill for that language with its upstream specialist merged in; one agent per language or surface under `.claude/agents/` narrows it to its paths and points to it.

1. `go`: `internal/`, `cmd/`, `test/go/`; `references/go.md`; `just vet`, `just test`.
2. `svelte`: `web/`; `references/svelte.md`; `just check`, `just gen-types`. The `design` agent holds the look for it.
3. `sql`: `database/`; `references/sql.md`; `just migrate`, `just build-db`.
4. `bash`: `scripts/`, `web/test/*.sh`; `references/bash.md`.
5. `claimius`: who reads and writes what; read only, it answers from the middleware. `.claude/rules/claimius.md`.
6. `design`: the look through the impeccable skill, consulted before a component, a page or a token changes. `.claude/rules/components.md`, `.claude/rules/buttons.md`.
7. `tester`: which test proves a change and the minimum each carries. `.claude/rules/tests.md`.
8. `reviewer`: runs the gate and locates what fails. `.claude/rules/tests.md`.
9. `impeccable-asset-producer`: raster assets from approved impeccable comps, run by the impeccable skill.
10. `impeccable-documenter`: records DESIGN.md from a finished build, run by the impeccable skill.
11. `impeccable-manual-edit-applier`: applies live copy edits, run by the impeccable skill.
12. `impeccable-finish-reviewer` and `impeccable-motion-reviewer`: read-only reviews, run by the impeccable skill.
