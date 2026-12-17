---
description: Which button primitive a control uses, and when a glyph control carries a fill at all
paths:
  - "web/src/components/**"
  - "web/src/pages/**"
---

## The four

`Button` carries a word. A pill in sentence case: primary, secondary, ghost, danger and plain, which is the words alone with no fill. Anything the user reads as a sentence is this and nothing else.

`FrameBtn` is a glyph inside a plain round button, built on `Sigil`, with no ground at rest, a gold wash on hover and focus, and its glyph `--metal` on that wash when chosen; `filled` draws the one filled act of a card, a gold square with its glyph in `--ink-on`. Reach for it when the control is a landmark the eye should find without reading.

`IconBtn` is a glyph and nothing around it. No border, no background at rest, only a gold wash on hover. It rests in `--ink`, or in `--ink-faint` with `tone="ink"` for a head's own glyphs, and turns `--metal` on the wash when chosen. It is the default for a glyph-only control, and `FrameBtn` is the exception that has to earn its fill.

`Stat` is the pressable plate that shows a figure. A roll, a score, a toggle that reads as a number.

## The rule

A control that shows only an icon has no frame and no background unless the design asks for one by name. A fold, a zoom step, a block handle, a row action, a close on something small: all `IconBtn`.

A round fill is for a control that has to read as a fixture of the surface it sits on, such as the bar's handles. A glyph inside a card, a row or a head is an `IconBtn`.

Never hand roll a `<button>` with a border or a background around a glyph. That is `FrameBtn` or `Sigil`, or it should not have had the fill.

## Size and tone

A glyph button takes no size: it is square and fills the height it is given, so the row it sits in decides how big it is, and a call site that wants a bigger one gives the row more height. A button that carries a word, a `FrameBtn`, a `Sigil` and a portrait take one of the sizes the design system names, and a portrait may also fill the height it is given. No other size and no measured value appears at a call site.

Tone names the meaning, never the colour: `metal` is neutral, `ember` is the character's own, `verdigris` is the world's, `bane` is destructive. A glyph button also takes `ink`, the quiet tone of body text, and `FrameBtn` and `Sigil` also take `arcane`. A colour value never appears at a call site.

## What is pressed and is not a button

A choice among several is `PillTabs`, `PageTab` or `ToggleGroup`, a filter or a tag that can be switched is `Chip`, and a round glyph mark that is pressed is `Sigil`, which `FrameBtn` is built on. None of them is rebuilt from a `Button` or a bare `<button>`.

## What a call site decides

The call site picks the primitive, the tone and the glyph. It never restyles the primitive from outside, and it never wraps one in a div to move or size it. A primitive that will not sit right is fixed with a prop or in the primitive.
