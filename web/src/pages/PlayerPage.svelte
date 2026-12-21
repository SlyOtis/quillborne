<script lang="ts">
  import { takeGuardRow } from '$lib/guard'
  import { getAssets, getCampaignPicture, getCharacters, getProfile, getSpells, postFile, putProfile, getCampaignsQuery } from '$lib/api'
  import type { Character, Profile, Spell } from '$lib/api/types'
  import { ACCESS_OWNER, ACCESS_WRITE } from '$lib/api/generated_auth'
  import { onDestroy, tick } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { getChatLog, getRollMark, getRollStats, isOwnRoll } from '$lib/chat'
  import { getDateText, getWeeklyCounts } from '$lib/dates'
  import { putQuery, query } from '$lib/navigation'
  import { marDocumentFromJson } from '@nimling/marblocks/core'
  import { marDocumentToMarkdown } from '@nimling/marblocks/formats/markdown'
  import { getAll, getSpellLevel, type Resource } from '$lib/resources'
  import { user } from '$lib/stores/auth.store'
  import { postNotice } from '$lib/stores/ui.store'
  import MediaDialog from '$components/MediaDialog.svelte'
  import PlayerSettings from '$components/PlayerSettings.svelte'
  import Card from '$components/ui/Card.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import PillTabs from '$components/ui/PillTabs.svelte'
  import Portrait from '$components/ui/Portrait.svelte'
  import Section from '$components/ui/Section.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import Spark from '$components/ui/Spark.svelte'

  const campaignList = getCampaignsQuery()

  const { route }: { route?: { params?: Record<string, string> } } = $props()

  const playerId = $derived(route?.params?.id ?? '')
  let profile = $state<Profile | null>(null)
  let characters = $state<Character[]>([])
  let pages = $state<Resource[]>([])
  let charts = $state<Resource[]>([])
  let items = $state<Resource[]>([])
  let spells = $state<Spell[]>([])
  let loading = $state(true)
  let editing = $state<'' | 'name' | 'description'>('')
  let draft = $state('')
  let field = $state<HTMLInputElement>()
  let picking = $state(false)

  const { chatStore, unsubscribeChat } = getChatLog()
  onDestroy(unsubscribeChat)

  const name = $derived(profile?.display_name || profile?.email || 'A player')
  const runs = $derived(campaignList.data.value.filter((one) => one.dm_id === playerId))
  const plays = $derived(campaignList.data.value.filter((one) => one.player_ids.includes(playerId)))
  const campaigns = $derived([...runs, ...plays.filter((one) => !runs.includes(one))])
  let pictures = $state<Record<string, string>>({})

  $effect(() => {
    const held = campaigns
    let live = true
    void Promise.all(held.map(async (one) => [one.id, await getCampaignPicture(one.id)] as const)).then((pairs) => {
      if (live) pictures = Object.fromEntries(pairs)
    })
    return () => {
      live = false
    }
  })
  const writable = $derived(Boolean((profile?.access?.access ?? 0) & (ACCESS_WRITE | ACCESS_OWNER)))
  const tab = $derived(writable && $query.get('tab') === 'settings' ? 'settings' : 'content')
  const rolls = $derived(getRollStats($chatStore, name))
  const thrown = $derived($chatStore.flatMap((item) => (item.type === 'roll' && isOwnRoll(item.data, name) ? [item] : [])))
  const stats = $derived<{ label: string; value: number; tone: 'metal' | 'ember' | 'verdigris'; moments?: (string | Date)[] }[]>([
    { label: 'Characters', value: characters.length, tone: 'ember', moments: characters.map((one) => one.metadata.created_at) },
    { label: 'Campaigns played', value: plays.length, tone: 'verdigris', moments: plays.map((one) => one.created_at) },
    { label: 'Campaigns run', value: runs.length, tone: 'verdigris', moments: runs.map((one) => one.created_at) },
    { label: 'Pages written', value: pages.length, tone: 'metal', moments: pages.flatMap((one) => (one.created_at ? [one.created_at] : [])) },
    { label: 'Maps', value: charts.length, tone: 'verdigris', moments: charts.flatMap((one) => (one.created_at ? [one.created_at] : [])) },
    { label: 'Items made', value: items.length, tone: 'ember', moments: items.flatMap((one) => (one.created_at ? [one.created_at] : [])) },
    { label: 'Spells made', value: spells.length, tone: 'metal', moments: spells.map((one) => one.created_at) },
    { label: 'Rolls', value: rolls.entries, tone: 'metal', moments: thrown.map((one) => one.createdAt) },
    { label: 'Natural 20s', value: rolls.crits, tone: 'ember', moments: thrown.filter((one) => one.type === 'roll' && getRollMark(one.data) === 'crit').map((one) => one.createdAt) },
    { label: 'Friends', value: profile?.friends?.length ?? 0, tone: 'verdigris' }
  ])

  function getSpellLine(spell: Spell): string {
    const text = spell.description ? marDocumentToMarkdown(marDocumentFromJson(spell.description)) : ''
    return text.replace(/[#*_>`]/g, '').split('\n').map((line) => line.trim()).find(Boolean) ?? ''
  }

  function count(amount: number, one: string, many: string): string {
    return `${amount} ${amount === 1 ? one : many}`
  }

  $effect(() => {
    const id = playerId
    if (!id) return
    loading = true
    const owner = { at: 'user' as const, id }
    const guarded = takeGuardRow<Profile>(`profile/${id}`)
    void Promise.all([
      guarded ? Promise.resolve(guarded) : getProfile(id, { access: true }),
      getCharacters(id),
      getAll(owner, 'entries').catch(() => []),
      getAll(owner, 'maps').catch(() => []),
      getAll(owner, 'items').catch(() => []),
      getSpells({ user_id: id, homebrew: true }).catch(() => [])
    ])
      .then(([held, roll, written, drawn, made, cast]) => {
        profile = held
        characters = roll
        pages = written
        charts = drawn
        items = made
        spells = cast
      })
      .catch(() => {
        profile = null
        characters = []
      })
      .finally(() => {
        loading = false
      })
  })

  async function startEditing(what: 'name' | 'description') {
    if (!writable) return
    draft = (what === 'name' ? profile?.display_name : profile?.description) ?? ''
    editing = what
    await tick()
    field?.focus()
    field?.select()
  }

  async function putEdit() {
    const what = editing
    if (!what) return
    editing = ''
    const next = draft.trim()
    if (!profile) return
    if (what === 'name' && (!next || next === profile.display_name)) return
    if (what === 'description' && next === (profile.description ?? '')) return
    const change = what === 'name' ? { display_name: next } : { description: next }
    try {
      await putProfile(change)
      profile = { ...profile, ...change }
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    }
  }

  function onEditKey(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault()
      void putEdit()
    } else if (event.key === 'Escape') {
      event.preventDefault()
      editing = ''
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

{#snippet editor(label: string)}
  <input
    bind:this={field}
    bind:value={draft}
    class="player-hero-naming player-hero-naming-{editing}"
    type="text"
    maxlength={editing === 'name' ? 80 : 280}
    aria-label={label}
    onkeydown={onEditKey}
    onblur={putEdit}
  />
{/snippet}

{#snippet kindActs(kind: string, made?: string, list?: string)}
  {#if made && writable}
    <IconBtn title="Make a new {kind}" onclick={() => navigate(made)}><Glyph name="add" /></IconBtn>
  {/if}
  {#if list}
    <IconBtn title="Open the {kind} list" onclick={() => navigate(list)}><Glyph name="forward" /></IconBtn>
  {/if}
{/snippet}

{#snippet resources(title: string, rows: Resource[], empty: string, open?: (one: Resource) => void, list?: string, corner?: 'knot')}
  <Section {title} note={count(rows.length, 'kept', 'kept')} peek>
    {#snippet actions()}{@render kindActs(title.toLowerCase(), undefined, list)}{/snippet}
        {#if rows.length === 0}
      <p class="player-note">{empty}</p>
    {:else}
      <div class="dnd-cards" class:dnd-cards-wide={corner === 'knot'}>
        {#each rows as one (one.id)}
          <Card title={one.title} sub={one.description} image={one.image || undefined} tone={corner ? 'ember' : 'metal'} {corner} onclick={open ? () => open(one) : undefined} />
        {/each}
      </div>
    {/if}
  </Section>
{/snippet}

<Shell {loading} drawers title={name} width="wide">
  <div class="player-grid">
    <section class="player-hero dnd-map" aria-label="Player">
      <div class="player-hero-word">
        <div class="player-hero-line">
          <p class="dnd-label player-hero-eyebrow">Player</p>
          {#if writable}
            <IconBtn title="Settings" tone="ink" active={tab === 'settings'} onclick={() => putQuery({ tab: 'settings' }, 'push')}><Glyph name="gear" /></IconBtn>
          {/if}
        </div>
        {#if editing === 'name'}
          {@render editor('Your name')}
        {:else if writable}
          <button type="button" class="player-hero-press" title="Edit your name" onclick={() => startEditing('name')}>
            <h1 class="player-hero-name">{name}</h1>
          </button>
        {:else}
          <h1 class="player-hero-name">{name}</h1>
        {/if}
        {#if editing === 'description'}
          {@render editor('About you')}
        {:else if writable}
          <button type="button" class="player-hero-press" title="Edit what you say about yourself" onclick={() => startEditing('description')}>
            <p class="player-hero-about" class:player-hero-about-empty={!profile?.description}>{profile?.description || 'Say something about yourself'}</p>
          </button>
        {:else if profile?.description}
          <p class="player-hero-about">{profile.description}</p>
        {/if}
        <p class="player-hero-note">
          {count(characters.length, 'character', 'characters')}, {count(campaigns.length, 'campaign', 'campaigns')}.
          {#if profile?.created_at}Member since {getDateText(profile.created_at)}.{/if}
        </p>
        <div class="player-stats" aria-label="What they have done">
          {#each stats as one (one.label)}
            <div class="player-stat player-stat-{one.tone}">
              <span class="player-stat-value">{one.value}</span>
              <span class="player-stat-label">{one.label}</span>
              {#if one.moments}<span class="player-stat-spark"><Spark values={getWeeklyCounts(one.moments, 12)} label="{one.label} over the last twelve weeks" /></span>{/if}
            </div>
          {/each}
        </div>
      </div>
      <div class="player-hero-face">
        {#if writable}
          <button type="button" class="player-hero-picture" title="Change your picture" onclick={() => (picking = true)}>
            <Portrait src={profile?.photo_url} alt={name} frame="shield" size="fill" initial={name.charAt(0)} />
          </button>
        {:else}
          <Portrait src={profile?.photo_url} alt={name} frame="shield" size="fill" initial={name.charAt(0)} />
        {/if}
      </div>
    </section>

    {#if writable}
      <PillTabs
        value={tab}
        options={[{ value: 'content', label: 'Taken part in' }, { value: 'settings', label: 'Settings' }]}
        name="player"
        onchange={(next) => putQuery({ tab: next === 'settings' ? 'settings' : null }, 'push')}
      />
    {/if}

    {#if tab === 'settings'}
      <PlayerSettings />
    {:else}
      <Section title="Characters" note="{characters.length} on the roll" peek>
        {#snippet actions()}{@render kindActs('character', '/main/create/character')}{/snippet}
                {#if characters.length === 0}
          <p class="player-note">No character of theirs is open to you.</p>
        {:else}
          <div class="dnd-cards dnd-cards-tiles">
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

      <Section title="Campaigns" note="{runs.length} run, {plays.length} played" peek>
        {#snippet actions()}{@render kindActs('campaign', '/main/create/campaign')}{/snippet}
        {#if campaigns.length === 0}
          <p class="player-note">No table of theirs is open to you.</p>
        {:else}
          <div class="dnd-cards">
            {#each campaigns as one (one.id)}
              <Card title={one.name} sub={one.dm_id === playerId ? 'Dungeon master' : 'Player'} image={pictures[one.id] || undefined} map tone="verdigris" onclick={() => navigate(`/main/campaign/${one.id}`)} />
            {/each}
          </div>
        {/if}
      </Section>

      {@render resources('Scribe pages', pages, 'No page of theirs is open to you.', (one) => navigate(`/main/scribe/${one.id}`), `/main/scribe?player=${playerId}`)}
      {@render resources('Maps', charts, 'No map of theirs is open to you.')}
      {@render resources('Items', items, 'No item of theirs is open to you.', undefined, undefined, 'knot')}

      <Section title="Spells" note={count(spells.length, 'spell made', 'spells made')} peek>
        {#snippet actions()}{@render kindActs('spell', '/main/spells/new', `/main/spells?player=${playerId}`)}{/snippet}
                {#if spells.length === 0}
          <p class="player-note">No spell of their own making is open to you.</p>
        {:else}
          <div class="dnd-cards dnd-cards-wide">
            {#each spells as one (one.id)}
              <Card
                title={one.name}
                sub="{getSpellLevel(one.level)}{one.school ? `, ${one.school}` : ''}"
                tone="metal"
                corner="rune"
                onclick={() => navigate(`/main/spells/${one.id}`)}
              >
                <span>{one.casting_time}, {one.range_area}</span>
                <span>{[one.components.join(', '), one.duration].filter(Boolean).join(', ')}</span>
                {#if one.is_concentration || one.is_ritual}
                  <span>{[one.is_concentration ? 'Concentration' : '', one.is_ritual ? 'Ritual' : ''].filter(Boolean).join(', ')}</span>
                {/if}
                {#if getSpellLine(one)}<span class="player-spell-line">{getSpellLine(one)}</span>{/if}
              </Card>
            {/each}
          </div>
        {/if}
      </Section>
    {/if}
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
    container: player-word / inline-size;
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

  .player-hero-press {
    display: block;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: text;
  }

  .player-hero-press:hover .player-hero-name,
  .player-hero-press:hover .player-hero-about {
    color: var(--metal-bright);
  }

  .player-hero-press:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .player-hero-about {
    margin: 0;
    font-size: var(--text-md);
    color: var(--ink-dim);
    overflow-wrap: anywhere;
  }

  .player-hero-about-empty {
    color: var(--ink-faint);
    font-style: italic;
  }

  .player-hero-naming-name {
    font-size: var(--text-3xl);
  }

  .player-hero-naming-description {
    font-family: var(--font-body);
    font-size: var(--text-md);
    font-weight: 400;
  }

  .player-stats {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-2) var(--space-3);
    margin-block-start: var(--space-2);
  }

  @container player-word (min-width: 24rem) {
    .player-stats {
      grid-template-columns: repeat(5, minmax(0, 1fr));
    }
  }

  @container player-word (min-width: 48rem) {
    .player-stats {
      grid-template-columns: repeat(10, minmax(0, 1fr));
    }
  }

  .player-stat {
    --player-stat-tone: var(--metal);
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    min-width: 0;
  }

  .player-stat-ember {
    --player-stat-tone: var(--ember);
  }

  .player-stat-verdigris {
    --player-stat-tone: var(--verdigris);
  }

  .player-stat-value {
    font-family: var(--font-figures);
    font-size: var(--text-lg);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1.1;
    color: var(--player-stat-tone);
  }

  .player-stat-label {
    font-size: var(--text-xs);
    line-height: 1.2;
    color: var(--ink-faint);
  }

  .player-stat-spark {
    display: flex;
    margin-block-start: var(--space-0);
    font-size: var(--text-xs);
    color: var(--player-stat-tone);
  }

  .player-hero-picture {
    display: flex;
    block-size: 100%;
    padding: 0;
    border: none;
    background: none;
    cursor: pointer;
    transition: filter var(--speed) var(--ease);
  }

  .player-hero-picture:hover,
  .player-hero-picture:focus-visible {
    filter: drop-shadow(0 0 var(--space-1) color-mix(in srgb, var(--metal) 70%, transparent)) drop-shadow(0 0 var(--space-2) color-mix(in srgb, var(--metal) 35%, transparent));
  }

  .player-hero-picture:focus-visible {
    outline: none;
  }

  .player-spell-line {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
    color: var(--ink-faint);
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
