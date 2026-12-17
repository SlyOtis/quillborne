<script lang="ts">
  import Aura from './Aura.svelte'
  import Ornament from './Ornament.svelte'
</script>

<div class="dnd-loader" role="status" aria-label="Lighting the braziers">
  <Aura variant="motes" tone="ember" density="thick" />
  <Aura variant="runes" tone="verdigris" />

  <div class="dnd-loader-content">
    <img class="dnd-loader-mark" src="/favicon.svg" alt="" />
    <span class="dnd-heading dnd-heading-hero dnd-loader-name">Quillborne</span>
    <span class="dnd-loader-rule">
      <Ornament name="divider" tone="metal" />
    </span>
    <span class="dnd-label dnd-loader-note">Lighting the braziers</span>
  </div>
</div>

<style>
  .dnd-loader {
    position: relative;
    isolation: isolate;
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    min-height: inherit;
    overflow: hidden;
    container-type: inline-size;
  }

  .dnd-loader-content {
    position: relative;
    z-index: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: clamp(var(--space-1), 3cqi, var(--space-4));
    padding: clamp(var(--space-2), 5cqi, var(--space-7));
    text-align: center;
  }

  .dnd-loader-mark {
    display: block;
    inline-size: clamp(2rem, 14cqi, 7rem);
    aspect-ratio: 100 / 120;
    object-fit: cover;
    -webkit-mask: var(--mask-shield) center / 100% 100% no-repeat;
    mask: var(--mask-shield) center / 100% 100% no-repeat;
    filter: drop-shadow(0 0 1.5rem var(--ember-glow));
  }

  .dnd-loader-name {
    font-size: clamp(var(--text-md), 7cqi, var(--text-3xl));
  }

  .dnd-loader-rule {
    display: block;
    width: min(21.25rem, 70cqi);
  }

  .dnd-loader-note {
    margin: 0;
    color: var(--ink-dim);
    font-style: italic;
  }
</style>
