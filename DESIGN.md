---
name: Quillborne
description: The table's character sheet and campaign book, a clean and calm app set like a book in a lamplit room, with a light fantasy touch.
colors:
  ground-deep: "#120e0b"
  ground: "#18130f"
  ground-raised: "#211a15"
  ground-lift: "#2c231c"
  ground-veil: "color-mix(in srgb, var(--ink) 5%, transparent)"
  stone: "#3a2f26"
  stone-light: "#6e5f51"
  stone-dark: "#1d1712"
  metal: "#dba65e"
  metal-bright: "#f2d5a4"
  metal-dim: "#7d5e36"
  metal-wash: "color-mix(in srgb, var(--metal) 13%, transparent)"
  verdigris: "#8db59f"
  verdigris-dim: "#2f4a3d"
  ember: "#e5824a"
  ember-core: "#f7cfae"
  ember-glow: "color-mix(in srgb, var(--ember) 28%, transparent)"
  ink: "#f0e7da"
  ink-dim: "#c2b5a3"
  ink-faint: "#94877a"
  ink-on: "#1a130d"
  state-good: "#8fc27c"
  state-warn: "#e5b452"
  state-bad: "#e3705a"
  rarity-common: "#c9bcab"
  rarity-uncommon: "#8fc27c"
  rarity-rare: "#7fa8d8"
  rarity-very-rare: "#b48ad6"
  rarity-legendary: "#e5a352"
  rarity-artifact: "#e07f62"
typography:
  display:
    fontFamily: "Fraunces, Iowan Old Style, Georgia, serif"
    fontSize: "clamp(1.7143em, 1.1429em + 1.6vw, 2.4286em)"
    fontWeight: 600
    letterSpacing: "-0.015em"
    fontVariation: "'SOFT' 60, 'WONK' 0"
  headline:
    fontFamily: "Fraunces, Iowan Old Style, Georgia, serif"
    fontSize: "1.2857em"
    fontWeight: 600
    letterSpacing: "-0.015em"
    fontVariation: "'SOFT' 60, 'WONK' 0"
  figure:
    fontFamily: "Fraunces, Iowan Old Style, Georgia, serif"
    fontSize: "clamp(1.8571em, 1.3714em + 1vw, 2.2857em)"
    fontWeight: 600
    lineHeight: 1
    fontFeature: "tnum, lnum"
  body:
    fontFamily: "Figtree, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "1em"
    fontWeight: 400
    lineHeight: 1.5
  prose:
    fontFamily: "Literata, Iowan Old Style, Georgia, serif"
    fontSize: "1em"
    fontWeight: 400
    lineHeight: 1.6
  label:
    fontFamily: "Figtree, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "0.8571em"
    fontWeight: 600
    letterSpacing: "0.08em"
  mono:
    fontFamily: "IBM Plex Mono, SFMono-Regular, Menlo, monospace"
rounded:
  sm: "0.5rem"
  md: "0.75rem"
  lg: "1rem"
  xl: "1.5rem"
  pill: "9999px"
spacing:
  "0": "2px"
  "1": "4px"
  "2": "8px"
  "3": "12px"
  "4": "16px"
  "5": "24px"
  "6": "32px"
  "7": "48px"
  "8": "72px"
