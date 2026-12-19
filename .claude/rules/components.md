---
description: How a component is authored, which primitive owns which job, and where a value comes from
paths:
  - "web/src/components/**"
  - "web/src/pages/**"
  - "web/src/app.css"
---

## Choosing

`web/src/components/ui/` holds the primitives. The buttons are `buttons.md`. `Field` wraps every form control and styles the input it holds. `web/src/components/BaseDialog.svelte` is the only dialog shell. Reach for the primitive before writing an element.

A component that looks wrong is fixed with a prop or in the component. Never a wrapper div with flex, padding or width to make it size, and never reach past it.

A component that does not exist is authored in `web/src/components/ui/` and then consumed. Prove first that it is missing, and second that it cannot be composed from what is there.

## The frame

`web/src/components/Frame.svelte` is mounted once in `App.svelte` around the router and never remounts: the bar, the crest, the drawers, the one tooltip and the scroll. A page renders inside `Shell` from `web/src/components/ui/`, which hands its title, width, flush, `drawers` and its `nav`, `crown`, `band`, `tools` and `backdrop` snippets to the frame through the `shell` store and renders the body in place. The frame owns the one `MenuPanel` and the one `Chat`, so a page asks for them with `drawers` and never draws its own; the sheet on screen hands its sound board to the menu through the `soundBoard` store. A page change swaps only the body, which fades in, and the scroll returns to the top unless the address names a mark.

## Authoring

One destructured `$props()` with a TSDoc line on every prop. `$derived` for computed values, `$effect` only for work outside the render. No comments in a component.

The root class of a primitive, and of every new component, is `dnd-<component>`, and a variant is `dnd-<component>-<value>`. A component or a page that carries scoped class names of its own keeps them; they are renamed only when the user names that change. A variant prop is a singular lowercase enum defaulted in the destructure.

Never declare `style` or `class` as a prop name.

## Look

Colour, spacing, radius, type, shadow, border width and the focus ring come from the tokens in `web/src/app.css`. No literal colour values anywhere.

`web/src/app.css` holds five themes: hearth, the default in `:root`, ember, dusk, grove and vellum, the light one. A theme is a token re-declaration under `[data-theme]` and no component knows which one is active.

The look is `DESIGN.md`, and the user's latest design wins over it: where they differ, the code and `DESIGN.md` are upgraded to agree with the design. It holds the tokens, the five themes, the named rules and The Fantasy Touches, the one list of the marks a page opts into by their class or token, each drawn only where that list puts it. Surfaces separate by tone and space, never by a border; the gold lines and corners The Fantasy Touches name are not borders; a shadow is only for what floats, a dialog, a menu, a dropdown, a popover or a toast. `Shell` sets the page between its two drawers, the menu on the start edge and chat on the end edge. A drawer is a `Sidebar`: a raised `--ground-raised` panel set apart from the page by its tone alone, with no edge of its own. A decoration that only AI-made design has, one no solution looked like before AI, is never used.

`web/src/lib/dialogs/theme.ts` owns the theme list and the `dnd_theme` key. `getTheme` and `setTheme` are the only way a theme is read or applied. Never write `data-theme` or the key directly.

## Accessibility

A clickable card is a `<button>`, not a div with a handler. A file drop zone carries a role and an `aria-label`. Every control a `Field` wraps carries the id the `Field` points at.

`just check` is zero warnings. An a11y warning is a regression, not a note.

## Names

A name is the user's: a component, a prop, a variant value or a token is proposed and written only once it has been said. A component is named for what it is, one or two words, with no prefix beyond the `dnd-` of its root class.

## Brought in from another library

A piece brought in from another library takes no prefix from it and is brought up in place as code of this repo: rewritten on the tokens, the primitives and the authoring rules above, never imported and wrapped. It keeps its job, its states and its keyboard behaviour; it loses its own colours, sizes and shell.

## The one of each

One dialog shell, `web/src/components/BaseDialog.svelte`. A full screen stage, the picture gallery and the plan editor, is not a dialog: it covers the page and draws no dialog chrome. One tooltip, drawn top most by `web/src/components/Frame.svelte`; no component draws its own with `[title]::after`. One page head, `PageHead` in `web/src/components/ui/`, which collapses on scroll. A second of any of them is drift to remove.

