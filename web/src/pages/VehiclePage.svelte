<script lang="ts">
  import { takeGuardRow } from '$lib/guard'
  import { holds } from '$lib/access'
  import { getCampaign, getCampaignCharacters, getCampaignId, getCharacter, getCharacters, getProfiles, getVehicleStream, putCharacter, putVehicle } from '$lib/api'
  import type { Campaign, Character, Vehicle, VehicleFields } from '$lib/api/types'
  import { onMount, setContext } from 'svelte'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import {
    getContext as getVehicleContext,
    getCrewman,
    getCrewResolved,
    getLayout,
    getMergedVehicleSystem,
    getMissing,
    getTopSpeed,
    getFacing,
    getVehicleStats,
    getVehicleSystem
  } from '$lib/rules/vehicle'
  import type { ComponentState, Crewman, CrewPerk, OverlayKey, VehicleSystem } from '$lib/rules/vehicle.types'
  import type { ResolvedCharacter } from '$lib/rules/spec.types'
  import { user, userProfile } from '$lib/stores/auth.store'
  import { anyDialogOpen, uiStore } from '$lib/stores/ui.store'
  import Field from '$components/ui/Field.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import Fold from '$components/ui/Fold.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import Stat from '$components/ui/Stat.svelte'
  import Stops from '$components/ui/Stops.svelte'
  import ComponentPanel from '$components/vehicle/ComponentPanel.svelte'
  import DeckActions from '$components/vehicle/DeckActions.svelte'
  import DeckSheet from '$components/vehicle/DeckSheet.svelte'
  import VehicleCrew from '$components/vehicle/VehicleCrew.svelte'
  import VehicleDesign from '$components/vehicle/VehicleDesign.svelte'
  import VehicleHistory from '$components/vehicle/VehicleHistory.svelte'
  import VehicleMap from '$components/vehicle/VehicleMap.svelte'
  import VehiclePapers from '$components/vehicle/VehiclePapers.svelte'
  import VehicleRulings from '$components/vehicle/VehicleRulings.svelte'

  const { dock }: { dock?: { base: string; aboard: string } } = $props()

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  const STOPS = [
    { id: 'deck', label: 'Deck' },
    { id: 'design', label: 'Design' },
    { id: 'crew', label: 'Crew' },
    { id: 'history', label: 'History' },
    { id: 'rules', label: 'Rules' },
    { id: 'papers', label: 'Papers' }
  ] as const

  const OVERLAYS: Record<OverlayKey, string> = {
    arcs: 'Firing arcs',
    movement: 'Movement',
    locations: 'Slots',
    conditions: 'Conditions',
    navalGrid: 'Naval grid',
    boardingGrid: 'Boarding grid'
  }

  const OVERLAY_KEY = 'dnd_vehicle_overlays'

  const NOBODY = 'nobody'

  const home = $derived(dock?.base ?? '/main/vehicles')
  const steps = $derived($resolvedRoute.path.slice(home.length).split('/').filter(Boolean))
  const vehicleId = $derived(steps[0] ?? '')
  const stop = $derived(STOPS.find((entry) => entry.id === steps[1])?.id ?? 'deck')

  let vehicle = $state<Vehicle | null>(null)
  let base = $state<VehicleSystem | null>(null)
  let campaign = $state<Campaign | null>(null)
  let mine = $state<Character[]>([])
  let table = $state<Character[]>([])
  let seats = $state<Record<string, Character>>({})
  let names = $state<Record<string, string>>({})
  let aboard = $state('')
  let sheetsRead = $state(false)
  let overlaysOpen = $state(false)
  let resolved = $state<ResolvedCharacter | null>(null)
  let selected = $state<string | null>(null)
  let loading = $state(true)
  let error = $state<string | null>(null)
  let overlays = $state<Record<OverlayKey, boolean>>({
    arcs: false,
    movement: false,
    locations: false,
    conditions: false,
    navalGrid: false,
    boardingGrid: false
  })

  onMount(() => {
    setTheme(getTheme())
    try {
      const held = JSON.parse(localStorage.getItem(OVERLAY_KEY) ?? '{}') as Partial<Record<OverlayKey, boolean>>
      for (const key of Object.keys(overlays) as OverlayKey[]) if (typeof held[key] === 'boolean') overlays[key] = held[key]
    } catch {
      localStorage.removeItem(OVERLAY_KEY)
    }
  })

  $effect(() => {
    localStorage.setItem(OVERLAY_KEY, JSON.stringify(overlays))
  })

  $effect(() => {
    const id = vehicleId
    if (!id) return
    loading = true
    error = null
    const guarded = takeGuardRow<Vehicle>(`vehicle/${id}`)
    if (guarded) {
      vehicle = guarded
      loading = false
    }
    const live = getVehicleStream(id, (loaded) => {
      vehicle = loaded
      loading = false
    })
    return () => live()
  })

  $effect(() => {
    const id = vehicle?.system
    if (!id || base?.id === id) return
    getVehicleSystem(id)
      .then((loaded) => (base = loaded))
      .catch((reason) => (error = reason instanceof Error ? reason.message : String(reason)))
  })

  $effect(() => {
    const id = vehicle ? getCampaignId(vehicle, $userProfile) : null
    if (!id) {
      campaign = null
      table = []
      return
    }
    if (campaign?.id === id) return
    void Promise.all([getCampaign(id), getCampaignCharacters(id).catch(() => [])]).then(([record, sheets]) => {
      campaign = record
      table = sheets
    })
  })

  $effect(() => {
    if (!$user) return
    void getCharacters()
      .then((sheets) => (mine = sheets))
      .finally(() => (sheetsRead = true))
  })

  const crewKey = $derived(JSON.stringify(vehicle?.crew.map((entry) => entry.character_id) ?? []))

  $effect(() => {
    const ids = JSON.parse(crewKey) as string[]
    void Promise.all(ids.map((id) => getCharacter(id).catch(() => null))).then((sheets) => {
      seats = Object.fromEntries(sheets.filter((sheet): sheet is Character => sheet !== null).map((sheet) => [sheet.id, sheet]))
    })
  })

  const peopleKey = $derived(JSON.stringify([...new Set(vehicle?.history.map((entry) => entry.user_id) ?? [])]))

  $effect(() => {
    const ids = JSON.parse(peopleKey) as string[]
    if (ids.length === 0) return
    void getProfiles(ids).then((profiles) => {
      names = Object.fromEntries(profiles.map((profile) => [profile.user_id, profile.display_name || profile.email]))
    })
  })

  const me = $derived($user?.user_id ?? '')
  const steward = $derived(holds(vehicle?.access, 'owner'))
  const system = $derived(base && vehicle ? getMergedVehicleSystem(base, vehicle.overlay) : null)
  const layout = $derived(system && vehicle ? (getLayout(system, vehicle.layout) ?? null) : null)
  const ctx = $derived(
    system && layout && vehicle ? getVehicleContext(system, layout, vehicle.components, vehicle.stats, vehicle.states, vehicle.rulings) : null
  )
  const missing = $derived(system && vehicle ? getMissing(system, vehicle.components) : [])
  const problem = $derived(
    !vehicle
      ? null
      : !vehicle.system
        ? 'This vessel names no vehicle system, so it has no deck to draw.'
        : system && !layout
          ? `The deck layout “${vehicle.layout || 'none'}” is not part of ${system.title}, so there is no deck to draw.`
          : null
  )
  const stats = $derived(ctx ? getVehicleStats(ctx) : [])
  const movement = $derived(ctx ? { topSpeed: getTopSpeed(ctx).value, facing: getFacing(ctx).value } : null)
  const chosen = $derived(ctx?.components.find((entry) => entry.id === selected) ?? null)
  const hull = $derived(ctx?.components.find((entry) => entry.def.category === 'hull') ?? null)

  const sailors = $derived([...mine, ...table.filter((entry) => !mine.some((own) => own.id === entry.id))])
  const choices = $derived(
    [...mine].sort((a, b) => {
      const crewed = (doc: Character) => Number(Boolean(vehicle?.crew.some((entry) => entry.character_id === doc.id)))
      const seated = (doc: Character) => Number(Boolean(vehicle && getCampaignId(vehicle, $userProfile) && doc.owner_id === vehicle.owner_id))
      const trained = (doc: Character) => Number(Boolean(vehicle && doc.character?.crew?.[vehicle.system]))
      const played = (doc: Character) => Date.parse(String(doc.metadata.last_played_at ?? '')) || 0
      return crewed(b) - crewed(a) || seated(b) - seated(a) || trained(b) - trained(a) || played(b) - played(a)
    })
  )

  $effect(() => {
    if (!vehicleId || !sheetsRead) return
    if (aboard === NOBODY || choices.some((entry) => entry.id === aboard)) return
    const held = dock?.aboard ?? localStorage.getItem(`dnd_vehicle_aboard_${vehicleId}`)
    aboard = held === NOBODY ? NOBODY : (choices.find((entry) => entry.id === held)?.id ?? choices[0]?.id ?? NOBODY)
  })

  const sheet = $derived(choices.find((entry) => entry.id === aboard) ?? null)

  $effect(() => {
    const character = sheet?.character
    if (!character) {
      resolved = null
      return
    }
    let live = true
    void getCrewResolved(character).then((value) => live && (resolved = value))
    return () => {
      live = false
    }
  })

  const crewman = $derived<Crewman | null>(sheet && system ? getCrewman(sheet.id, sheet.character, resolved, system.id) : null)

  function choose(id: string) {
    aboard = id
    localStorage.setItem(`dnd_vehicle_aboard_${vehicleId}`, id)
  }

  function open(next: string) {
    navigate(`${home}/${vehicleId}${next === 'deck' ? '' : `/${next}`}`)
  }

  async function save(fields: VehicleFields) {
    if (!vehicle) return
    const access = vehicle.access
    vehicle = { ...(await putVehicle(vehicle.id, fields)), access }
  }

  function putState(id: string, state: ComponentState) {
    if (!vehicle) return
    const states = { ...vehicle.states, [id]: state }
    vehicle = { ...vehicle, states }
    save({ states }).catch((reason) => (error = reason instanceof Error ? reason.message : String(reason)))
  }

  async function putPerks(level: number, perks: CrewPerk[]) {
    if (!sheet || !system) return
    const character = { ...sheet.character, crew: { ...(sheet.character.crew ?? {}), [system.id]: { level, perks } } }
    const written = await putCharacter(sheet.id, character, sheet.revision)
    mine = mine.map((entry) => (entry.id === sheet.id ? { ...entry, character, revision: written.revision } : entry))
  }

  function rule(id: string, option: string) {
    if (!vehicle) return
    save({ rulings: { ...vehicle.rulings, [id]: option } }).catch((reason) => (error = reason instanceof Error ? reason.message : String(reason)))
  }

  const toneOf = (tone: string | undefined) => (tone === 'bad' ? 'bane' : tone === 'good' ? 'verdigris' : tone === 'warn' ? 'ember' : 'metal')
  const back = $derived.by(() => {
    const campaignId = vehicle ? getCampaignId(vehicle, $userProfile) : null
    return dock?.base ?? (campaignId ? `/main/campaign/${campaignId}/vehicles` : '/main/vehicles')
  })
