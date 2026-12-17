# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

One table: the DM and a handful of friends. Each player signs in to the hosted service through Samna Auth, on a laptop at the table and between sessions, sometimes on a phone. The DM runs campaigns, encounters and the lore; players build, level and play their characters.

## Product Purpose

Quillborne is the table's character sheet and campaign book. A player builds a character from rule systems declared as JSON, plays it from the sheet (rolls, hit points, spells, rests, inventory), and the table shares a campaign: its roll log and chat, maps, lore, NPCs, ships, encounters and music. Everyone seated at a campaign is its party. Success is that nobody at the table reaches for paper or another app during a session.

## Positioning

Hosted and table-owned. One Go service over Postgres signs players in through Samna Auth and decides every read and write by claims, keeps file originals in blob storage, and passes AI calls on to Replicate with the calling player's own key. Game rules are data, never code, so a new system or homebrew is a JSON document.

## Operating Context

Used live during play, where a roll, a hit point change or a spell slot must be one click and readable at a glance across a dense sheet, and between sessions for character creation, level up, lore writing and campaign prep. Dice are thrown in 3D and land in a shared roll log. Screens range from phones to wide desktop monitors.

## Capabilities and Constraints

- Svelte 5 and TypeScript over a Go service, Postgres migrated by smig, Samna Auth claims, vitest and go test, pnpm only.
- Rules engine under `web/src/lib/rules/` resolves the character from systems in `web/public/sources/systems/`.
- Layouts are relative only: fr, %, flex ratios, clamp(); no absolute pixel sizes.

## Brand Commitments

The visual world is a book in a lamplit room, applied everywhere including sign-in and dialogs: clean, warm and minimal, a forest night ground, candle gold for what matters, Cinzel small-caps names and figures over Inter controls, Source Serif 4 for long reading, surfaces told apart by tone, and a light fantasy touch of small marks borrowed from old maps and manuscripts. The sheet's dense data stays readable first; the touch sits beside it, never over it.

## Evidence on Hand

- Catalogue emblems as SVG under `web/public/sources/art/`.
- Local test data in `database/state/local.ndjson`: the players Testy and Pip, characters such as Brann Coalbeard, Seraphine Vale and Wren Ashdown, and the campaigns The Ember Road, The Sunken Bell and Age of Threads.
- The fantasy touches are SVG tokens and shared classes in `web/src/app.css`; no raster art for them exists in the repo, and none is to be fabricated as a claim.

## Product Principles

1. Play first: during a session every common action is one step from the sheet.
2. Rules are data: nothing about a game system is written into a component.
3. The table owns its data: a claim bound to each row decides who reads and writes it, and a hidden roll or page reaches only those it is for.
4. Readable before ornate: the fantasy touch is light and never competes with the data.
