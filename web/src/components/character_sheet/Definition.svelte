<script lang="ts">
  import Drawer from "$components/ui/Drawer.svelte";
  import Glyph, {type GlyphName} from "$components/ui/Glyph.svelte";
  import Tally from "$components/ui/Tally.svelte";

  let {open = $bindable(false), title, kind, text, sum, score = false, glyph, notes = []}: {
    /** Whether the definition is showing. */
    open: boolean
    /** The term defined. */
    title: string
    /** What sort of term it is, written in small caps under the name. */
    kind: string
    /** What the term means. */
    text?: string
    /** How the figure the term carries is made, a line per part and the total they come to. */
    sum?: {lines: {title: string, value: number, glyph?: string, note?: string}[], total: number}
    /** The figure is a score, such as armor class, written without a sign; a modifier is written signed. */
    score?: boolean
    /** The glyph the term is drawn with on the sheet, set before its name. */
    glyph?: string
    /** Short rules the figure follows, each a term and what it says. */
    notes?: {term: string, text: string}[]
  } = $props()

  const total = $derived(sum ? (score ? String(sum.total) : sum.total < 0 ? `−${Math.abs(sum.total)}` : `+${sum.total}`) : '')
</script>

<Drawer bind:open {title} description={sum ? `What ${title} means, and how your sheet comes to its figure.` : `What ${title} means at the table.`}>
  {#snippet head()}
    <span class="dnd-definition-head">
      {#if glyph}<span class="dnd-definition-glyph"><Glyph name={glyph as GlyphName} /></span>{/if}
      <h2 class="dnd-definition-name">{title}</h2>
      {#if sum}<b class="dnd-definition-total dnd-value">{total}</b>{/if}
    </span>
  {/snippet}
  <div class="dnd-definition">
    <span class="dnd-label">{kind}</span>
    {#if text}<p class="dnd-definition-text">{text}</p>{/if}
    {#if sum}<Tally variant="rows" lines={sum.lines} total={sum.total} {score} />{/if}
    {#each notes as note (note.term)}
      <p class="dnd-definition-note"><span class="dnd-definition-term">{note.term}</span> {note.text}</p>
    {/each}
  </div>
</Drawer>

<style>
  .dnd-definition {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .dnd-definition-head {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-definition-glyph {
    display: flex;
    flex: none;
    font-size: var(--text-xl);
    color: var(--metal);
  }

  .dnd-definition-name {
    flex: 1;
    min-width: 0;
    margin: 0;
    overflow: hidden;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--ink);
  }

  .dnd-definition-total {
    flex: none;
  }

  .dnd-definition-text {
    margin: 0;
    line-height: 1.6;
    color: var(--ink);
  }

  .dnd-definition-note {
    margin: 0;
    font-size: var(--text-sm);
    line-height: 1.5;
    color: var(--ink-dim);
  }

  .dnd-definition-term {
    font-variant-caps: all-small-caps;
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    color: var(--ink);
  }
</style>
