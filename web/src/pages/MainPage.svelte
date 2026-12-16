<script lang="ts">
  import { getCampaignPicture, getCampaigns, getCharacters, getProfiles } from '$lib/api'
  import type { Profile } from '$lib/api/types'
  import { getTheme, setTheme } from "$lib/dialogs/theme";
  import { onMount, setContext, onDestroy } from "svelte";
  import { getCharacterStore } from "$lib/engine";
  import type { CharacterContext } from "$lib/types";
  import { sidebarStore } from "$lib/navigation";
  import { uiStore, anyDialogOpen, postNotice } from "$lib/stores/ui.store";
  import { getRecentFirst, userCharacters } from "$lib/stores/character.store";
  import { userCampaigns } from "$lib/stores/campaign.store";
  import { userProfile, userDetails } from "$lib/stores/auth.store";
  import { navigate } from "sly-svelte-location-router";
  import CharactersPanel from "./main/CharactersPanel.svelte";
  import CampaignsPanel from "./main/CampaignsPanel.svelte";
  import FriendsPanel from "./main/FriendsPanel.svelte";
  import FriendDialog from "$components/FriendDialog.svelte";
  import Portrait from "$components/ui/Portrait.svelte";
  import Section from "$components/ui/Section.svelte";
  import Shell from "$components/ui/Shell.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Button from "$components/ui/Button.svelte";

  const {unsubscribe, ...chStore} = getCharacterStore('local')
  const unsubscribeSidebar = sidebarStore.subscribe(() => {});

  setContext<CharacterContext>('character', chStore);
  setContext('sidebar', sidebarStore)
  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen;
    },
    setDialogState: uiStore.setDialogState
  });

  let loading = $state(true);
  let campaignSearch = $state('');
  let characterSearch = $state('');
  let profiles = $state<Record<string, Profile>>({});

  const name = $derived($userDetails?.display_name || $userProfile?.display_name || 'Adventurer');
  const newestCharacter = $derived(getRecentFirst($userCharacters, $userProfile?.preferences?.recent_characters ?? [])[0] ?? null);
  const heroCampaign = $derived($userCampaigns.find((one) => one.id === newestCharacter?.owner_id) ?? $userCampaigns[0] ?? null);
  const heroCharacter = $derived(newestCharacter && newestCharacter.owner_id === heroCampaign?.id ? newestCharacter : null);

  let heroPicture = $state('');
  let friends = $state<Profile[]>([]);
  let friendsLoading = $state(true);
  let addingFriend = $state(false);

  $effect(() => {
    const id = heroCampaign?.id;
    heroPicture = '';
    if (!id) return;
    getCampaignPicture(id).then((picture) => {
      if (heroCampaign?.id === id) heroPicture = picture;
    });
  });

  $effect(() => {
    const ids = $userProfile?.friends ?? [];
    friendsLoading = true;
    getProfiles(ids)
      .then((known) => friends = known)
      .finally(() => friendsLoading = false);
  });

  onMount(async () => {
    setTheme(getTheme());

    try {
      const [characters, campaigns] = await Promise.all([
        getCharacters(),
        getCampaigns()
      ]);
      userCharacters.set(characters);
      userCampaigns.set(campaigns);
      const holders = await getProfiles(campaigns.flatMap((one) => [one.dm_id, ...one.player_ids]));
      profiles = Object.fromEntries(holders.map((one) => [one.user_id, one]));
    } catch (err) {
      postNotice(err instanceof Error ? err.message : 'The archive did not answer');
    } finally {
      loading = false;
    }
  });

  onDestroy(() => {
    unsubscribe();
    unsubscribeSidebar();
  });

  function createCharacter() {
    navigate('/main/create/character');
  }

  function createCampaign() {
    navigate('/main/create/campaign');
  }
</script>

