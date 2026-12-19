# Design

How quillborne looks: the visual design. A repo with no interface says `no ui` and nothing else.

## Look

1. Its own design system, `DESIGN.md` as built and `.claude/rules/components.md` and `.claude/rules/buttons.md` as the rule; the user's latest design wins over both, and the source of that design is his George Gloomie artifact and the Mar components, `~/Projects/nimtech/components-nimtech/src/components`. Source: `components.md` Look, ruling.
2. Clean, warm and minimal with a light fantasy touch, a walnut ground with candle gold for what matters, surfaces told apart by tone, five themes on tokens only. Source: `CLAUDE.md` Conventions, `web/src/app.css`.

## Layout

1. `Frame.svelte` once around the router: the top bar, the menu drawer on the start edge, the chat drawer on the end edge, the one tooltip; every page renders in `Shell` and is reached by a route of sly-svelte-location-router, its tabs, filters, sorts and views in the address and its sections by `#` hash. Source: `components.md` The frame, Good and bad.

## Rules of the eye

1. Every visual ruling lives in `.claude/rules/components.md` (Layout, Controls, Surfaces, Hover, frames and motion) and `.claude/rules/buttons.md`; this file points there and repeats none of it.
