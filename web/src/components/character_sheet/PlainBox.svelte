<script lang="ts">
  import Stat from "$components/ui/Stat.svelte";
  import type { GlyphName } from "$components/ui/Glyph.svelte";

  let {value = $bindable(), title, subTitle, prefix, glyph}: { value: string | number, title: string, subTitle?: string, prefix?: string, glyph?: GlyphName } = $props()
</script>

<Stat label={title} value="{prefix ?? ''}{value}" sub={subTitle} {glyph} tone="metal" frame="shield" />
