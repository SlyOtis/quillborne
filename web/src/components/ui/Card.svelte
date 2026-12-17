<script lang="ts">
  import type { Snippet } from 'svelte'
  import Presence, { type PresenceUser } from './Presence.svelte'
  import StoredImage from './StoredImage.svelte'

  const {
    title,
    sub,
    image,
    badge,
    tags,
    members,
    tone = 'metal',
    layout = 'row',
    frame = 'thin',
    corner,
    kind,
    mark,
    on = false,
    map = false,
    onclick,
    acts,
    children
  }: {
    /** The name written on the card. */
    title: string
    /** A smaller line written under the name. */
    sub?: string
    /** Portrait shown in the medallion, or the ground of a banner. The first letter of the title stands in when it is missing. */
    image?: string
    /** Short mark drawn in the upper right of the card. */
    badge?: string
    /** Hash words written under the name. */
    tags?: string[]
    /** The people seated at the card: at the foot of a banner beside its stats, above the name otherwise. */
    members?: PresenceUser[]
    /** Colours the initial and the edge against the active theme. */
    tone?: 'metal' | 'ember' | 'verdigris'
    /** Row fills the width of a column. Tile is a portrait that fills its cell in a grid of tiles. Face centres the words and the stat column with no medallion. Banner lays the picture, or the contour map and the initial, under the whole card with the words over its foot. Pin is the compact card a map mark opens on hover, its sub held to one line. */
    layout?: 'row' | 'tile' | 'face' | 'banner' | 'pin'
    /** Heavy tints the card gold, the mark of the reader's own. */
    frame?: 'thin' | 'heavy'
    /** The corner drawing of the kind the card stands for, in place of the tone's own: a knot for an item, a rune for a spell, a crown for a player, a compass for a map mark. */
    corner?: 'knot' | 'rune' | 'crown' | 'compass'
    /** The kind of thing the card stands for, a quiet word over its name. */
    kind?: string
    /** Drawn in the medallion in place of the initial when there is no picture, such as a map mark's glyph. */
    mark?: Snippet
    /** Marks the card as the one being read. */
    on?: boolean
    /** Draws the contour map behind the initial when the card has no picture, the mark of a campaign without a banner. */
    map?: boolean
    /** Runs when the card is pressed. */
    onclick?: (event: MouseEvent) => void
    /** Controls behind the card's three dots, drawn at its lower right apart from the press. */
    acts?: Snippet
    /** The stat row written under the sub line; in a banner, at its foot beside the people seated. */
    children?: Snippet
  } = $props()

  const initial = $derived(title.charAt(0).toUpperCase())
</script>

