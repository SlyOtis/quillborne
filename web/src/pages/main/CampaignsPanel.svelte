<script lang="ts">
  import Glyph from "$components/ui/Glyph.svelte";
  import { navigate } from "sly-svelte-location-router";
  import { user } from "$lib/stores/auth.store";
  import type { Campaign, Profile } from "$lib/api/types";
  import Card from "$components/ui/Card.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import { getCampaignPicture, getCampaignsQuery } from '$lib/api';
  import { getDateText } from '$lib/dates';

  const campaignList = getCampaignsQuery()

  let {
    search = '',
    profiles = {} as Record<string, Profile>
  }: {
    search?: string
    profiles?: Record<string, Profile>
  } = $props();

  let shown = $derived(campaignList.data.value.filter((entry) =>
    entry.name.toLowerCase().includes(search.toLowerCase()) ||
    entry.description.toLowerCase().includes(search.toLowerCase())
  ));

  function getMembers(campaign: Campaign) {
    return [campaign.dm_id, ...campaign.player_ids.filter((id) => id !== campaign.dm_id)].map((id) => {
      const profile = profiles[id];
      return {
        id,
        name: profile?.display_name || profile?.email || 'A player',
        image: profile?.photo_url || undefined,
        self: id === $user?.user_id
      };
    });
  }

  let pictures = $state<Record<string, string>>({});

  $effect(() => {
    const held = campaignList.data.value;
    Promise.all(held.map(async (entry) => [entry.id, await getCampaignPicture(entry.id)] as const)).then((pairs) => {
      pictures = Object.fromEntries(pairs);
    });
  });

  function openCampaign(campaignId: string) {
    navigate(`/main/campaign/${campaignId}`);
  }
</script>

{#if shown.length === 0}
  <div class="dnd-empty">
    <span class="dnd-empty-mark"><Glyph name="campaign" /></span>
    <span>No chronicle has been opened</span>
  </div>
{:else}
  <div class="dnd-cards dnd-cards-wide">
    {#each shown as entry (entry.id)}
      <Card
        layout="banner"
        title={entry.name}
        image={pictures[entry.id]}
        map
        sub="Campaign started {getDateText(entry.created_at)}"
        tone="verdigris"
        members={getMembers(entry)}
        onclick={() => openCampaign(entry.id)}
      >
        <Chip still on={entry.dm_id === $user?.user_id}>{entry.dm_id === $user?.user_id ? 'Dungeon master' : 'Player'}</Chip>
      </Card>
    {/each}
  </div>
{/if}
