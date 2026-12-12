<script lang="ts">
  const id = $props.id()
</script>

<svg class="dnd-crest" viewBox="88 10 64 88" aria-hidden="true" focusable="false">
  <defs>
    <clipPath id="{id}-shield">
      <path d="M95 17C106 12 114 15 120 19 126 15 134 12 145 17V50C145 68 130 79 120 89 110 79 95 68 95 50Z" />
    </clipPath>
  </defs>
  <path class="dnd-crest-shield" d="M90 12C90 12 106 6 120 14 134 6 150 12 150 12V50C150 72 132 84 120 96 108 84 90 72 90 50Z" />
  <image class="dnd-crest-mark" href="/favicon.svg" x="78" y="9" width="84" height="84" clip-path="url(#{id}-shield)" />
</svg>

<style>
  .dnd-crest {
    display: block;
    block-size: 100%;
    inline-size: auto;
    aspect-ratio: 64 / 88;
    overflow: visible;
    pointer-events: none;
  }

  .dnd-crest-shield {
    fill: var(--ground-lift);
    stroke: var(--metal);
    stroke-width: 2.4;
    stroke-linejoin: round;
  }
</style>
