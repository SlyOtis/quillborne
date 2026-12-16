<script lang="ts">
  const {
    value,
    max = 100,
    tone = 'life',
    label,
    segments = 0,
    size = 'md',
    showValue = false
  }: {
    /** The filled amount, clamped between zero and max. */
    value: number
    /** The amount that fills the whole track. */
    max?: number
    /** Colours the fill against the active theme. */
    tone?: 'life' | 'mana' | 'stamina' | 'ember' | 'metal'
    /** Text written across the track. */
    label?: string
    /** Cuts the track into this many notches. Zero draws a smooth fill. */
    segments?: number
    /** Sets the height of the track. */
    size?: 'sm' | 'md' | 'lg'
    /** Writes the value over the max at the tail of the track. */
    showValue?: boolean
  } = $props()

  const span = $derived(max > 0 ? max : 1)
  const clamped = $derived(Math.max(0, Math.min(value, span)))
  const percent = $derived((clamped / span) * 100)
</script>

<div class="dnd-meter dnd-meter-{tone} dnd-meter-{size}">
  <div
    class="dnd-meter-track"
    role="meter"
    aria-valuenow={clamped}
    aria-valuemin="0"
    aria-valuemax={span}
    aria-label={label ?? 'meter'}
  >
    <span class="dnd-meter-fill" style:inline-size="{percent}%"></span>
    {#if segments > 0}
      <span class="dnd-meter-notches" style="--notch: {100 / segments}%"></span>
    {/if}
    {#if label}
      <span class="dnd-meter-label">{label}</span>
    {/if}
    {#if showValue}
      <span class="dnd-meter-value">{clamped}<span class="dnd-meter-slash">/</span>{span}</span>
    {/if}
  </div>
</div>

<style>
  .dnd-meter {
    display: flex;
    align-items: center;
    --meter-h: 0.75rem;
    --meter-fill: var(--ember);
  }

  .dnd-meter-sm {
    --meter-h: 0.5rem;
  }

  .dnd-meter-md {
    --meter-h: 0.75rem;
  }

  .dnd-meter-lg {
    --meter-h: 1.5rem;
  }

  .dnd-meter-life {
    --meter-fill: var(--state-good);
  }

  .dnd-meter-ember {
    --meter-fill: var(--ember);
  }

  .dnd-meter-life .dnd-meter-track::after {
    content: none;
  }

  .dnd-meter-mana,
  .dnd-meter-stamina,
  .dnd-meter-metal {
    --meter-fill: var(--metal);
  }

  .dnd-meter-track {
    position: relative;
    flex: 1;
    height: var(--meter-h);
    min-width: 0;
    overflow: hidden;
    border-radius: var(--radius-pill);
    background: var(--stone);
  }

  .dnd-meter-track::after {
    content: '';
    position: absolute;
    inset: 0;
    background: repeating-linear-gradient(90deg, transparent 0 calc(10% - var(--border-hair)), color-mix(in srgb, var(--ground-deep) 45%, transparent) calc(10% - var(--border-hair)) 10%);
    pointer-events: none;
  }

  .dnd-meter-fill {
    position: absolute;
    inset-block: 0;
    inset-inline-start: 0;
    border-radius: inherit;
    background: linear-gradient(180deg, color-mix(in srgb, var(--ink) 18%, var(--meter-fill)), var(--meter-fill) 55%);
    transition: inline-size 320ms var(--ease);
  }

  .dnd-meter-notches {
    position: absolute;
    inset: 0;
    background: repeating-linear-gradient(
      90deg,
      transparent 0,
      transparent calc(var(--notch) - var(--border-width)),
      var(--ground-raised) calc(var(--notch) - var(--border-width)),
      var(--ground-raised) var(--notch)
    );
    pointer-events: none;
  }

  .dnd-meter-label {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    padding-inline-start: var(--space-3);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink);
    pointer-events: none;
  }

  .dnd-meter-value {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    padding-inline-end: var(--space-3);
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    font-weight: 600;
    line-height: 1;
    color: var(--ink);
    pointer-events: none;
  }

  .dnd-meter-slash {
    color: var(--ink-faint);
    padding: 0 var(--space-0);
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-meter-fill {
      transition: none;
    }
  }
</style>
