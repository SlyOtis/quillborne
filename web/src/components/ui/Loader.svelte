<script lang="ts">
  import Aura from './Aura.svelte'
  import Ornament from './Ornament.svelte'
</script>

<div class="dnd-loader" role="status" aria-label="Lighting the braziers">
  <div class="dnd-loader-stage">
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
</div>

<style>
  .dnd-loader {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    aspect-ratio: 2 / 1;
    min-width: 0;
    container-type: size;
  }

  .dnd-loader-stage {
    position: relative;
    isolation: isolate;
    display: flex;
    align-items: center;
    justify-content: center;
    inline-size: min(100cqw, 100cqh);
    aspect-ratio: 1;
    overflow: hidden;
    container-type: inline-size;
  }

  .dnd-loader-content {
    position: relative;
    z-index: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3cqi;
    max-inline-size: 62cqi;
    text-align: center;
  }

  .dnd-loader-mark {
    display: block;
    inline-size: 16cqi;
    aspect-ratio: 100 / 120;
    object-fit: cover;
    -webkit-mask: var(--mask-shield) center / 100% 100% no-repeat;
    mask: var(--mask-shield) center / 100% 100% no-repeat;
    filter: drop-shadow(0 0 3cqi var(--ember-glow));
  }

  .dnd-loader-name {
    font-size: 8cqi;
    line-height: 1.1;
  }

  .dnd-loader-rule {
    display: block;
    width: 50cqi;
  }

  .dnd-loader-note {
    margin: 0;
    font-size: max(var(--text-xs), 3cqi);
    color: var(--ink-dim);
    font-style: italic;
  }
</style>
