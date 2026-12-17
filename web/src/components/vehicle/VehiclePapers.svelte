<script lang="ts">
  import { deleteVehicle, getCampaignId, postVehicle } from '$lib/api'
  import type { Vehicle, VehicleFields } from '$lib/api/types'
  import { userProfile } from '$lib/stores/auth.store'
  import { navigate } from 'sly-svelte-location-router'
  import { getDef, getTemplateDrift, getVehiclePackage } from '$lib/rules/vehicle'
  import type { ComponentDef, InstalledComponent, VehicleSystem } from '$lib/rules/vehicle.types'
  import BaseDialog from '$components/BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Field from '$components/ui/Field.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import Section from '$components/ui/Section.svelte'

  const {
    vehicle,
    system,
    steward = false,
    onsave
  }: {
    /** The vessel whose papers are read and changed. */
    vehicle: Vehicle
    /** The vehicle system with the vessel's homebrew merged in. */
    system: VehicleSystem
    /** The builder or the campaign DM, the only ones who may scuttle her. */
    steward?: boolean
    /** Writes the given vessel fields. */
    onsave: (fields: VehicleFields) => Promise<void>
  } = $props()

  let name = $state('')
  let named = $state('')
  let busy = $state(false)
  let error = $state<string | null>(null)
  let scuttling = $state(false)
  let taking = $state<string[]>([])
  let forgeBase = $state('')
  let forge = $state({ name: '', size: '', ac: 0, dt: 0, hp: 0, it: 0, con: 0, description: '', open: true })

  $effect(() => {
    if (vehicle.name === named) return
    named = vehicle.name
    name = vehicle.name
  })

  const template = $derived(system.templates.find((entry) => entry.key === vehicle.template) ?? null)
  const drift = $derived(template ? getTemplateDrift(system, template, vehicle.components) : [])
  const homebrew = $derived(vehicle.overlay.components ?? [])
  const base = $derived(getDef(system, forgeBase) ?? null)

  $effect(() => {
    if (!base) return
    forge = {
      name: `${base.name} (homebrew)`,
      size: base.size ?? '',
      ac: base.stats.ac,
      dt: base.stats.dt,
      hp: base.stats.hp,
      it: base.stats.it,
      con: base.stats.con,
      description: base.description ?? '',
      open: base.playerAvailable
    }
  })

  async function write(fields: VehicleFields, after?: () => void) {
    busy = true
    error = null
    try {
      await onsave(fields)
      after?.()
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  function rename() {
    if (!name.trim() || name.trim() === vehicle.name) return
    void write({ name: name.trim() })
  }

  function takeTemplate() {
    if (!template) return
    let next: InstalledComponent[] = vehicle.components.map((row) => ({ ...row }))
    for (const row of drift.filter((entry) => taking.includes(entry.slot))) {
      const fresh: InstalledComponent = {
        id: crypto.randomUUID(),
        slot: row.slot,
        component: row.wanted.component,
        label: row.wanted.label,
        x: null,
        y: null,
        rotation: null,
        override: row.wanted.override,
        overrideReason: row.wanted.overrideReason
      }
      next = row.held ? next.map((entry) => (entry.id === row.held?.id ? fresh : entry)) : [...next, fresh]
    }
    void write(
      { components: next, revision: vehicle.revision, note: `Took ${taking.length} slot${taking.length === 1 ? '' : 's'} from ${template.name} v${template.version}`, template_version: template.version },
      () => (taking = [])
    )
  }

  function forgeIt() {
    if (!base || !forge.name.trim()) return
    const slug = forge.name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)/g, '')
    const made: ComponentDef = {
      ...base,
      key: `homebrew-${slug}-${crypto.randomUUID().slice(0, 6)}`,
      name: forge.name.trim(),
      size: forge.size || base.size,
      tier: base.tier,
      stats: { ...base.stats, ac: forge.ac, dt: forge.dt, hp: forge.hp, it: forge.it, con: forge.con },
      description: forge.description.trim() || null,
      source: null,
      playerAvailable: forge.open,
      homebrew: true
    }
    void write({ overlay: { components: [...homebrew, made] } }, () => (forgeBase = ''))
  }

  function unforge(key: string) {
    void write({ overlay: { components: homebrew.filter((entry) => entry.key !== key) } })
  }

  function exportIt() {
    const pkg = getVehiclePackage(vehicle)
    const blob = new Blob([JSON.stringify(pkg, null, 2)], { type: 'application/json' })
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `${vehicle.name.toLowerCase().replace(/[^a-z0-9]+/g, '-') || 'vehicle'}.json`
    link.click()
    URL.revokeObjectURL(link.href)
  }

  async function duplicate() {
    busy = true
    error = null
    try {
      const made = await postVehicle({
        name: `${vehicle.name} (copy)`,
        owner_id: getCampaignId(vehicle, $userProfile) ?? undefined,
        system: vehicle.system,
        template: vehicle.template,
        template_version: vehicle.template_version,
        layout: vehicle.layout,
        components: vehicle.components.map((row) => ({ ...row, id: crypto.randomUUID() })),
        stats: vehicle.stats,
        rulings: vehicle.rulings,
        overlay: vehicle.overlay
      })
      navigate(`/main/vehicles/${made.id}`)
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function scuttle() {
    busy = true
    error = null
    try {
      await deleteVehicle(vehicle.id)
      scuttling = false
      const campaignId = getCampaignId(vehicle, $userProfile)
      navigate(campaignId ? `/main/campaign/${campaignId}/vehicles` : '/main/vehicles')
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }
</script>

<div class="vp">
  {#if error}
    <p class="vp-bad" role="alert">{error}</p>
  {/if}

  <Section title="The vessel">
    {#snippet actions()}
      {#if steward}
        <IconBtn title="Scuttle this vessel" tone="bane" disabled={busy} onclick={() => (scuttling = true)}><Glyph name={ACTION_GLYPHS.remove} /></IconBtn>
      {/if}
      <IconBtn title="Export this vessel" onclick={exportIt}><Glyph name={ACTION_GLYPHS.export} /></IconBtn>
      <IconBtn title="Duplicate this vessel" disabled={busy} onclick={duplicate}><Glyph name={ACTION_GLYPHS.copy} /></IconBtn>
    {/snippet}
    <div class="vp-part">
      <Field id="vp-name" label="What she is called">
        <input id="vp-name" type="text" maxlength="120" bind:value={name} disabled={busy} onkeydown={(event) => event.key === 'Enter' && rename()} />
        {#snippet action()}
          <IconBtn title="Rename the vessel" disabled={busy || !name.trim() || name.trim() === vehicle.name} onclick={rename}><Glyph name={ACTION_GLYPHS.confirm} /></IconBtn>
        {/snippet}
      </Field>
      <dl class="dnd-facts">
        <dt>System</dt>
        <dd>{system.title} {system.version}</dd>
        <dt>Built from</dt>
        <dd>{template ? `${template.name} v${vehicle.template_version}` : 'A bare keel'}</dd>
        <dt>Revision</dt>
        <dd>{vehicle.revision}</dd>
      </dl>
    </div>
  </Section>

  {#if template}
    <Section title={template.name} note="version {template.version}">
      {#snippet actions()}
        {#if drift.length > 0}
          <IconBtn title="Take the ticked slots from the template" disabled={busy || taking.length === 0} onclick={takeTemplate}><Glyph name={ACTION_GLYPHS.revert} /></IconBtn>
        {/if}
      {/snippet}
      <div class="vp-part">
        {#if template.version !== vehicle.template_version}
          <p class="vp-warn">The template moved to version {template.version} since this vessel was built from version {vehicle.template_version}.</p>
        {/if}
        {#if drift.length === 0}
          <p class="vp-quiet">Every slot carries what the template does.</p>
        {:else}
          <p class="vp-quiet">These slots differ from the template. Tick the ones to take from it; the rest stay as the crew made them.</p>
          <ul class="vp-drift">
            {#each drift as row (row.slot)}
              <li>
                <label class="vp-take">
                  <input
                    type="checkbox"
                    checked={taking.includes(row.slot)}
                    onchange={(event) => (taking = event.currentTarget.checked ? [...taking, row.slot] : taking.filter((entry) => entry !== row.slot))}
                  />
                  <span><strong>{row.slot}</strong> {row.heldName ?? 'Empty'} → {row.wantedName}</span>
                </label>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    </Section>
  {/if}

  <Section title="Homebrew">
    {#snippet actions()}
      {#if base}
        <IconBtn title="Forge the component" disabled={busy || !forge.name.trim()} onclick={forgeIt}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
      {/if}
    {/snippet}
    <div class="vp-part">
      <p class="vp-quiet">Components this vessel alone carries, on top of the {system.title} catalogue.</p>
      {#if homebrew.length}
        <ul class="vp-drift">
          {#each homebrew as entry (entry.key)}
            <li class="vp-brew">
              <span><strong>{entry.name}</strong> · {entry.category} · AC {entry.stats.ac} · HP {entry.stats.hp}</span>
              {#if !vehicle.components.some((row) => row.component === entry.key)}
                <Menu label="Actions for {entry.name}" glyph="morevert" groups={[{ title: entry.name, items: [{ value: 'remove', label: `Remove ${entry.name}` }] }]} onpick={() => !busy && unforge(entry.key)} />
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
      <Field id="vp-base" label="Forge one, starting from">
        <Dropdown
          id="vp-base"
          label="Forge one, starting from"
          bind:value={forgeBase}
          disabled={busy}
          options={[
            { value: '', label: 'Choose a component' },
            ...system.categories.flatMap((category) =>
              system.components
                .filter((entry) => entry.category === category.key)
                .map((entry) => ({ value: entry.key, label: entry.name, group: category.name }))
            )
          ]}
        />
      </Field>
      {#if base}
        <div class="vp-forge">
          <Field id="vp-forge-name" label="Name">
            <input id="vp-forge-name" type="text" maxlength="80" bind:value={forge.name} />
          </Field>
          <Field id="vp-forge-size" label="Size">
            <Dropdown id="vp-forge-size" label="Size" bind:value={forge.size} options={system.sizes.map((size) => ({ value: size, label: size }))} />
          </Field>
          {#each ['ac', 'dt', 'hp', 'it', 'con'] as key (key)}
            <Field id="vp-forge-{key}" label={key.toUpperCase()}>
              <input id="vp-forge-{key}" type="number" bind:value={forge[key as 'ac' | 'dt' | 'hp' | 'it' | 'con']} />
            </Field>
          {/each}
          <div class="vp-wide">
            <Field id="vp-forge-text" label="Description">
              <textarea id="vp-forge-text" rows="2" bind:value={forge.description}></textarea>
            </Field>
          </div>
          <label class="vp-take vp-wide">
            <input type="checkbox" bind:checked={forge.open} />
            <span>Approved for players</span>
          </label>
        </div>
      {/if}
    </div>
  </Section>
</div>

{#if scuttling}
  <BaseDialog bind:isOpen={scuttling} title="Scuttle {vehicle.name}">
    <div class="vp-drop">
      <p class="vp-quiet">The vessel goes for good, with its history. The crew keep their sheets and their perks.</p>
      <div class="vp-acts">
        <Button variant="danger" loading={busy} onclick={scuttle}>Scuttle</Button>
      </div>
    </div>
  </BaseDialog>
{/if}

<style>
  .vp {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(24rem, 100%), 1fr));
    align-items: start;
    gap: var(--space-6);
    min-width: 0;
  }

  .vp-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
  }

  .vp-acts {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--space-3);
  }

  .vp-quiet {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .vp-warn {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--state-warn);
  }

  .vp-bad {
    grid-column: 1 / -1;
    margin: 0;
    padding: var(--space-3);
    border: var(--border-hair) solid var(--state-bad);
    border-radius: var(--radius-sm);
    font-size: var(--text-sm);
  }

  .vp-drift {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: var(--text-sm);
  }

  .vp-take {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-sm);
    cursor: pointer;
  }

  .vp-brew {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }

  .vp-forge {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(7rem, 100%), 1fr));
    gap: var(--space-3);
  }

  .vp-wide {
    grid-column: 1 / -1;
  }

  .vp-drop {
    display: grid;
    gap: var(--space-4);
  }
</style>