<Shell drawers title="Hearth" width="wide">
  <div class="hall-grid">
    <header class="hall-hero">
      <div class="hall-hero-word dnd-enter">
        <p class="dnd-label">The hearth is lit</p>
        <h1 class="hall-hero-name">Welcome back, <span class="dnd-flourish">{name}</span></h1>
        <p class="hall-hero-lede">Quillborne keeps your table in one place: the character sheets, the campaigns, the maps and the vessels you sail, read and played together. Each player signs in with Samna Auth, and the claims they hold decide what they see, so what the dungeon master keeps to themselves stays theirs. New things land on the table often; <a href="/main/changelog">see what is new</a>.</p>
        <p class="hall-hero-note">{$userCharacters.length} characters and {$userCampaigns.length} campaigns at your table.</p>
      </div>
    </header>

    {#if heroCampaign}
      <section class="hall-feature" aria-label="Featured campaign">
        <a class="hall-feature-picture dnd-map dnd-map-full" href="/main/campaign/{heroCampaign.id}" tabindex="-1" aria-hidden="true">
          {#if heroPicture}
            <Portrait src={heroPicture} alt="" frame="square" size="fill" />
          {:else}
            <span class="hall-feature-initial">{heroCampaign.name.charAt(0)}</span>
          {/if}
        </a>
        <div class="hall-feature-body">
          <p class="dnd-label">{heroCharacter ? 'Where you left off' : 'Your campaign'}</p>
          <h2 class="hall-feature-name"><a href="/main/campaign/{heroCampaign.id}">{heroCampaign.name}</a></h2>
          {#if heroCampaign.description}
            <p class="hall-feature-lede">{heroCampaign.description}</p>
          {/if}
          <p class="hall-feature-facts">
            <span>{heroCampaign.player_ids.length} {heroCampaign.player_ids.length === 1 ? 'player' : 'players'}</span>
            <span>{heroCampaign.character_ids.length} {heroCampaign.character_ids.length === 1 ? 'character' : 'characters'}</span>
          </p>
          <div class="hall-feature-acts">
            <Button variant="primary" size="sm" onclick={() => navigate(`/main/campaign/${heroCampaign.id}`)}>Open campaign</Button>
            {#if heroCharacter}
              <button type="button" class="hall-feature-who" onclick={() => navigate(`/main/character/${heroCharacter.id}`)}>
                <span class="hall-feature-face"><Portrait src={heroCharacter.character.info?.imageUrl} alt="" frame="round" size="fill" initial={heroCharacter.metadata.name.charAt(0)} /></span>
                <span>Continue as {heroCharacter.metadata.name}</span>
              </button>
            {/if}
          </div>
        </div>
      </section>
    {/if}

    <Section title="Campaigns" note={String($userCampaigns.length)} count={$userCampaigns.length}>
      {#snippet actions()}
        <Button variant="ghost" size="sm" title="Raise a new campaign" onclick={createCampaign}><Glyph name="campaign" size="sm" /> New campaign</Button>
      {/snippet}
      <CampaignsPanel {loading} search={campaignSearch} {profiles} />
    </Section>

    <Section title="Characters" note={String($userCharacters.length)} count={$userCharacters.length}>
      {#snippet actions()}
        <Button variant="ghost" size="sm" title="Forge a new character" onclick={createCharacter}><Glyph name="character" size="sm" /> New character</Button>
      {/snippet}
      <CharactersPanel {loading} search={characterSearch} />
    </Section>

    <Section title="Friends" note={String(friends.length)}>
      {#snippet actions()}
        <Button variant="ghost" size="sm" title="Add a friend by email" onclick={() => (addingFriend = true)}><Glyph name="add" size="sm" /> Add friend</Button>
      {/snippet}
      <FriendsPanel loading={friendsLoading} bind:friends />
    </Section>
  </div>
</Shell>

<FriendDialog bind:isOpen={addingFriend} bind:friends />

<style>
  .hall-grid {
    --hall-feature-picture: clamp(calc(var(--space-8) * 2), 28%, calc(var(--space-8) * 3.5));
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    row-gap: var(--space-7);
    min-width: 0;
    padding-block: var(--space-5) var(--space-7);
  }

  .hall-hero {
    min-width: 0;
    padding-block-end: var(--space-5);
    background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
  }

  .hall-hero-word {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
  }

  .hall-hero-word > p {
    margin: 0;
  }

  .hall-hero-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-3xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.1;
    color: var(--ink);
    overflow-wrap: anywhere;
  }

  .hall-hero-lede {
    max-width: var(--size-read-max);
    font-family: var(--font-prose);
    font-size: var(--text-lg);
    line-height: 1.6;
    color: var(--ink);
  }

  .hall-hero-lede a {
    color: var(--metal-bright);
    text-decoration: underline;
    text-underline-offset: 0.2em;
  }

  .hall-hero-note {
    margin: 0;
    font-size: var(--text-md);
    color: var(--ink-dim);
  }

  .hall-feature {
    display: grid;
    grid-template-columns: var(--hall-feature-picture) minmax(0, 1fr);
    gap: var(--space-5);
    min-width: 0;
    padding: var(--space-4);
    background: var(--ground-raised);
    border-radius: var(--radius-xl);
  }

  .hall-feature-picture {
    display: flex;
    aspect-ratio: 4 / 3;
    min-width: 0;
    overflow: hidden;
    border-radius: var(--radius-lg);
    background: var(--ground-lift);
  }

  .hall-feature-initial {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    min-width: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-3xl);
    font-weight: 600;
    color: var(--metal-bright);
  }

  .hall-feature-body {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-2) var(--space-3);
  }

  .hall-feature-body > p {
    margin: 0;
  }

  .hall-feature-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.15;
  }

  .hall-feature-name a {
    color: var(--ink);
  }

  .hall-feature-name a:hover {
    color: var(--metal-bright);
  }

  .hall-feature-lede {
    max-width: var(--size-read-max);
    font-size: var(--text-sm);
    line-height: 1.55;
    color: var(--ink-dim);
  }

  .hall-feature-facts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-4);
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .hall-feature-acts {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
    margin-block-start: var(--space-3);
  }

  .hall-feature-who {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-block-size: 2.25rem;
    padding: var(--space-1) var(--space-4) var(--space-1) var(--space-1);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    color: var(--ink);
    font: inherit;
    font-size: var(--text-sm);
    font-weight: 600;
    cursor: pointer;
    transition: background var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .hall-feature-who:hover {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }

  .hall-feature-who:active {
    transform: scale(0.98);
  }

  .hall-feature-face {
    display: flex;
    width: 1.75rem;
    height: 1.75rem;
    overflow: hidden;
    border-radius: var(--radius-pill);
  }

  @container page (max-width: 640px) {
    .hall-grid {
      row-gap: var(--space-6);
    }

    .hall-feature {
      grid-template-columns: minmax(0, 1fr);
    }

    .hall-feature-picture {
      aspect-ratio: 16 / 9;
    }

    .hall-feature-body {
      padding: 0 var(--space-1) var(--space-1);
    }
  }
</style>
