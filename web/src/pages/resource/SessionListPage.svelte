<script lang="ts">
  import ResourceRoll from '$components/campaign/ResourceRoll.svelte'
  import Card from '$components/ui/Card.svelte'
  import type { Session } from '$lib/resources'
</script>

<ResourceRoll kind="sessions">
  {#snippet row(one, under, peek)}
    {@const it = one as unknown as Session}
    <Card title={one.title} sub={one.description} image={one.image} tags={one.tags} onclick={() => peek(one)}>
      <span>Session {it.number}{it.played_at ? `, ${it.played_at}` : ''}</span>
    </Card>
  {/snippet}
</ResourceRoll>