components:
  button-primary:
    backgroundColor: "{colors.metal}"
    textColor: "{colors.ink-on}"
    rounded: "{rounded.pill}"
    height: "2.25rem"
    padding: "0 16px"
  button-secondary:
    backgroundColor: "{colors.ground-veil}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    height: "2.25rem"
    padding: "0 16px"
  button-ghost:
    textColor: "{colors.ink-dim}"
    rounded: "{rounded.pill}"
    height: "2.25rem"
    padding: "0 16px"
  button-danger:
    backgroundColor: "color-mix(in srgb, var(--state-bad) 16%, transparent)"
    textColor: "{colors.state-bad}"
    rounded: "{rounded.pill}"
    height: "2.25rem"
    padding: "0 16px"
  button-plain:
    textColor: "{colors.metal}"
    padding: "0"
  iconbtn:
    textColor: "{colors.metal}"
    rounded: "{rounded.pill}"
    size: "2.25rem"
    padding: "8px"
  iconbtn-hover:
    backgroundColor: "{colors.ground-veil}"
  sigil:
    backgroundColor: "{colors.ground-veil}"
    textColor: "{colors.metal}"
    rounded: "{rounded.pill}"
    size: "3rem"
  field-input:
    backgroundColor: "{colors.ground-veil}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
  chip:
    backgroundColor: "{colors.ground-veil}"
    textColor: "{colors.ink-dim}"
    rounded: "{rounded.pill}"
  chip-on:
    backgroundColor: "{colors.metal-wash}"
    textColor: "{colors.metal-bright}"
  pill-tabs:
    backgroundColor: "transparent"
    textColor: "{colors.ink-faint}"
    rounded: "{rounded.sm}"
  pill-tabs-on:
    backgroundColor: "{colors.metal-wash}"
    textColor: "{colors.metal-bright}"
    rounded: "{rounded.sm}"
  page-tab-on:
    backgroundColor: "{colors.metal-wash}"
    textColor: "{colors.metal-bright}"
  card:
    backgroundColor: "{colors.ground-raised}"
    rounded: "{rounded.lg}"
  stat:
    backgroundColor: "{colors.ground-veil}"
    rounded: "{rounded.lg}"
  tooltip:
    backgroundColor: "{colors.ground-lift}"
    textColor: "{colors.ink}"
    rounded: "{rounded.sm}"
    padding: "4px 8px"
  dialog:
    backgroundColor: "{colors.ground-raised}"
    rounded: "{rounded.xl}"
  drawer:
    backgroundColor: "{colors.ground-raised}"
    width: "300px"
  drawer-chat:
    backgroundColor: "{colors.ground-raised}"
    width: "400px"
---

# Design System: Quillborne

## Overview

**Creative North Star: "A Book in a Lamplit Room"**

Quillborne is a modern, clean, minimal app for a table of players, warm and calm and easy to read. The ground is a forest night green, the accent is candle gold, ember marks life and danger, and sage marks the world. Surfaces are told apart by tone and space; the frames, rails and grain The Fantasy Touches names are the only marks on them.

