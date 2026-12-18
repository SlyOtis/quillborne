<script lang="ts">
  const {
    values,
    label
  }: {
    /** The figures in order, oldest first, one point each. */
    values: number[]
    /** Reads as the accessible name of the line. */
    label: string
  } = $props()

  const most = $derived(Math.max(1, ...values))
  const step = $derived(values.length > 1 ? 100 / (values.length - 1) : 100)
  const points = $derived(values.map((value, at) => `${at * step},${30 - (value / most) * 28 - 1}`).join(' '))
  const area = $derived(`0,30 ${points} ${(values.length - 1) * step},30`)
</script>

<svg class="dnd-spark" viewBox="0 0 100 30" preserveAspectRatio="none" role="img" aria-label={label}>
  <polygon class="dnd-spark-area" points={area} />
  <polyline class="dnd-spark-line" {points} />
</svg>

<style>
  .dnd-spark {
    display: block;
    width: 100%;
    height: 1.5em;
    overflow: visible;
  }

  .dnd-spark-area {
    fill: currentColor;
    opacity: 0.16;
  }

  .dnd-spark-line {
    fill: none;
    stroke: currentColor;
    stroke-width: 1.5;
    stroke-linejoin: round;
    stroke-linecap: round;
    vector-effect: non-scaling-stroke;
  }
</style>
