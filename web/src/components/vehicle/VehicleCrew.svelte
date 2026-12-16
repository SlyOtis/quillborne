<script lang="ts">
  import type { Character, Vehicle, VehicleCrewman, VehicleFields } from '$lib/api/types'
  import { navigate } from 'sly-svelte-location-router'
  import { getSlug } from '$lib/navigation'
  import type { Crewman, CrewPerk, Rulings, VehicleSystem } from '$lib/rules/vehicle.types'
  import Button from '$components/ui/Button.svelte'
  import Card from '$components/ui/Card.svelte'
  import Field from '$components/ui/Field.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import CrewPerks from './CrewPerks.svelte'

  const {
    vehicle,
    system,
    rulings,
    me,
    characters,
    seats,
    crewman,
    onsave,
    onperks
  }: {
    /** The vessel whose crew is read and changed. */
    vehicle: Vehicle
    /** The vehicle system that names the roles and the perks. */
    system: VehicleSystem
    /** The table's rulings, which move some perk limits. */
    rulings: Rulings
    /** The signed in player. */
    me: string
    /** Every sheet the reader can see that could sail: their own and the campaign's. */
    characters: Character[]
    /** The sheets of the crew the reader can read, by character id. */
    seats: Record<string, Character>
    /** The reader's own character as crew, when they chose one. */
    crewman: Crewman | null
    /** Writes the given vessel fields. */
    onsave: (fields: VehicleFields) => Promise<void>
    /** Writes the reader's crew level and perks to their character. */
    onperks: (level: number, perks: CrewPerk[]) => Promise<void>
  } = $props()

  let bring = $state('')
  let role = $state('')
  let busy = $state(false)
  let error = $state<string | null>(null)

  const roles = $derived(system.crew.roles)
  const free = $derived(
    characters.filter((entry) => !vehicle.crew.some((seat) => seat.character_id === entry.id))
  )

  async function write(crew: VehicleCrewman[]) {
    busy = true
    error = null
    try {
      await onsave({ crew })
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  function seat() {
    const sheet = characters.find((entry) => entry.id === bring)
    if (!sheet) return
    void write([...vehicle.crew, { character_id: sheet.id, user_id: sheet.user_id, role: role || roles[roles.length - 1] || 'Crew' }]).then(() => {
      bring = ''
      role = ''
    })
  }

  function setRole(id: string, next: string) {
    void write(vehicle.crew.map((entry) => (entry.character_id === id ? { ...entry, role: next } : entry)))
  }

  function unseat(id: string) {
    void write(vehicle.crew.filter((entry) => entry.character_id !== id))
  }
</script>

<div class="vcrew">
  <section class="vcrew-part" aria-label="Crew">
    <header class="vcrew-divide">
      <h2 class="vcrew-name" id="crew">Crew</h2>
      <span class="vcrew-note">{vehicle.crew.length} aboard</span>
    </header>

    {#if error}
      <p class="vcrew-bad" role="alert">{error}</p>
    {/if}

    {#if vehicle.crew.length === 0}
      <p class="vcrew-quiet">Nobody has signed the ship’s articles yet.</p>
    {:else}
      <ul class="vcrew-list">
        {#each vehicle.crew as entry (entry.character_id)}
          {@const sheet = seats[entry.character_id]}
          <li class="vcrew-seat">
            <Card
              title={sheet?.metadata.name ?? 'A hidden sheet'}
              sub={sheet ? `${sheet.metadata.race} ${sheet.metadata.class}` : 'Kept private by its player'}
              image={sheet?.character?.info?.imageUrl}
              badge={entry.role}
              tone={entry.user_id === me ? 'ember' : 'metal'}
              onclick={sheet ? () => navigate(`/main/character/${sheet.id}`) : undefined}
            />
            <div class="vcrew-acts">
                <Field id="role-{entry.character_id}" label="Role">
                    <Dropdown
                      id="role-{entry.character_id}"
                      label="Role"
                      value={entry.role}
                      disabled={busy}
                      options={roles.map((option) => ({ value: option, label: option }))}
                      onchange={(next) => setRole(entry.character_id, next)}
                    />
                </Field>
                <Button variant="ghost" size="sm" disabled={busy} onclick={() => unseat(entry.character_id)}>Put ashore</Button>
              </div>
          </li>
        {/each}
      </ul>
    {/if}

    {#if free.length > 0}
      <div class="vcrew-bring">
        <Field id="crew-bring" label="Sign on a character">
          <Dropdown
            id="crew-bring"
            label="Sign on a character"
            bind:value={bring}
            disabled={busy}
            options={[
              { value: '', label: 'Choose a sheet' },
              ...free.map((entry) => ({ value: entry.id, label: `${entry.metadata.name}${entry.user_id !== me ? ' (a player’s)' : ''}` }))
            ]}
          />
        </Field>
        <Field id="crew-role" label="Role">
          <Dropdown
            id="crew-role"
            label="Role"
            bind:value={role}
            disabled={busy}
            options={[{ value: '', label: 'Crew' }, ...roles.map((option) => ({ value: option, label: option }))]}
          />
        </Field>
        <Button variant="secondary" size="sm" disabled={busy || !bring} onclick={seat}>Sign on</Button>
      </div>
    {/if}
  </section>

  <section class="vcrew-part" aria-label={system.crew.perks}>
    <header class="vcrew-divide">
      <h2 class="vcrew-name" id={getSlug(system.crew.perks)}>{system.crew.perks}</h2>
      {#if crewman}<span class="vcrew-note">{crewman.name}</span>{/if}
    </header>
    {#if crewman}
      <CrewPerks {system} {crewman} {rulings} editable={characters.some((entry) => entry.id === crewman.id && entry.user_id === me)} onsave={onperks} />
    {:else}
      <p class="vcrew-quiet">Choose the character you sail as on the deck, and their {system.crew.level} and perks appear here.</p>
    {/if}
  </section>
</div>

<style>
  .vcrew {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: var(--space-6);
    min-width: 0;
  }

  .vcrew-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    min-width: 0;
  }

  .vcrew-divide {
    display: flex;
    align-items: baseline;
    gap: var(--space-3);
  }

  .vcrew-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .vcrew-note {
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .vcrew-list {
    display: grid;
    gap: var(--space-3);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .vcrew-seat {
    display: grid;
    gap: var(--space-2);
  }

  .vcrew-acts,
  .vcrew-bring {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    gap: var(--space-3);
  }

  .vcrew-quiet {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .vcrew-bad {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--state-bad);
  }

  @container page (max-width: 1200px) {
    .vcrew {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
