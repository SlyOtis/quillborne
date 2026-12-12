<script lang="ts">
  import ResourceRoll from '$components/campaign/ResourceRoll.svelte'
  import Card from '$components/ui/Card.svelte'
</script>

<ResourceRoll kind="maps">
  {#snippet row(one, under, peek)}
    <Card title={one.title} sub={one.description} image={one.image} tags={one.tags} tone="verdigris" onclick={() => peek(one)} />
  {/snippet}
</ResourceRoll>