## Layout

A layout is relative: flexbox or grid, a fraction, a percentage or `fr`, clamped with `min-*`, `max-*` or `clamp()`. Never a measured pixel size. The row decides how large a glyph control is, and a primitive that takes a size takes one the design system names, `buttons.md`. Blocks fill their row so columns end level and no gap is left. A list has no padding around it; a row carries what it needs inside itself, and it rarely needs any. A grouping opens on its first row and keeps the rest behind its fold.

A row of tiles fills its full width at every width: its columns follow how many tiles it holds, set by media or container queries, and its widest block gives up width down to its minimum before anything wraps to a new line. A page's parts sit on `Section` dividers, never as cards inside cards; only a thing that is one item is a card. A `Section` divider is never a title inside a card: a card titles itself with its own head, its glyph and its name, as the user's design draws it. A divider or a tab border runs the full width of its panel while the content keeps its own inset. On a narrow screen a drawer covers the full height, from the top of the window.

Spacing follows the user's design on the `--space-*` scale of 2, 4, 8, 12, 16, 24 and 32 px, and every space is the least that keeps the content clear: when two values fit, the smaller one is used, because the user reads extra padding as broken design. A card or panel pads itself, `--space-3` to `--space-4`, and that is the only inset its content gets; a box is never drawn inside a card around a figure or a group, which sits on the card's own ground. A row, a fold head or a tree row runs the full width of the card it sits in, and its padding is inside it: about `--space-1` across and `--space-1` to `--space-2` down. A fold's body sits flush under its head. A button or an input is about 2.25rem tall with `--space-2` to `--space-3` across. Things inside one item are `--space-1` to `--space-2` apart, items in a list `--space-2` to `--space-3`, and cards in a grid `--space-3` to `--space-4`. A row or fold never carries horizontal padding or margin outside itself, and a wrapper never adds a second inset inside a card.

## Controls

Controls are compact: little vertical padding in a button, an input, a chip, a row or a tab, and no oval with extra side padding around a figure. A list or tree row is its line of text and barely more, about 1.75em tall, its glyphs and icon buttons sized in em to that line; a row never pads itself tall. An icon button is square, its height decides its size, and its glyph fills most of it. A component is never sized through a prop: it takes its size from the height and the em of the place it sits in, clamped by its container, and a larger one is a larger container, never a size value. A control keeps one size and one look wherever it sits: it never stretches to the height of its row, its label's lines or the layout around it, and a change elsewhere on the page never changes it. Controls of different kinds that stand as one row of equals, such as a chip, a toggle group and a button in one foot, take one height from a grid the row lays them in, which wraps to fewer columns as the row narrows; the controls themselves carry no size. Tabs are thin, on one border that runs the full width of their panel, and the chosen tab is marked only by a simple rounded ground and an ink change, with its padding inside and no corner marks, frame or underline; never a segmented switch or a fat padded pill. No excessive rounding and no background put behind a glyph, an item or a group that the user's design or the Mar components do not draw; where Mar has the component, its size, rounding and fills are the standard. Parts that do different things are different buttons with their own highlight: a row and its fold chevron, a name and its figure. An action is an icon button with a tooltip, never a text button: one glyph per action, the same glyph for the same action everywhere (add is a plus, roll is the die, use is the bolt, edit opens its dialog), and each kind of action in the same place on every card, row and head, so a hand learns where it is; a text button with its glyph is kept only for the one confirming action at the foot of a dialog, for an action the user names as worded (the hearth's Open and Continue, the campaign hero's actions), and for a fold's quiet "Show all" and "Show fewer", on the side the hidden part opens: under a folded body, and above the latest item of a run that folds its earlier ones, such as a chat run. A page's own views sit with their words in the menu, never in an extra bar. Adding a thing or editing its fields is its own dialog, its fields grouped and laid out to use the width, never a form opened inline in a list, a card or a page; only a single text kept in place, such as a name or a description, is edited where it stands. A set of figures, such as the coins of a purse, is one row of symbols, each glyph with its figure and any second figure beside it in grey, never a box per figure; the totals sit in a quiet line under the row; changing the figures is one icon button on the head that opens a dialog, never a row of inputs and buttons on the card. That compact form is the first design, not a later fix. Every dropdown is the app's searchable `Dropdown`, never a native `<select>`. A row's actions sit behind a vertical three-dots button that shows on hover and opens a context menu, never standing buttons at its end; in a sidebar it slides in from the right and takes its space only on hover. A row with nothing under it shows no chevron and does not fold. A part of a page is never folded behind a bare chevron beside plain text: it stands on its `Section` divider, or folds behind a full-width row designed as part of its card, unless the user names that place.