</script>

{#if dock}
  <div class="ves-stops">
    <IconBtn title="Back to the dock" onclick={() => navigate(back)}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
    <Stops stops={STOPS} {stop} onopen={open} />
  </div>
  {@render body()}
{:else}
<Shell loading={loading || (Boolean(vehicle) && !(problem || (error && !system)) && (!system || !layout || !ctx))} drawers title={vehicle?.name ?? 'Vehicle'} width="full">
  {#snippet nav()}
    <Stops stops={STOPS} {stop} onopen={open} />
  {/snippet}

  {@render body()}
</Shell>
{/if}

{#snippet body()}

  {#if !loading && !vehicle}
    <div class="ves-void">
      <p class="dnd-empty">That vehicle does not exist, or you do not sail with it.</p>
      <IconBtn title="Back to the dock" onclick={() => navigate(back)}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
    </div>
  {:else if vehicle && (problem || (error && !system))}
    <div class="ves-void">
      <p class="ves-alarm" role="alert">{problem ?? error}</p>
      <IconBtn title="Back to the dock" onclick={() => navigate(back)}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
    </div>
  {:else if vehicle && system && layout && ctx}
    <div class="ves">
      {#if stop === 'deck'}
        <header class="ves-line">
          <h1 class="ves-title">{vehicle.name}</h1>
          <p class="dnd-label ves-eyebrow">{campaign ? campaign.name : 'Your own'} · {system.kind} · {system.title}</p>
        </header>
      {:else}
        <header class="ves-crown">
          <p class="dnd-label ves-eyebrow">{campaign ? campaign.name : 'Your own'} · {system.kind} · {system.title}</p>
          <h1 class="ves-name">{vehicle.name}</h1>
        </header>
      {/if}

      {#if error}
        <p class="ves-alarm" role="alert">{error}</p>
      {/if}
      {#if missing.length}
        <p class="ves-alarm" role="alert">{missing.length} installed component{missing.length === 1 ? ' is' : 's are'} not in the catalogue: {missing.map((entry) => entry.component).join(', ')}.</p>
      {/if}

      {#if stop === 'deck'}
        <section class="ves-stats" aria-label="Vessel statistics">
          {#each stats as line (line.key)}
            <Stat
              label={line.label}
              value={line.value}
              sub={line.pendingRuling ? 'ruling pending' : undefined}
              tone={toneOf(line.tone)}
              title={line.detail ?? line.label}
              onclick={hull && (line.key === 'hull' || line.key === 'condition') ? () => (selected = hull.id) : undefined}
            />
          {/each}
        </section>

        <div class="ves-deck">
          <aside class="ves-sheet dnd-inset" aria-label="Aboard">
            <div class="ves-who">
              <Field
                id="ves-aboard"
                label="Aboard as"
                help={crewman
                  ? `${system.crew.level} ${crewman.crewLevel} · PB +${crewman.proficiency} · ${crewman.perks.reduce((sum, entry) => sum + entry.count, 0)} perks`
                  : 'To hit and DCs name the ability; pick a character to fill in the numbers.'}
              >
                <Dropdown
                  id="ves-aboard"
                  label="Aboard"
                  value={aboard}
                  options={[{ value: NOBODY, label: 'No character' }, ...choices.map((entry) => ({ value: entry.id, label: entry.metadata.name }))]}
                  onchange={choose}
                />
              </Field>
            </div>
            <DeckSheet {ctx} {crewman} onperks={() => open('crew')} />
          </aside>
          <div class="ves-map">
            <VehicleMap {ctx} {selected} {overlays} onselect={(id) => (selected = id)} {movement} />
          </div>
          <aside class="ves-side dnd-inset" aria-label="The chosen component">
            <div class="ves-aboard">
              <Fold title="Overlays" count={Object.values(overlays).filter(Boolean).length || undefined} variant="row" open={overlaysOpen} ontoggle={() => (overlaysOpen = !overlaysOpen)}>
                <div class="ves-overlays">
                  {#each system.overlays as key (key)}
                    <label class="ves-toggle">
                      <input type="checkbox" bind:checked={overlays[key]} />
                      <span>{OVERLAYS[key]}</span>
                    </label>
                  {/each}
                </div>
              </Fold>
            </div>
            {#if chosen}
              <ComponentPanel {ctx} component={chosen} {crewman} editable onstate={putState}>
                {#snippet actions()}
                  <IconBtn title="Edit the design" onclick={() => open('design')}><Glyph name={ACTION_GLYPHS.edit} /></IconBtn>
                {/snippet}
              </ComponentPanel>
            {:else}
              <DeckActions {ctx} {crewman} onselect={(id) => (selected = id)} />
            {/if}
          </aside>
        </div>
      {:else if stop === 'design'}
        <VehicleDesign {vehicle} {system} {layout} onsave={save} />
      {:else if stop === 'crew'}
        <VehicleCrew {vehicle} {system} rulings={vehicle.rulings} {me} characters={sailors} {seats} {crewman} onsave={save} onperks={putPerks} />
      {:else if stop === 'history'}
        <VehicleHistory {vehicle} {system} {names} onsave={save} />
      {:else if stop === 'rules'}
        <VehicleRulings {system} rulings={vehicle.rulings} editable onrule={rule} />
      {:else if stop === 'papers'}
        <VehiclePapers {vehicle} {system} {steward} onsave={save} />
      {/if}
    </div>
  {/if}
{/snippet}

<style>
  .ves-stops {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    margin-bottom: var(--space-3);
  }

  .ves {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
    max-width: var(--size-page-max);
    margin-inline: auto;
    inline-size: 100%;
  }

  .ves-line {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-2) var(--space-4);
    min-width: 0;
  }

  .ves-title {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.15;
    color: var(--ink);
  }

  .ves-crown {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
  }

  .ves-eyebrow {
    margin: 0;
  }

  .ves-name {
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

  .ves-void {
    display: grid;
    justify-items: center;
    gap: var(--space-4);
  }

  .ves-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .ves-stats {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(8rem, 100%), 1fr));
    gap: var(--space-2);
  }

  .ves-aboard {
    display: grid;
    gap: var(--space-2);
    padding-block-end: var(--space-3);
    border-block-end: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .ves-overlays {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-2);
    padding-block: var(--space-2);
  }

  .ves-toggle {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    font-size: var(--text-sm);
    color: var(--ink-dim);
    cursor: pointer;
  }

  .ves-deck {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 2.2fr) minmax(0, 1.1fr);
    gap: var(--space-4);
    min-width: 0;
  }

  .ves-map {
    block-size: max(22rem, calc(100dvh - var(--size-bar) - 17rem));
    min-width: 0;
  }

  .ves-sheet {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    max-block-size: max(22rem, calc(100dvh - var(--size-bar) - 17rem));
    padding: var(--space-3);
    overflow-y: auto;
  }

  .ves-who {
    display: grid;
    gap: var(--space-2);
  }

  .ves-side {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    max-block-size: max(22rem, calc(100dvh - var(--size-bar) - 17rem));
    padding: var(--space-4);
    overflow-y: auto;
  }

  @container page (max-width: 1200px) {
    .ves-deck {
      grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
    }

    .ves-side {
      grid-column: 1 / -1;
      max-block-size: none;
    }
  }

  @container page (max-width: 760px) {
    .ves-deck {
      grid-template-columns: minmax(0, 1fr);
    }

    .ves-map {
      order: -1;
      block-size: clamp(20rem, 60vh, 40rem);
    }

    .ves-sheet {
      max-block-size: none;
    }
  }
</style>
