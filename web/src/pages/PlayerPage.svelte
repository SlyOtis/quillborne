<script lang="ts">
  import { getAssets, getCharacters, getProfile, postFile, putProfile } from '$lib/api'
  import type { Character, Profile } from '$lib/api/types'
  import { ACCESS_OWNER, ACCESS_WRITE } from '$lib/api/generated_auth'
  import { tick } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { user } from '$lib/stores/auth.store'
  import { userCampaigns } from '$lib/stores/campaign.store'
  import { postNotice } from '$lib/stores/ui.store'
  import MediaDialog from '$components/MediaDialog.svelte'
  import Card from '$components/ui/Card.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Portrait from '$components/ui/Portrait.svelte'
  import Section from '$components/ui/Section.svelte'
  import Shell from '$components/ui/Shell.svelte'

  const { route }: { route?: { params?: Record<string, string> } } = $props()

  const playerId = $derived(route?.params?.id ?? '')
  let profile = $state<Profile | null>(null)
  let characters = $state<Character[]>([])
  let loading = $state(true)
  let naming = $state(false)
  let draft = $state('')
  let field = $state<HTMLInputElement>()
  let picking = $state(false)

  const name = $derived(profile?.display_name || profile?.email || 'A player')
  const shared = $derived($userCampaigns.filter((one) => one.dm_id === playerId || one.player_ids.includes(playerId)))
  const writable = $derived(Boolean((profile?.access?.access ?? 0) & (ACCESS_WRITE | ACCESS_OWNER)))

  $effect(() => {
    const id = playerId
    if (!id) return
    loading = true
    void Promise.all([getProfile(id, { access: true }), getCharacters(id)])
      .then(([held, roll]) => {
        profile = held
        characters = roll
      })
      .catch(() => {
        profile = null
        characters = []
      })
      .finally(() => {
        loading = false
      })
  })

  async function startNaming() {
    draft = profile?.display_name ?? ''
    naming = true
    await tick()
    field?.focus()
    field?.select()
  }

  async function putName() {
    if (!naming) return
    naming = false
    const next = draft.trim()
    if (!profile || !next || next === profile.display_name) return
    try {
      await putProfile({ display_name: next })
      profile = { ...profile, display_name: next }
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    }
  }

  function onNameKey(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault()
      void putName()
    } else if (event.key === 'Escape') {
      event.preventDefault()
      naming = false
    }
  }

  async function putPhoto(url: string) {
    if (!profile || url === profile.photo_url) return
    try {
      await putProfile({ photo_url: url })
      profile = { ...profile, photo_url: url }
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    }
  }
</script>

<Shell drawers title={name} width="wide">
  <div class="player-grid">
    <section class="player-hero" aria-label="Player">
      <div class="player-hero-word">
        <p class="dnd-label player-hero-eyebrow">Player</p>
        {#if naming}
          <input
            bind:this={field}
            bind:value={draft}
            class="player-hero-name player-hero-naming"
            type="text"
            maxlength="80"
            aria-label="Your name"
            onkeydown={onNameKey}
            onblur={putName}
          />
        {:else}
          <div class="player-hero-line">
            <h1 class="player-hero-name">{name}</h1>
            {#if writable}
              <IconBtn title="Edit your name" tone="ink" onclick={startNaming}><Glyph name="edit" size="sm" /></IconBtn>
            {/if}
          </div>
        {/if}
        <p class="player-hero-note">{characters.length} characters, {shared.length} campaigns.</p>
      </div>
      <div class="player-hero-face">
        <Portrait src={profile?.photo_url} alt={name} frame="shield" size="fill" initial={name.charAt(0)} />
        {#if writable}
          <IconBtn title="Change your picture" tone="ink" onclick={() => (picking = true)}><Glyph name="picture" size="sm" /></IconBtn>
        {/if}
      </div>
    </section>

    <Section title="Characters" note="{characters.length} on the roll" count={characters.length} seat="calc(var(--space-8) * 2)">
      {#if loading}
        <div class="dnd-loading"><span class="dnd-spinner"></span></div>
      {:else if characters.length === 0}
        <p class="player-note">No character of theirs is open to you.</p>
      {:else}
        <div class="player-tiles">
          {#each characters as entry (entry.id)}
            {@const mine = entry.user_id === $user?.user_id}
            <Card
              layout="tile"
              frame={mine ? 'heavy' : 'thin'}
              title={entry.metadata.name}
              sub="Level {entry.metadata.level} {entry.metadata.race} {entry.metadata.class}"
              image={entry.character?.info?.imageUrl}
              badge={String(entry.metadata.level)}
              tone={mine ? 'ember' : 'metal'}
              onclick={() => navigate(`/main/character/${entry.id}`)}
            >
              <span>HP {entry.character?.info?.hp?.current ?? 0}/{entry.character?.info?.hp?.max ?? 0}</span>
              <span>AC {entry.character?.info?.ac ?? 10}</span>
            </Card>
          {/each}
        </div>
      {/if}
    </Section>
  </div>
</Shell>

{#if picking}
  <MediaDialog
    kind="image"
    current={profile?.photo_url}
    getAssets={(query, kind) => getAssets(query, kind, { kind: 'user' })}
    uploadFile={(file) => postFile(file, { kind: 'user' })}
    onclose={(asset) => {
      picking = false
      if (asset) void putPhoto(asset.url)
    }}
  />
{/if}

<style>
  .player-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    row-gap: var(--space-6);
    min-width: 0;
  }

  .player-hero {
    --player-face: calc(var(--space-8) * 2.5);
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--space-5);
    min-width: 0;
    padding: clamp(var(--space-5), 4cqi, var(--space-7));
    border-radius: var(--radius-xl);
    background: var(--ground-raised);
  }

  .player-hero-word {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
  }

  .player-hero-eyebrow {
    margin: 0;
  }

  .player-hero-line {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .player-hero-name {
    font-size: var(--text-3xl);
    line-height: 1.05;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .player-hero-naming {
    width: 100%;
    margin: 0;
    padding: 0;
    border: none;
    border-bottom: var(--border-hair) solid var(--metal);
    background: none;
    color: var(--ink);
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-weight: 600;
  }

  .player-hero-naming:focus {
    outline: none;
  }

  .player-hero-note {
    margin: 0;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .player-hero-face {
    display: flex;
    align-items: end;
    gap: var(--space-2);
    justify-content: end;
    min-width: 0;
    block-size: var(--player-face);
  }

  .player-tiles {
    --section-gap: var(--space-4);
    --section-cols: max(1, round(down, (100cqi + var(--space-4)) / (9rem + var(--space-4)), 1));
    --section-row: calc((100cqi + var(--space-4)) / var(--section-cols) * 1.25 + var(--space-8) * 2.25);
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(9rem, 100%), 1fr));
    gap: var(--space-4);
    min-width: 0;
  }

  .player-tiles :global(.dnd-card-tile) {
    width: auto;
  }

  .player-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  @container page (max-width: 36rem) {
    .player-hero {
      --player-face: calc(var(--space-8) * 1.5);
    }
  }
</style>
