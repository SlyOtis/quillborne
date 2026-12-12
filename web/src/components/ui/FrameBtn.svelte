<script lang="ts">
  import type { Snippet } from 'svelte'
  import Sigil from './Sigil.svelte'

  const {
    title,
    tone = 'metal',
    size = 'md',
    count,
    active = false,
    disabled = false,
    onclick,
    children
  }: {
    /** Reads as the accessible name and the native tooltip. */
    title: string
    /** Colours the glyph. */
    tone?: 'metal' | 'ember' | 'verdigris' | 'arcane' | 'bane'
    /** Sets the diameter of the circle. */
    size?: 'sm' | 'md' | 'lg'
    /** Draws a charge count in the lower right of the circle. */
    count?: number
    /** Lights the circle to mark it as chosen. */
    active?: boolean
    /** Blocks the press and dims it. */
    disabled?: boolean
    /** Runs when the button is pressed. */
    onclick?: (event: MouseEvent) => void
    /** The glyph inside the circle. */
    children?: Snippet
  } = $props()
</script>

<Sigil {title} {tone} {size} {count} {active} {disabled} {onclick}>
  {@render children?.()}
</Sigil>