A section's own controls sit at the right end of its divider as icon buttons with tooltips: add is a plus, open goes to its list, and the fold opens and closes it; besides the quiet "Show all", never a text button. A toggle group is drawn as MarToggleGroup draws it: its actions and dropdowns on one surface, its view toggles in a box of their own on a different tone, the chosen toggle on the selector background, with the same rounding as the search beside it. A status, such as connected, wanting a key or online, is a glyph in a state token with its words in the one tooltip, never a word in a pill. Text cut off with an ellipsis shows in full in the one tooltip. Switching a mode, such as read and edit, never moves the content or changes its width.

## Surfaces

1. A context menu and a dropdown panel sit on a darker tone than the page, with a drop shadow and little rounding, and every context menu shares that tone.
2. A dialog wears the seal frame on its edge, a description line under its title saying what it is for, and little vertical padding; its head, body and actions share one inset. Its actions sit in one foot that the dialog shell draws, aligned to the right, the confirming action last, the same in every dialog; a foot whose controls must share one height lays them in its own grid inside that foot, as Controls above says. A dialog that edits something where it already is opens filled with what is there.
3. A drawer and the top bar share one tone, and a drawer has no rounded outer edge.
4. Each kind of card wears corners of its own, drawn as a mask on the card's edge so every theme takes them, and no two kinds share a drawing.
5. Rest is quiet: gold ink and a brighter mark come with hover and with the chosen thing, never on a row at rest.
6. A thing with no picture of its own shows the mark DESIGN.md names for its kind, such as the contour map behind a campaign's initial, and its own picture when one is set.

## Hover, frames and motion

Hover and selection follow what they mark: an icon button keeps its one size and takes its round background, never stretched to fill a row or a cell, a mark that is a shape of its own, such as the crest, glows along its outline, and a row highlights as a row. A frame or border sits flush on the component's own edge and is always drawn, never inset behind padding and never only on hover. A border with a glow around a row, a table row, a cell, a card or a list item is never drawn to mark a state, attuned, chosen or anything else, unless the user names that exact place; a state is marked on its indicator, a glyph or the text, never by framing the whole item. Text never glows: no `text-shadow` or glow filter on any text unless the user names that exact place. Nothing in a grid moves on hover; hover is tone or ink. A drawer is a CSS grid whose `grid-template-columns` take a CSS variable that a class flips, the transition on the template, as the frame's drawers do with `--shell-menu` and `--shell-chat`. Every expand and collapse goes through the one collapse helper brought in from the Mar components' `useCollapse`: a `max-height` transition to the measured height of its body, kept current by a `ResizeObserver` on the body, clipping only while it is closed or moving and settling to no limit when open, so it is smooth both ways at any size and nothing is estimated from counts or a fixed reach. Never a guessed reach, a JS tween or a Svelte transition for it.

## Good and bad

- Good: a `Button` that will not fit gets a prop on `Button`, or the fix lands in `Button`. Bad: a `<span>` or a `<div>` around it with flex, padding or a width.
- Good: a new colour is a token in `:root` and in all five themes. Bad: a hex, an `rgb()` or a branch on `data-theme` in a component.
- Good: every tab, search, filter, sort, view and sub navigation of a page lives in the router or the address, as a path segment or a query parameter named for what it holds with a readable value, and every section is reached by its `#` hash. Bad: any of them kept only in component state, or a key that does not say what it holds.
- Good: a page shows what the api answered. Bad: a component that filters rows by who may see them.

## Seen before done

A page is seen in the browser before it is called done: the stack of this worktree on its own slot through the `run` skill, the page opened with the `nimon` skill at a narrow and a wide width, and in a second theme when a colour changed.
