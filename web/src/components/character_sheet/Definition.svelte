<script lang="ts">
  import BaseDialog from "$components/BaseDialog.svelte";

  let {open = $bindable(false), title, kind, text, sum}: {
    /** Whether the definition is showing. */
    open: boolean
    /** The term defined. */
    title: string
    /** What sort of term it is, written in small caps under the name. */
    kind: string
    /** What the term means. */
    text?: string
    /** How the figure the term carries is made, written as one sentence. */
    sum?: string
  } = $props()
</script>

<BaseDialog bind:isOpen={open} {title} width="min(30rem, 100%)">
  <div class="dnd-definition">
    <span class="dnd-label">{kind}</span>
    {#if text}<p class="dnd-definition-text">{text}</p>{/if}
    {#if sum}<p class="dnd-definition-sum">{sum}</p>{/if}
  </div>
</BaseDialog>

<style>
  .dnd-definition {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: 0 var(--space-5) var(--space-5);
  }

  .dnd-definition-text,
  .dnd-definition-sum {
    margin: 0;
    line-height: 1.6;
    color: var(--ink);
  }

  .dnd-definition-sum {
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink-dim);
  }
</style>