{#snippet face()}
  {#if layout === 'banner'}
    <span class="dnd-card-ground" class:dnd-map={!image && map} class:dnd-map-full={!image && map}>
      {#if image}
        <StoredImage src={image} alt="" />
      {:else}
        <span class="dnd-card-initial">{initial}</span>
      {/if}
    </span>
  {/if}

  {#if members && members.length > 0 && layout !== 'banner'}
    <span class="dnd-card-members"><Presence users={members} /></span>
  {/if}

  {#if layout === 'row' || layout === 'tile' || layout === 'pin' || (layout === 'face' && image)}
    <span class="dnd-card-medallion" class:dnd-map={layout === 'tile' || (map && !image)} class:dnd-map-full={layout === 'tile' || (map && !image)}>
      {#if image}
        <span class="dnd-card-portrait"><StoredImage src={image} alt="" /></span>
      {:else if mark}
        <span class="dnd-card-mark">{@render mark()}</span>
      {:else}
        <span class="dnd-card-initial">{initial}</span>
      {/if}
    </span>
  {/if}

  <span class="dnd-card-body">
    {#if kind}<span class="dnd-label dnd-card-kind">{kind}</span>{/if}
    <span class="dnd-card-title">{title}</span>
    {#if tags && tags.length > 0}
      <span class="dnd-card-tags">
        {#each tags as tag (tag)}<span class="dnd-card-tag">#{tag}</span>{/each}
      </span>
    {/if}
    {#if sub}<span class="dnd-card-sub">{sub}</span>{/if}
    {#if layout === 'banner'}
      {#if (members && members.length > 0) || children}
        <span class="dnd-card-foot">
          {#if members && members.length > 0}<span class="dnd-card-members"><Presence users={members} /></span>{/if}
          {@render children?.()}
        </span>
      {/if}
    {:else if children}
      <span class="dnd-card-stats">{@render children()}</span>
    {/if}
  </span>

  {#if badge}
    <span class="dnd-card-badge">{badge}</span>
  {/if}
{/snippet}

{#if acts}
  <div class="dnd-card dnd-card-{tone} dnd-card-{layout} dnd-card-{frame} dnd-card-acted {corner ? `dnd-card-${corner}` : ''}" class:dnd-card-on={on} role="group" aria-label={title}>
    <button type="button" class="dnd-card-hit" aria-label={title} aria-current={on ? 'page' : undefined} {onclick}></button>
    {@render face()}
    <span class="dnd-card-acts">{@render acts()}</span>
  </div>
{:else}
  <button
    type="button"
    class="dnd-card dnd-card-{tone} dnd-card-{layout} dnd-card-{frame} {corner ? `dnd-card-${corner}` : ''}"
    class:dnd-card-on={on}
    aria-current={on ? 'page' : undefined}
    {onclick}
  >
    {@render face()}
  </button>
{/if}

<style>
  .dnd-card {
    position: relative;
    isolation: isolate;
    display: flex;
    width: 100%;
    text-align: start;
    cursor: pointer;
    --card-light: var(--metal);
    --card-arm: var(--frame-arm-sm);
    --card-corner-tl: var(--frame-leaf-tl);
    --card-corner-tr: var(--frame-leaf-tr);
    --card-corner-br: var(--frame-leaf-br);
    --card-corner-bl: var(--frame-leaf-bl);
    color: var(--ink);
    background: var(--ground-raised);
    border: none;
    border-radius: var(--radius-lg);
    transition: background var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-card-ember {
    --card-light: var(--ember);
    --card-arm: calc(var(--radius-lg) * 2.5);
    --card-corner-tl: var(--frame-curl-tl);
    --card-corner-tr: var(--frame-curl-tr);
    --card-corner-br: var(--frame-curl-br);
    --card-corner-bl: var(--frame-curl-bl);
  }

  .dnd-card-verdigris {
    --card-light: var(--verdigris);
    --card-arm: calc(var(--radius-lg) * 2.5);
    --card-corner-tl: var(--frame-fern-tl);
    --card-corner-tr: var(--frame-fern-tr);
    --card-corner-br: var(--frame-fern-br);
    --card-corner-bl: var(--frame-fern-bl);
  }

  .dnd-card-knot {
    --card-arm: calc(var(--radius-lg) * 2.5);
    --card-corner-tl: var(--frame-knot-tl);
    --card-corner-tr: var(--frame-knot-tr);
    --card-corner-br: var(--frame-knot-br);
    --card-corner-bl: var(--frame-knot-bl);
  }

  .dnd-card-rune {
    --card-arm: calc(var(--radius-lg) * 2.5);
    --card-corner-tl: var(--frame-rune-tl);
    --card-corner-tr: var(--frame-rune-tr);
    --card-corner-br: var(--frame-rune-br);
    --card-corner-bl: var(--frame-rune-bl);
  }

  .dnd-card-crown {
    --card-arm: calc(var(--radius-lg) * 2.5);
    --card-corner-tl: var(--frame-crown-tl);
    --card-corner-tr: var(--frame-crown-tr);
    --card-corner-br: var(--frame-crown-br);
    --card-corner-bl: var(--frame-crown-bl);
  }

  .dnd-card-compass {
    --card-arm: calc(var(--radius-lg) * 2.5);
    --card-corner-tl: var(--frame-compass-tl);
    --card-corner-tr: var(--frame-compass-tr);
    --card-corner-br: var(--frame-compass-br);
    --card-corner-bl: var(--frame-compass-bl);
  }

  .dnd-card::after {
    content: '';
    position: absolute;
    inset: 0;
    z-index: 1;
    border-radius: inherit;
    background: color-mix(in srgb, var(--card-light) 55%, transparent);
    -webkit-mask:
      var(--card-corner-tl) left top / var(--card-arm) no-repeat,
      var(--card-corner-tr) right top / var(--card-arm) no-repeat,
      var(--card-corner-br) right bottom / var(--card-arm) no-repeat,
      var(--card-corner-bl) left bottom / var(--card-arm) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center top / calc(100% - 2 * var(--card-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center bottom / calc(100% - 2 * var(--card-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) left center / var(--border-hair) calc(100% - 2 * var(--card-arm)) no-repeat,
      linear-gradient(var(--ink), var(--ink)) right center / var(--border-hair) calc(100% - 2 * var(--card-arm)) no-repeat;
    mask:
      var(--card-corner-tl) left top / var(--card-arm) no-repeat,
      var(--card-corner-tr) right top / var(--card-arm) no-repeat,
      var(--card-corner-br) right bottom / var(--card-arm) no-repeat,
      var(--card-corner-bl) left bottom / var(--card-arm) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center top / calc(100% - 2 * var(--card-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center bottom / calc(100% - 2 * var(--card-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) left center / var(--border-hair) calc(100% - 2 * var(--card-arm)) no-repeat,
      linear-gradient(var(--ink), var(--ink)) right center / var(--border-hair) calc(100% - 2 * var(--card-arm)) no-repeat;
    pointer-events: none;
  }

  .dnd-card-on::after {
    background: var(--card-light);
  }

  .dnd-card:hover {
    background: linear-gradient(color-mix(in srgb, var(--ink) 6%, transparent), color-mix(in srgb, var(--ink) 6%, transparent)), var(--ground-raised);
  }

  .dnd-card:active {
    transform: scale(0.98);
  }

  .dnd-card:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-card-acted {
    cursor: default;
  }

  .dnd-card-hit {
    position: absolute;
    inset: 0;
    z-index: 0;
    padding: 0;
    border: none;
    border-radius: inherit;
    background: none;
    cursor: pointer;
  }

  .dnd-card-hit:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-card-acted > .dnd-card-body,
  .dnd-card-acted > .dnd-card-medallion {
    pointer-events: none;
  }

  .dnd-card-acts {
    position: absolute;
    right: var(--space-1);
    bottom: var(--space-1);
    z-index: 2;
    display: flex;
  }

  .dnd-card-heavy,
  .dnd-card-on {
    background: linear-gradient(var(--metal-wash), var(--metal-wash)), var(--ground-raised);
  }

  .dnd-card-heavy:hover,
  .dnd-card-on:hover {
    background: linear-gradient(var(--metal-wash), var(--metal-wash)), linear-gradient(color-mix(in srgb, var(--ink) 6%, transparent), color-mix(in srgb, var(--ink) 6%, transparent)), var(--ground-raised);
  }

  .dnd-card-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    grid-template-areas: 'medallion body';
    align-items: center;
    column-gap: var(--space-4);
    padding: var(--space-4);
  }

  .dnd-card-tile {
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-3) var(--space-4);
  }

  .dnd-card-face {
    flex-direction: column;
    padding: var(--space-5) var(--space-4);
    text-align: center;
  }

  .dnd-card-banner {
    flex-direction: column;
    justify-content: flex-end;
    aspect-ratio: 16 / 9;
    padding: var(--space-4);
  }

  .dnd-card-members {
    display: flex;
    font-size: var(--text-xs);
  }

  .dnd-card-foot {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    margin-block-start: var(--space-2);
  }

  .dnd-card-banner .dnd-card-members :global(.dnd-presence-item) {
    --presence-ring: var(--ground-deep);
  }

  .dnd-card-banner .dnd-card-initial {
    position: absolute;
    top: var(--space-4);
    right: var(--space-5);
    font-size: var(--text-3xl);
  }

  .dnd-card-face .dnd-card-members {
    justify-content: center;
    margin-block-end: var(--space-3);
  }

  .dnd-card-members :global(.dnd-presence-item) {
    --presence-ring: var(--ground-raised);
    inline-size: 2em;
    block-size: 2em;
    font-size: inherit;
  }

  .dnd-card-medallion {
    position: relative;
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    background: radial-gradient(circle at 50% 30%, var(--metal-wash), transparent 70%), var(--ground-lift);
  }

  .dnd-card-row .dnd-card-medallion {
    grid-area: medallion;
    width: 3.6rem;
    height: 3.6rem;
    border-radius: var(--radius-pill);
  }

  .dnd-card-face .dnd-card-medallion {
    width: 4.5rem;
    height: 4.5rem;
    margin: 0 auto var(--space-3);
    border-radius: var(--radius-pill);
  }

  .dnd-card-tile .dnd-card-medallion {
    width: 100%;
    aspect-ratio: 4 / 5;
    -webkit-mask-image: var(--mask-arch);
    mask-image: var(--mask-arch);
    -webkit-mask-size: 100% 100%;
    mask-size: 100% 100%;
    -webkit-mask-repeat: no-repeat;
    mask-repeat: no-repeat;
  }

  .dnd-card-portrait {
    display: block;
    width: 100%;
    height: 100%;
  }

  .dnd-card-portrait :global(img) {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .dnd-card-initial {
    font-family: var(--font-display);
    font-style: italic;
    font-variation-settings: var(--font-flourish-axes);
    font-weight: 600;
    color: var(--metal-bright);
  }

  .dnd-card-row .dnd-card-initial,
  .dnd-card-face .dnd-card-initial {
    font-size: var(--text-xl);
  }

  .dnd-card-tile .dnd-card-initial {
    font-size: var(--text-3xl);
  }

  .dnd-card-ground {
    position: absolute;
    inset: 0;
    z-index: 0;
    overflow: hidden;
    border-radius: inherit;
    pointer-events: none;
  }

  .dnd-card-ground :global(img) {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .dnd-card-ground::after {
    content: '';
    position: absolute;
    inset: 0;
    background: linear-gradient(180deg, transparent 20%, color-mix(in srgb, var(--ground-deep) 78%, transparent) 62%, var(--ground-deep) 100%);
  }

  .dnd-card-body {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
    flex: 1;
  }

  .dnd-card-row .dnd-card-body {
    grid-area: body;
  }

  .dnd-card-face .dnd-card-body {
    align-items: center;
  }

  .dnd-card-banner .dnd-card-body {
    position: relative;
    z-index: 1;
    flex: none;
    min-block-size: 0;
  }

  .dnd-card-title {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    line-height: 1.25;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-card-row .dnd-card-title,
  .dnd-card-tile .dnd-card-title,
  .dnd-card-banner .dnd-card-title {
    display: block;
    max-block-size: calc(2 * 1.25em);
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .dnd-card-banner .dnd-card-title,
  .dnd-card-tile .dnd-card-title {
    font-size: var(--text-lg);
  }

  .dnd-card-face .dnd-card-title {
    max-width: 100%;
    font-size: var(--text-xl);
  }

  .dnd-card-row:has(.dnd-card-badge) .dnd-card-title::before {
    content: '';
    float: inline-end;
    inline-size: calc(var(--space-7) + var(--space-3));
    block-size: 1lh;
  }

  .dnd-card-sub {
    font-family: var(--font-body);
    font-size: var(--text-sm);
    line-height: 1.4;
    color: var(--ink-dim);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-card-row .dnd-card-sub {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    white-space: normal;
  }

  .dnd-card-banner .dnd-card-sub {
    color: var(--ink);
  }

  .dnd-card-tags {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-2);
    min-width: 0;
  }

  .dnd-card-tag {
    font-family: var(--font-body);
    font-size: var(--text-xs);
    color: var(--ink-dim);
    white-space: nowrap;
  }

  .dnd-card-stats {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
    margin-top: var(--space-2);
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink-dim);
  }

  .dnd-card-row .dnd-card-stats {
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-0);
  }

  .dnd-card-face .dnd-card-stats {
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
  }

  .dnd-card-tile .dnd-card-body,
  .dnd-card-tile .dnd-card-stats {
    flex: 1;
    align-content: flex-start;
  }

  .dnd-card-badge {
    position: absolute;
    top: var(--space-3);
    right: var(--space-3);
    z-index: 2;
    padding: var(--space-0) var(--space-2);
    border-radius: var(--radius-pill);
    background: var(--metal-wash);
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    white-space: nowrap;
    color: var(--metal-bright);
  }

  .dnd-card-tile .dnd-card-badge,
  .dnd-card-banner .dnd-card-badge {
    top: var(--space-4);
    right: var(--space-4);
    background: linear-gradient(var(--metal-wash), var(--metal-wash)), color-mix(in srgb, var(--ground-deep) 80%, transparent);
  }

  .dnd-card-pin {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    grid-template-areas: 'medallion body';
    align-items: center;
    column-gap: var(--space-3);
    inline-size: min(16rem, 80vw);
    padding: var(--space-3);
    box-shadow: var(--shadow-lg);
  }

  .dnd-card-pin .dnd-card-medallion {
    grid-area: medallion;
    width: 2.6rem;
    height: 2.6rem;
    border-radius: var(--radius-pill);
  }

  .dnd-card-pin .dnd-card-body {
    grid-area: body;
    gap: 0;
  }

  .dnd-card-pin .dnd-card-sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-card-mark {
    display: inline-flex;
    font-size: var(--text-lg);
    color: var(--metal-bright);
  }

  .dnd-card-kind {
    line-height: 1.2;
  }
</style>
