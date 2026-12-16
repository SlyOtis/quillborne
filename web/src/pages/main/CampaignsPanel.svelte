<script lang="ts">
  import Glyph from "$components/ui/Glyph.svelte";
  import { navigate } from "sly-svelte-location-router";
  import { campaignPresence, getCampaignPresence, userCampaigns } from "$lib/stores/campaign.store";
  import { user } from "$lib/stores/auth.store";
  import type { Campaign, Profile } from "$lib/api/types";
  import Card from "$components/ui/Card.svelte";
  import { getCampaignPicture } from '$lib/api';
  import { getDateText } from '$lib/dates';

  let {
    loading = false,
    search = '',
    profiles = {} as Record<string, Profile>
  }: {
    loading?: boolean
    search?: string
    profiles?: Record<string, Profile>
  } = $props();

  let shown = $derived($userCampaigns.filter((entry) =>
    entry.name.toLowerCase().includes(search.toLowerCase()) ||
    entry.description.toLowerCase().includes(search.toLowerCase())
  ));

  function getMembers(campaign: Campaign) {
    const online = $campaignPresence[campaign.id];
    return [campaign.dm_id, ...campaign.player_ids.filter((id) => id !== campaign.dm_id)].map((id) => {
      const profile = profiles[id];
      return {
        id,
        name: profile?.display_name || profile?.email || 'A player',
        image: profile?.photo_url || undefined,
        self: id === $user?.user_id,
        online: online ? online.includes(id) : undefined
      };
    });
  }

  const campaignIds = $derived($userCampaigns.map((entry) => entry.id).join(" "));

  $effect(() => {
    if (!campaignIds) return;
    const stops = campaignIds.split(" ").map((campaignId) => getCampaignPresence(campaignId));
    return () => stops.forEach((stop) => stop());
  });

  let pictures = $state<Record<string, string>>({});

  $effect(() => {
    const held = $userCampaigns;
    Promise.all(held.map(async (entry) => [entry.id, await getCampaignPicture(entry.id)] as const)).then((pairs) => {
      pictures = Object.fromEntries(pairs);
    });
  });

  function openCampaign(campaignId: string) {
    navigate(`/main/campaign/${campaignId}`);
  }
</script>

{#if loading}
  <div class="dnd-loading"><span class="dnd-spinner"></span></div>
{:else if shown.length === 0}
  <div class="dnd-empty">
    <span class="dnd-empty-mark"><Glyph name="campaign" /></span>
    <span>No chronicle has been opened</span>
  </div>
{:else}
  <div class="camps-band">
    {#each shown as entry (entry.id)}
      <Card
        title={entry.name}
        image={pictures[entry.id]}
        sub="Campaign started {getDateText(entry.created_at)}"
        tone="verdigris"
        members={getMembers(entry)}
        onclick={() => openCampaign(entry.id)}
      >
        <span class="camps-role" class:camps-role-dm={entry.dm_id === $user?.user_id}>{entry.dm_id === $user?.user_id ? 'Dungeon master' : 'Player'}</span>
      </Card>
    {/each}
  </div>
{/if}

<style>
  .camps-band {
    --camps-seat: calc(var(--space-8) * 4);
    --section-gap: var(--space-4);
    --section-cols: max(1, round(down, (100cqi + var(--space-4)) / (var(--camps-seat) + var(--space-4)), 1));
    --section-row: calc(var(--space-8) * 2.75);
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(var(--camps-seat), 100%), 1fr));
    gap: var(--space-4);
    min-width: 0;
  }

  .camps-role {
    align-self: flex-start;
    margin-block-start: var(--space-2);
    padding: var(--space-0) var(--space-3);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink-dim);
  }

  .camps-role-dm {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }
</style>
