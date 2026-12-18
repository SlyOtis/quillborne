<script lang="ts">
  import type { MarBlock } from '@nimling/marblocks/core'
  import { getSafeHtml } from '$lib/blocks'

  const {
    block,
    node,
    editable = false,
    updateAttributes
  }: {
    /** The html block as the reader draws it. */
    block?: MarBlock
    /** The html block as the editor hands it to a view. */
    node?: { id: string; options: Record<string, unknown> }
    /** Set while the document is written, so the markup can be changed. */
    editable?: boolean
    /** Writes options back onto the block the editor holds. */
    updateAttributes?: (patch: Record<string, unknown>) => void
  } = $props()

  const id = $derived(block?.id ?? node?.id ?? '')
  const html = $derived(String((block ?? node)?.options.html ?? ''))
  const safe = $derived(getSafeHtml(html))

  $effect(() => {
    if (editable && updateAttributes && safe !== html) updateAttributes({ html: safe })
  })

  function commit(event: Event) {
    updateAttributes?.({ html: getSafeHtml((event.currentTarget as HTMLTextAreaElement).value) })
  }
</script>

<div class="dnd-html-view" data-block-id={id} contenteditable="false">
  {#if editable}
    <textarea class="dnd-html-view-source" aria-label="HTML" spellcheck="false" rows={Math.max(2, html.split('\n').length)} value={html} placeholder="<p>Markup, drawn when read</p>" onchange={commit}></textarea>
  {/if}
  {#if safe}
    <div class="dnd-html-view-drawn">{@html safe}</div>
  {/if}
</div>

<style>
  .dnd-html-view {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-html-view-source {
    inline-size: 100%;
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    color: var(--ink);
    background: var(--ground-raised);
    border: none;
    border-radius: var(--radius-sm);
    padding: var(--space-2) var(--space-3);
    resize: vertical;
  }

  .dnd-html-view-source:focus-visible {
    outline: none;
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }

  .dnd-html-view-drawn {
    min-width: 0;
    overflow-x: auto;
  }
</style>