The fantasy is a light touch: the type (Fraunces for names, headings and figures, and its soft italic `.dnd-flourish` for one word that matters, such as the player's name), the warm palette with gold kept for what matters, and the small marks borrowed from old maps and manuscripts that The Fantasy Touches lists, and nothing else. One accent per view.

The character sheet is dense and stays readable at a glance: Figtree for every control and label, large Fraunces figures for the numbers that matter, and generous, consistent spacing between surfaces.

## Colors

The hearth theme is the default and lives in `:root` in `web/src/app.css`; every other theme re-declares the same tokens.

### Primary
- **Candle gold** `--metal`: the primary action, a link, the selected thing and the focus ring. `--metal-bright` is gold text on dark and the hover of gold, `--metal-dim` a quiet gold, `--metal-wash` a translucent gold fill for selected or highlighted rows, tabs and chips.

### Secondary
- **Ember** `--ember`, `--ember-core`, `--ember-glow` (a translucent ember fill): the character's own, hit points, soft danger.

### Tertiary
- **Sage** `--verdigris`, `--verdigris-dim`: the world's tone.

### Neutral
- **Ground**, darkest to lightest: `--ground-deep`, `--ground` (the page), `--ground-raised` (a card, a panel, a drawer, a dialog), `--ground-lift` (a raised control, a nested surface, a hover on raised). `--ground-veil` is a translucent ink wash for wells, inputs and hovers.
- **Stone** `--stone`, `--stone-light`, `--stone-dark`: tracks, dividers and disabled fills.
- **Ink** `--ink` (body text), `--ink-dim` (secondary), `--ink-faint` (labels, hints), `--ink-on` (text on a gold fill).
- **States** `--state-good`, `--state-warn`, `--state-bad`, and the `--rarity-*` inks.
- **Shade** `--shade-soft`, `--shade`, `--shade-hard`, the only `rgba` values, feeding `--shadow-sm`, `--shadow-md`, `--shadow-lg` and the dialog backdrop.

### Named Rules
**The One Accent Rule.** Gold marks what matters on a view: its primary action, its selection, its focus. A view carries one accent; everything else is ink on ground.

**The Tokens Only Rule.** No literal colour in a component. A new colour is a token in `:root` and in every `[data-theme]` block.

## Typography

**Display and figures:** Fraunces, with `font-variation-settings: var(--font-display-axes)`, `'SOFT' 60, 'WONK' 0`, which rounds its serifs a little and keeps its letterforms calm.
**Body and UI:** Figtree, for every control, label, button and line of interface text. A tab is the one control in the display face: small caps, tracked.
**Prose:** Literata, for long reading text only: lore pages, descriptions, the block reader.
**Mono:** IBM Plex Mono.

The fonts load from Google Fonts in `web/index.html`.

### Hierarchy
- **Hero** (`.dnd-heading-hero`, a page head): Fraunces 600 at `--text-3xl`, line height 1.05.
- **Heading** (`h1` to `h6`, `.dnd-heading`, a dialog title): Fraunces 600 at `--text-xl`, `--tracking-tight`, sentence case.
- **Section title:** Fraunces 600 at 1.25em of the text it sits in, in `--ink`, so 17.5px in a 14px host; a Section inside another Section's body a step down, at 1em, its diamond shrinking with it.
- **Figure** (`.dnd-value`, a stat, hit points, armour class, a level): `--font-figures` 600 at `--text-2xl`, `tabular-nums lining-nums`.
- **Body:** Figtree 400 at 0.875rem (14px) on `body`, line height 1.5; the root keeps 16px so a rem stays 16px and the `data-text` preference scales it.
- **Label** (`.dnd-label`): Figtree 600 at `--text-xs`, uppercase, `--tracking-caps`, `--ink-faint`. Used sparingly.

`body` and the control roots are the only text sizes set in rem, both at 0.875rem: `.dnd-button`, `.dnd-chip`, `.dnd-pilltabs`, `.dnd-pagetab`, `.dnd-togglegroup`, `.dnd-field`, `.dnd-dropdown`, `.dnd-searchinput`, `.dnd-accessinput`, `.dnd-picker`, `.dnd-stops` and `.dnd-menu-panel`, so a control keeps one size wherever it sits and its parts take their tokens against 14px; an icon button stays em of its line. Every other text size is em of the place it sits in. The tokens are ratios of the 14px body and land on the artifact's sizes in a 14px host: `--text-xs` 0.8571em (12px), `--text-sm` 0.9286em (13px), `--text-md` 1em (14px), `--text-lg` 1.1429em (16px), `--text-xl` 1.2857em (18px), and `--text-2xl` (26 to 32px) and `--text-3xl` (24 to 34px) as em clamps. A block that sizes its text sets it on the part that holds the text, never on a wrapper whose children set their own, so sizes do not compound; a wrapper's own font-size scales all it holds; tracking is `--tracking-caps` 0.08em, `--tracking-wide` 0.01em and `--tracking-tight` -0.015em.

### Named Rules
**The Sentence Case Rule.** Headings, buttons and dialog titles are sentence case. The small label is uppercase in Figtree, and a tab is uppercase in the display face.

**The Figures Rule.** A number that matters is set in `--font-figures` with tabular lining numerals.

## Layout

Spacing is `--space-0` to `--space-8` (2px to 72px). Inside a card `--space-3` or `--space-4`, a `Panel` `--space-4`; a page's parts sit `--space-4` apart under a `--space-3` to `--space-4` top inset. Cards in a grid sit `--space-3` apart on the one card grid `.dnd-cards` (`repeat(auto-fill, minmax(--cards-min, 1fr))`, `--cards-row` by default, `.dnd-cards-tiles` for tiles and `.dnd-cards-wide` for wide sheet cards), whose cards grow from their minimum so a full row always meets both edges. A layout is relative: flexbox or grid, `fr`, percentages and `clamp()`; the only measured pixel size is `--border-hair`.

The app frame is a grid: the bar on top, the menu drawer on the start edge, the page in the middle and the chat drawer on the end edge. The page holds to `--size-page-max`, reading text to `--size-read-max`.

A character sheet lays itself out one of two ways, the reader's `sheet_layout` preference, under one head both share: the crown with the portrait, the name and level, the kin and campaign and the rests, and beside it the hit points. **Character sheet** is the paper sheet below it: the abilities with proficiency and speed, then a grid the reader can lay out from the sheet's tools (saves, skills, initiative, armor and defences on one row of one height, rules), with Actions, Spells, Features, Items and Story in one tabbed panel; Items holds the gear figure, the equipped gear and every other item. **Tabs** shows the same parts one at a time behind the page tabs in the band. Both render the same part components. Switching a tab writes it to the address as a named query parameter and swaps the part in place, so nothing reloads and the scroll holds; a sheet with no tab in its address opens on its overview. The band's toggle and the Preferences on `/main/user` switch the layout; on a phone the toggle moves into the sheet's tools.

### The Fantasy Touches
Small marks borrowed from old maps and manuscripts, never a skin over everything. Each is a token or a shared class in `app.css`, so a page opts in by name. These sixteen are the whole of it.

- **The contour map** (`.dnd-map`, `--map-contours`): a cartographer's contours drawn faintly in gold behind the sheet's crown, fading out behind the words, and inside a card's picture tile and the featured campaign's picture, and behind the initial of any campaign without a banner, its card, its page and the hearth's feature, through the `map` of `Portrait` and `Card`.
- **The lamp light**: a soft gold or ember radial at one corner of the sheet's crown, the hit points card, a card's medallion and a portrait's ground, and a faint gold glow at the top of the backdrop.
- **The arch** (`--mask-arch`): the cut of a portrait and of a card's picture tile, and the ground the equipment figure stands in, a flat silhouette in `--stone` on `--ground-deep`.
- **The setting** (`.dnd-frame-setting`, `--frame-setting`): a chamfered double rule with a small diamond at the middle of each edge, worn by the equipment slots beside the figure only, quiet at rest and gold on hover and when chosen.
- **The corner flourish** (`.dnd-frame`, `--frame-tl` to `--frame-bl`): a leaf-vine corner on the sheet's crown, the hit points, the sheet's blocks and stat tiles; `.dnd-frame-sm` gives small leaf corners on ability tiles and roll entries, and `.dnd-frame-bracket` brackets on attack cards and uses. Every corner sits on its surface's own edge, never inset.
- **The leaf edge** (`--frame-leaf-tl` to `--frame-leaf-bl`): every card carries a solid leaf in each corner joined by a hairline, in its tone, always drawn on its own edge; a chosen card inks it in full.
- **The seal** (`--frame-seal-tl` to `--frame-seal-bl`): every dialog's edge, a double rule that turns each corner around a diamond holding a diamond, its inner rule ending in a small diamond and a dot, the corners joined by a hairline, in `--metal` at 55 percent; with the flourishes off the dialog keeps a plain hairline.
- **The diamond rule** (`--mark-diamond`): a section title's run, the prose divider and `.dnd-rule` end in a small diamond on a fading gold hairline.
- **The graticule**: the backdrop carries a faint map grid in gold.
- **The scale meter**: a meter's track is cut into tenths like a map's scale bar, and its fill is lit from above.
- **The rubricated name and initial**: the first letter of a sheet's name turns gold with the display face's swash axes, and the first paragraph of a lore page opens on an ember drop cap.
- **The neatline**: a plain pressable stat carries a faint gold line on its edge; a framed stat carries the corner flourish, or is cut as a shield inside a gold line (`--shape-shield`).
- **The vine rail** (`.dnd-rail`, `--mark-vine`): under the sheet's page tabs and over the chat composer.
- **The parchment grain** (`.dnd-grain`, `--mark-grain`): on the chat composer.
- **The fading rule** (`--rule-fade`): every row divider fades at both ends.
- **The attuned mark**: an item the character is attuned to carries the link glyph, and the word Attuned where a line has room, wherever the sheet lists it; nothing glows, not the name, the row or the card.

### Named Rules
**The Tone Not Lines Rule.** Surfaces separate by tone and space. A card or panel is `--ground-raised` at `--radius-lg` with no border and no shadow, a card's leaf edge aside; a surface nested in it steps one tone, to `--ground-lift` or `--ground-veil`. The one line is a hairline divider that fades at both ends (`--rule-fade`) where rows need one, in a table or a list, and under the hearth's and a campaign's hero, which carries no surface and no marks.

## Elevation & Depth

The page is flat. Depth is tone: `--ground` under `--ground-raised` under `--ground-lift`.

### Shadow Vocabulary
- `--shadow-sm`: a hairline lift, rarely used.
- `--shadow-md`: the tooltip.
- `--shadow-lg`: dialogs, menus, dropdowns, popovers, toasts.

### Named Rules
**The Floating Rule.** A shadow is only for something that floats above the page. A card, a panel, a drawer and a control cast none.

**The Nothing Glows Rule.** No text shadow, no studs and no rivets. The one glow follows a shape: the crest glows along its shield when it is hovered or home is the page, and a glyph control glows along its glyph on hover and when chosen. The one texture is the parchment grain; the clip-path frames are the shield stat and the bar's banner chips. A gradient on a surface is the lamp light, the graticule or the lit fill of the scale meter, and a gold line is the corner flourish, the seal, the diamond rule, the neatline, the shield's line or the vine rail; The Fantasy Touches names where each sits, and none is drawn anywhere else. An element whose only job was a frame, a rim, a sheen or a finial does not exist.

## Shapes

The radius scale is `--radius-sm` 0.5rem, `--radius-md` 0.75rem, `--radius-lg` 1rem, `--radius-xl` 1.5rem and `--radius-pill`. Cards, panels and stats take `lg`; inputs, wells and dialogs `md`; the drawers' inner top corners `xl`; buttons, chips and glyph controls are pills, a button with an image `md`, a tab `sm`. Portraits are cut by `--mask-arch` or `--mask-shield`, or are round or square.

## Components

### Buttons
A button carries a word. A pill, Figtree 600 at `--text-sm`, sentence case; sizes sm 1.75rem, md 2rem, lg 2.5rem high, its hit area held at 2.25rem by a transparent `::before`. An `image` draws a round picture before the word with no ground behind it, at `--radius-md`, with a tight start inset and gap.
- **Primary:** a `--metal` fill with `--ink-on` text.
- **Secondary:** a `--ground-veil` fill with `--ink` text.
- **Ghost:** no fill, `--ink-dim` text that takes a veil and `--ink` on hover.
- **Danger:** a 16 percent `--state-bad` fill with `--state-bad` text.
- **Plain:** the words alone in `--metal`, no fill and no padding.
- **States:** hover steps the fill one tone; press scales to 0.98; focus is `--focus-ring`; loading shows a spinner in place of the label.

### Icon Buttons and Sigils
- **Icon button:** a glyph and nothing around it, 2.25rem square, in `--metal` or the tone it is given (`ember`, `verdigris`, `bane`, `ink`). Hover and chosen tint the glyph and glow along it, with no veil behind; a count sits in the lower right on a gold pill.
- **Sigil:** a round button with a `--ground-veil` fill and a glyph in its tone (`metal`, `ember`, `verdigris`, `arcane`, `bane`), 2.25rem, 3rem or 4rem across. Hover and active tint the glyph and glow along it; a charge count sits on its lower right. It holds the bar's handles, which draw no fill.
- **Framed button:** `FrameBtn` is a `Sigil` by another name, for a glyph control that is a landmark of its surface.

### Chips
A pill on `--ground-veil` with the word in Figtree and an optional leading glyph. Hover steps the fill; on is `--metal-wash` with `--metal-bright` text; still cannot be pressed; a rarity chip takes the rarity ink.

The compact form of a tag is its mark: a tiny glyph in a tone, one per tag, read from the one table in `web/src/lib/tags.ts` (the rule system's weapon properties draw as weapons), and the app's tooltip lists every tag of the row.

### Cards / Containers
- **Panel** (`.dnd-panel`): `--ground-raised`, `--radius-lg`, no border. **Inset** (`.dnd-inset`): `--ground-veil` at `--radius-md`.
- **Card:** a pressable `--ground-raised` plate at `--radius-lg` in the layouts row, tile, face and banner, with a `--ground-lift` medallion or the title's first letter; a banner (a campaign's card) lays its picture, or the contour map with the initial at its top end, under the whole 16:9 card beneath the scrim, with the words over its foot and the people seated and the role chip at its bottom left, and the leaf edge on its own edge. Hover lays a 6 percent ink step over it; heavy and on lay `--metal-wash` over it, and on inks the edge in full.
- **Row:** a pressable line that takes a veil on hover and `--metal-wash` when current.
- **Fold:** a titled row that opens and closes its body, over a hairline when it sits in a list.
- **Tree:** rows a step of indent apart per level, a hair of gap between them; an open group, its row and its children, sits on `--ground-veil` at `--radius-sm`, each nested open group inset a little inside the one around it, so the tone deepens per level.
- **Setting** (`.dnd-setting`): a settings row as one grid, the title (`.dnd-setting-title`) in `--ink` at `--text-sm` over its hint (`.dnd-setting-hint`) in `--ink-faint` at `--text-xs`, and the control (`.dnd-setting-control`) at the end of the title's line. A hint that follows the choice stacks every choice's words in its one cell with all but the chosen hidden, so it keeps the height of the longest and switching moves neither the title nor the control.

### Section
A titled divide inside a page: the name in Fraunces at 1.25em of the text it sits in, 1em with a smaller diamond when it sits inside another Section, a note beside it in `--ink-faint`, a fold button and actions at the tail, and no rule under it. Folded, the body shows its first row in full and fades out under it, with Show all below.

### What is new
The changelog shipped in `web/public/changelog.json`, read through the block reader at `/main/changelog`, newest first. The hearth's welcome links to it and the menu's Lore section ends on it.

### Inputs / Fields
A `--ground-veil` fill at `--radius-md`, no border; focus deepens the fill by a light ink tone, never a ring, a border or a frame. The label is Figtree above the control or beside it when there is room; a help line or an error sits under it, and a small round mark takes `--state-good` or `--state-bad`.

### Tabs
Pill tabs and page tabs are one look: no track, the word in display-face caps at `--text-xs` in `--ink-faint` with its glyph, a `--ground-veil` hover at `--radius-sm`, and the chosen tab a simple rounded ground, `--metal-wash` at `--radius-sm`, with `--metal-bright` ink; no underline, no corner marks. Page tabs run along the bottom of a page head.

### Dropdown, Menu and Toggle Group
A dropdown is quiet text with a chevron that takes a veil on hover, and opens a `--ground-raised` list under `--shadow-lg`. A menu is the same floating surface. A toggle group is drawn as Mar draws it: its actions on one `--ground-veil` surface with a hairline, slipped under the toggles by one radius, and the toggles in a box of their own on `--ground-lift` with an inset top light, the chosen toggle on `--metal-wash` with `--metal-bright` ink; it shares `--radius-md` with the search, never stretches with its row, and keeps one size wherever it sits.

### Navigation
The bar is `--ground`, no ledge and no rule. From the start edge: the menu sigil, the crest, which goes home, and the back and forward sigils; the page's own nav; the open campaign's members; the character and campaign chips, linked banners on `--ground-raised` whose `--chip-tail` points into the next with the round face half outside the plate; the search sigil; the chat sigil.

### Drawers
The menu and chat drawers are `Sidebar`s: raised `--ground-raised` panels with an `--radius-xl` inner top corner, set apart from the page by tone alone. They slide in over 250ms and lay their content out at the full run width whatever they are squeezed to.

Every detail, an item, a term, a vital and its sum, opens through `Drawer`: a panel that slides in from the end edge and back out by `transform`, or a dialog over the page, by the reader's `detail_view` preference; the content and its head are the same in both. A vital's sum is a `Tally`, an equation on a line under a figure or a row per part with its glyph and the total under the diamond rule.

### Page Head
The band that opens a page: the hero heading with a count, the actions at the end, then crumbs, the search, a one-line description and a content row, with the page tabs on its bottom edge. A banner picture sits behind it under a 62 percent `--ground` scrim. It collapses on scroll to the title row and the tabs.

### Dialogs
One shell: a `--ground-raised` surface at `--radius-md` under `--shadow-lg`, framed by the seal, over a `--shade` backdrop with a slight blur. The title is Fraunces 600 at `--text-xl`, sentence case, and every dialog carries a one-sentence description in `--ink-dim` at `--text-sm` close under it, saying what the dialog is for. The actions sit in one foot under the body, aligned to the end with the confirming action last.

### Toast and Tooltip
A toast is a `--ground-lift` surface under `--shadow-lg` at the bottom end corner. The one tooltip is drawn top most by the Frame: a `--ground-lift` plate at `--radius-sm` under `--shadow-md`, Figtree at `--text-xs`, sentence case on one line.

### Tree and Table
A tree row is compact and carries its padding inside; nothing pads around a list. The row and its fold chevron are two targets with their own hover, the row a veil and the current row `--metal-wash`. A table has hairline dividers and small-label headers.

### Crest
The app's mark on the bar: a shield in `--ground-lift` stroked in `--metal` around the favicon.

### Portrait
A picture cut to arch, round, square or shield on a `--ground-lift` ground; without a picture its first letter in Fraunces. Heights sm, md, lg or the height it is given.

### Stat
The pressable tile that shows a figure: a `--ground-veil` tile at `--radius-lg` holding a Fraunces figure, with a small line above it and one under it when given, and the label under the figure as a small uppercase line in `--ink-dim`. Hover steps the tone; lit takes its tone. Its `frame` is `none`, `corners`, the corner flourish on `--ground-raised`, or `shield`, cut by `--shape-shield` inside a 45 percent gold line.

### Meters, Orbs and Pools
A meter is a pill track in `--stone` with a flat fill of its tone: ember for life, gold for mana and stamina. An orb is a `--ground-veil` disc with a figure. A pool is a row of marks, gold while held and stone once spent.

### Ornament
The small diamond, a quiet section marker. Used sparingly.

## Themes

`web/src/app.css` holds five themes, applied as `data-theme` on the root by `web/src/lib/dialogs/theme.ts`:

- **Hearth** (default): forest night, candle gold and a warm ember.
- **Ember:** banked coals, rosewood and copper.
- **Dusk:** plum twilight over lamplit gold.
- **Grove:** deep forest, gold leaf and sage.
- **Vellum** (light): warm parchment, sepia ink and wine; `color-scheme: light`, with lighter shades.

A theme re-declares the colour tokens and nothing else; no component knows which one is active.

## Do's and Don'ts

### Do:
- **Do** take every colour, space, radius, type size, shadow and border width from the tokens in `web/src/app.css`.
- **Do** declare a new colour token in `:root` and in all five themes.
- **Do** separate surfaces by tone and space, stepping one tone for a nested surface.
- **Do** set names and headings in Fraunces, sentence case, and every control in Figtree.
- **Do** set the numbers that matter in `--font-figures` with tabular numerals.
- **Do** make every button, chip and glyph control a pill.
- **Do** mark selection with `--metal-wash` and `--metal-bright`, or a small gold dot.
- **Do** keep one accent per view, and the fantasy touch sparing.
- **Do** colour canvas and 3D surfaces from the live tokens.
- **Do** keep body text readable on every ground, a visible `--focus-ring`, and hit targets at least 2.25rem.

### Don't:
- **Don't** write a literal colour in a component, or branch on the active theme.
- **Don't** draw a border around a surface, or a gold line or a gradient that The Fantasy Touches does not name.
- **Don't** cast a shadow from anything that does not float.
- **Don't** use a text shadow, a glow on text or anything the Nothing Glows Rule does not name, a stud or a rivet; texture and clip-path only as The Fantasy Touches name them.
- **Don't** set a heading or a button in uppercase display caps.
- **Don't** put a border and a background around a glyph by hand; a round glyph button is `Sigil`.
- **Don't** wrap a primitive to move or size it, or restyle it from outside.
- **Don't** draw a tooltip inside the surface its control sits in; the Frame draws the one tooltip.
