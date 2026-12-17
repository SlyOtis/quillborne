<script lang="ts">
  import { isDeadFile } from '$lib/api'
  import StoredImage from './StoredImage.svelte'

  const {
    src,
    alt,
    frame = 'arch',
    size = 'md',
    initial,
    map = false
  }: {
    /** The picture to show. A hosted address, a file: record or a local: reference. */
    src?: string
    /** Alternative text for the picture. */
    alt: string
    /** Picks the shape the picture is cut to. */
    frame?: PortraitFrame
    /** Sets the height of the portrait. */
    size?: 'sm' | 'md' | 'lg' | 'fill'
    /** The letter drawn when there is no picture. */
    initial?: string
    /** Draws the contour map behind the letter when there is no picture, the mark of a campaign without a banner. */
    map?: boolean
  } = $props()

  const picture = $derived(src && !isDeadFile(src) ? src : '')
</script>

<script lang="ts" module>
  export type PortraitFrame = 'arch' | 'round' | 'square' | 'shield'

  /** Every frame the player may choose, in the order a picker should show them. */
  export const PORTRAIT_FRAMES: { id: PortraitFrame; title: string }[] = [
    { id: 'arch', title: 'Arch' },
    { id: 'round', title: 'Round' },
    { id: 'square', title: 'Square' },
    { id: 'shield', title: 'Shield' }
  ]

  const CUTS: Record<PortraitFrame, { mask: string; radius: string }> = {
    arch: { mask: 'var(--mask-arch)', radius: '0' },
    shield: { mask: 'var(--mask-shield)', radius: '0' },
    round: { mask: 'none', radius: 'var(--radius-pill)' },
    square: { mask: 'none', radius: 'var(--radius-lg)' }
  }
</script>

<span class="dnd-portrait dnd-portrait-{size} dnd-portrait-{frame}">
  <span class="dnd-portrait-glass" class:dnd-map={map && !picture} class:dnd-map-full={map && !picture} style:--portrait-mask={CUTS[frame].mask} style:--portrait-radius={CUTS[frame].radius}>
    {#if picture}
      <StoredImage src={picture} {alt} />
    {:else}
      <span class="dnd-portrait-initial">{initial ?? alt.charAt(0).toUpperCase()}</span>
    {/if}
  </span>
</span>

<style>
  .dnd-portrait {
    position: relative;
    display: inline-block;
    flex: none;
    aspect-ratio: 100 / 140;
    height: var(--portrait-h);
    --portrait-h: 6rem;
  }

  .dnd-portrait-sm {
    --portrait-h: 4.25rem;
  }

  .dnd-portrait-md {
    --portrait-h: 6rem;
  }

  .dnd-portrait-lg {
    --portrait-h: 10.5rem;
  }

  .dnd-portrait-fill {
    --portrait-h: 100%;
  }

  .dnd-portrait-arch {
    aspect-ratio: 3 / 4;
  }

  .dnd-portrait-fill.dnd-portrait-square {
    width: 100%;
    aspect-ratio: auto;
  }

  .dnd-portrait-glass {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    container-type: size;
    border-radius: var(--portrait-radius);
    background: radial-gradient(circle at 50% 30%, var(--metal-wash), transparent 70%), var(--ground-lift);
    -webkit-mask: var(--portrait-mask) center / 100% 100% no-repeat;
    mask: var(--portrait-mask) center / 100% 100% no-repeat;
  }

  .dnd-portrait-glass :global(img) {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .dnd-portrait-initial {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: 34cqh;
    line-height: 1;
    font-weight: 600;
    font-style: italic;
    font-variation-settings: var(--font-flourish-axes);
    color: var(--metal-bright);
  }

  .dnd-portrait-shield .dnd-portrait-initial {
    margin-block-end: 12%;
  }
</style>
