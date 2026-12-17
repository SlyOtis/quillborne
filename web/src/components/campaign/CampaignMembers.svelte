<script lang="ts">
  import { deleteCampaign, deleteCampaignCharacter, deleteCampaignPlayer, getCampaign, getCampaignId, getCharacters, getProfiles, postCampaignCharacter, postCampaignPlayer, putCampaign } from '$lib/api'
  import type { Campaign, CampaignSettings, Character, Profile } from '$lib/api/types'
  import { navigate } from 'sly-svelte-location-router'
  import { deleteResources } from '$lib/resources'
  import { user, userProfile } from '$lib/stores/auth.store'
  import { userCampaigns } from '$lib/stores/campaign.store'
  import BaseDialog from '$components/BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Card from '$components/ui/Card.svelte'
  import Field from '$components/ui/Field.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import Section from '$components/ui/Section.svelte'

  let {
    campaign = $bindable(),
    characters,
    npcs,
    onnpc,
    onchange
  }: {
    /** The campaign the table is gathered around, rewritten as it is saved. */
    campaign: Campaign
    /** The character sheets brought to the campaign. */
    characters: Character[]
    /** The NPC sheets the campaign keeps. */
    npcs: Character[]
    /** Starts a new NPC in the campaign. */
    onnpc: () => void
    /** Runs after the roll of characters changed so the page reads it back. */
    onchange: () => Promise<void>
  } = $props()

  const EXPERIENCE: CampaignSettings['experience_mode'][] = ['milestone', 'individual', 'shared']
  const ANSWERS = [
    { value: 'true', label: 'Yes' },
    { value: 'false', label: 'No' }
  ]

  let players = $state<Profile[]>([])
  let mine = $state<Character[]>([])
  let invite = $state('')
  let bring = $state('')
  let name = $state('')
  let description = $state('')
  let settings = $state<CampaignSettings>({
    allow_character_editing: true,
    share_character_sheets: true,
    private_notes: true,
    experience_mode: 'milestone'
  })
  let busy = $state(false)
  let error = $state<string | null>(null)
  let dropOpen = $state(false)
  let seating = $state(false)
  let bringing = $state(false)
  let read = $state('')

  const isDm = $derived(Boolean($user && campaign.dm_id === $user.user_id))

  function ownerOf(userId: string): string {
    const found = players.find((one) => one.user_id === userId)
    return found ? found.display_name || found.email : 'Another player'
  }
  const free = $derived(mine.filter((entry) => !getCampaignId(entry, $userProfile)))
  const changed = $derived(
    name.trim() !== campaign.name ||
      description.trim() !== campaign.description ||
      JSON.stringify(settings) !== JSON.stringify(campaign.settings)
  )

  $effect(() => {
    const now = `${campaign.id}/${campaign.player_ids.join()}`
    if (now === read) return
    read = now
    name = campaign.name
    description = campaign.description
    settings = { ...campaign.settings }
    void fill()
  })

  async function fill() {
    const [profiles, roll] = await Promise.all([
      getProfiles([campaign.dm_id, ...campaign.player_ids]),
      getCharacters()
    ])
    players = profiles
    mine = roll
  }

  async function write(task: () => Promise<void>) {
    busy = true
    error = null
    try {
      await task()
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function reread() {
    const found = await getCampaign(campaign.id)
    if (found) campaign = found
    userCampaigns.update((all) => all.map((entry) => (entry.id === campaign.id ? campaign : entry)))
  }

  function save() {
    const fields = { name: name.trim(), description: description.trim(), settings: { ...settings } }
    void write(async () => {
      await putCampaign(campaign.id, fields)
      await reread()
    })
  }

  function archive() {
    const is_active = !campaign.is_active
    void write(async () => {
      await putCampaign(campaign.id, { is_active })
      await reread()
    })
  }

  function addPlayer() {
    const wanted = invite.trim()
    if (!wanted) return
    void write(async () => {
      await postCampaignPlayer(campaign.id, wanted)
      invite = ''
      seating = false
      await reread()
    })
  }

  function dropPlayer(userId: string) {
    void write(async () => {
      await deleteCampaignPlayer(campaign.id, userId)
      await reread()
      await onchange()
    })
  }

  function bringCharacter() {
    const id = bring
    if (!id) return
    void write(async () => {
      await postCampaignCharacter(campaign.id, id)
      bring = ''
      bringing = false
      await reread()
      await fill()
      await onchange()
    })
  }

  function dropCharacter(id: string) {
    void write(async () => {
      await deleteCampaignCharacter(campaign.id, id)
      await reread()
      await fill()
      await onchange()
    })
  }

  function dropCampaign() {
    const userId = $user?.user_id
    if (!userId) return
    const id = campaign.id
    void write(async () => {
      await deleteResources({ at: 'campaign', id }, userId)
      await deleteCampaign(id)
      userCampaigns.update((all) => all.filter((entry) => entry.id !== id))
      dropOpen = false
      navigate('/main')
    })
  }
</script>

{#snippet tile(entry: Character)}
  {@const own = entry.user_id === $user?.user_id}
  <Card
    layout="tile"
    frame={own ? 'heavy' : 'thin'}
    title={entry.metadata.name}
    sub="Level {entry.metadata.level} {entry.metadata.race} {entry.metadata.class}"
    image={entry.character?.info?.imageUrl}
    badge={String(entry.metadata.level)}
    tone={own ? 'ember' : 'metal'}
    onclick={() => navigate(`/main/character/${entry.id}`)}
  >
    {#if !own}<span class="table-owner">{ownerOf(entry.user_id)}</span>{/if}
    <span>HP {entry.character?.info?.hp?.current ?? 0}/{entry.character?.info?.hp?.max ?? 0}</span>
    <span>AC {entry.character?.info?.ac ?? 10}</span>
    {#snippet acts()}
      {#if isDm || own}
        <Menu label="More for {entry.metadata.name}" glyph="morevert" groups={[{ title: entry.metadata.name, items: [{ value: 'out', label: 'Take out' }] }]} onpick={() => dropCharacter(entry.id)} />
      {/if}
    {/snippet}
  </Card>
{/snippet}

<div class="table">
  {#if error}
    <p class="table-alarm" role="alert">{error}</p>
  {/if}

  <Section title="Players" note="{players.length} at the table" count={players.length} seat="calc(var(--space-8) * 2)">
    {#snippet actions()}
      {#if isDm}
        <IconBtn title="Seat a player" disabled={busy} onclick={() => (seating = true)}><Glyph name={ACTION_GLYPHS.seat} /></IconBtn>
      {/if}
    {/snippet}
    <div class="table-tiles">
      {#each players as player (player.user_id)}
        {@const seated = player.user_id !== campaign.dm_id}
        <Card
          layout="tile"
          frame={player.user_id === $user?.user_id ? 'heavy' : 'thin'}
          title={player.display_name || player.email}
          sub={seated ? 'Player' : 'Dungeon master'}
          image={player.photo_url}
        >
          {#snippet acts()}
            {#if isDm && seated}
              <Menu label="More for {player.display_name || player.email}" glyph="morevert" groups={[{ title: player.display_name || player.email, items: [{ value: 'out', label: 'Remove from the table' }] }]} onpick={() => dropPlayer(player.user_id)} />
            {/if}
          {/snippet}
        </Card>
      {/each}
    </div>
  </Section>

  <Section title="Characters" note="{characters.length} brought" count={characters.length} seat="calc(var(--space-8) * 2)">
    {#snippet actions()}
      <IconBtn title="Forge a new character" onclick={() => navigate(`/main/create/character?campaign=${campaign.id}`)}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
      {#if free.length > 0}
        <IconBtn title="Bring a character" disabled={busy} onclick={() => (bringing = true)}><Glyph name={ACTION_GLYPHS.seat} /></IconBtn>
      {/if}
    {/snippet}
    {#if characters.length === 0}
      <p class="table-note">No character has been brought to the campaign.</p>
    {:else}
      <div class="table-tiles">
        {#each characters as entry (entry.id)}
          {@render tile(entry)}
        {/each}
      </div>
    {/if}
  </Section>

  <Section title="NPCs" note="{npcs.length} met" count={npcs.length} seat="calc(var(--space-8) * 2)">
    {#snippet actions()}
      {#if isDm}
        <IconBtn title="Add an NPC" onclick={onnpc}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
      {/if}
    {/snippet}
    {#if npcs.length === 0}
      <p class="table-note">Nobody has been met yet.</p>
    {:else}
      <div class="table-tiles">
        {#each npcs as entry (entry.id)}
          {@render tile(entry)}
        {/each}
      </div>
    {/if}
  </Section>

  {#if isDm}
    <Section title="Settings">
      {#snippet actions()}
        <IconBtn title="Save the settings" disabled={busy || !changed || !name.trim()} onclick={save}><Glyph name={ACTION_GLYPHS.save} /></IconBtn>
        <IconBtn title={campaign.is_active ? 'Archive this campaign' : 'Bring this campaign back'} disabled={busy} onclick={archive}>
          <Glyph name={campaign.is_active ? ACTION_GLYPHS.conceal : ACTION_GLYPHS.reveal} />
        </IconBtn>
        <Menu
          label="Actions for {campaign.name}"
          glyph="morevert"
          groups={[{ title: campaign.name, items: [{ value: 'remove', label: 'Delete this campaign' }] }]}
          onpick={() => !busy && (dropOpen = true)}
        />
      {/snippet}
      <div class="table-body">
        <Field id="campaign-name" label="Name">
          <input id="campaign-name" type="text" bind:value={name} disabled={busy} />
        </Field>

        <Field id="campaign-description" label="Description">
          <textarea id="campaign-description" rows="4" bind:value={description} disabled={busy}></textarea>
        </Field>
        <div class="table-grid">
          <Field id="campaign-editing" label="Players edit their sheets">
            <Dropdown
              id="campaign-editing"
              label="Players edit their sheets"
              value={String(settings.allow_character_editing)}
              disabled={busy}
              options={ANSWERS}
              onchange={(next) => (settings.allow_character_editing = next === 'true')}
            />
          </Field>

          <Field id="campaign-sheets" label="Sheets are shared at the table">
            <Dropdown
              id="campaign-sheets"
              label="Sheets are shared at the table"
              value={String(settings.share_character_sheets)}
              disabled={busy}
              options={ANSWERS}
              onchange={(next) => (settings.share_character_sheets = next === 'true')}
            />
          </Field>

          <Field id="campaign-notes" label="Players keep private notes">
            <Dropdown
              id="campaign-notes"
              label="Players keep private notes"
              value={String(settings.private_notes)}
              disabled={busy}
              options={ANSWERS}
              onchange={(next) => (settings.private_notes = next === 'true')}
            />
          </Field>

          <Field id="campaign-experience" label="Experience">
            <Dropdown
              id="campaign-experience"
              label="Experience"
              value={settings.experience_mode}
              disabled={busy}
              options={EXPERIENCE.map((mode) => ({ value: mode, label: mode }))}
              onchange={(next) => (settings.experience_mode = next as CampaignSettings['experience_mode'])}
            />
          </Field>
        </div>
      </div>
    </Section>
  {/if}
</div>

{#if seating}
  <BaseDialog bind:isOpen={seating} title="Seat a player">
    <div class="table-drop">
      <Field id="campaign-invite" label="Their email">
        <input id="campaign-invite" type="email" placeholder="them@example.com" bind:value={invite} disabled={busy} />
      </Field>
      <div class="table-acts">
        <Button variant="primary" size="sm" disabled={busy || !invite.trim()} onclick={addPlayer}>Seat</Button>
      </div>
    </div>
  </BaseDialog>
{/if}

{#if bringing}
  <BaseDialog bind:isOpen={bringing} title="Bring a character">
    <div class="table-drop">
      <Field id="campaign-bring" label="One of yours" help="One of yours that is not in a campaign yet.">
        <Dropdown
          id="campaign-bring"
          label="Bring a character"
          bind:value={bring}
          disabled={busy}
          options={[{ value: '', label: 'Choose one of yours' }, ...free.map((entry) => ({ value: entry.id, label: entry.metadata.name }))]}
        />
      </Field>
      <div class="table-acts">
        <Button variant="primary" size="sm" disabled={busy || !bring} onclick={bringCharacter}>Bring</Button>
      </div>
    </div>
  </BaseDialog>
{/if}

{#if dropOpen}
  <BaseDialog bind:isOpen={dropOpen} title="Delete {campaign.name}">
    <div class="table-drop">
      <p class="table-note">
        The campaign goes for good, with its maps, its encounters and everything you wrote in it. Every character
        sheet stays with its player.
      </p>
      <div class="table-acts">
        <Button variant="danger" loading={busy} onclick={dropCampaign}>Delete</Button>
      </div>
    </div>
  </BaseDialog>
{/if}

<style>
  .table {
    display: grid;
    gap: var(--space-5);
    min-width: 0;
  }

  .table-body {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
  }

  .table-tiles {
    --table-tile: calc(var(--space-8) * 2);
    --section-gap: var(--space-4);
    --section-cols: max(1, round(down, (100cqi + var(--space-4)) / (var(--table-tile) + var(--space-4)), 1));
    --section-row: calc((100cqi + var(--space-4)) / var(--section-cols) * 1.25 + var(--space-8) * 2.25);
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(var(--table-tile), 100%), 1fr));
    gap: var(--space-4);
    min-width: 0;
  }

  .table-owner {
    flex-basis: 100%;
    color: var(--ink-faint);
  }

  .table-grid {
    --table-field: calc(var(--space-8) * 4);
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(var(--table-field), 100%), 1fr));
    gap: var(--space-3);
  }

  .table-acts {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--space-3);
  }

  .table-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .table-drop {
    display: grid;
    gap: var(--space-4);
  }

  .table-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
    font-size: var(--text-sm);
    color: var(--ink);
  }

  @container page (max-width: 44rem) {
    .table-tiles {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: var(--space-3);
    }
  }
</style>
