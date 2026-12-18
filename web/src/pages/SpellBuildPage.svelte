<script lang="ts">
  import { takeGuardRow } from '$lib/guard'
  import { holds } from '$lib/access'
  import { getAssets, getAssetTab, getCampaigns, getSpell, postFile, postSpell, putSpell } from '$lib/api'
  import type { Campaign, Spell, SpellFields } from '$lib/api/types'
  import type { MarMediaAsset, MarMediaKind } from '@nimling/marblocks/core'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { getReachedSpells, getSpellLevel, getSpellWords } from '$lib/resources'
  import { user } from '$lib/stores/auth.store'
  import { anyDialogOpen, uiStore } from '$lib/stores/ui.store'
  import { onMount, setContext } from 'svelte'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import MediaDialog from '$components/MediaDialog.svelte'
  import SpellBlock from '$components/spell/SpellBlock.svelte'
  import { MarBlockEditor } from '@nimling/marblocks/svelte'
  import { createPoll, slashCommands } from '$lib/blocks'
  import Button from '$components/ui/Button.svelte'
  import Field from '$components/ui/Field.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Picker, { type Pick as Chip } from '$components/ui/Picker.svelte'
  import Section from '$components/ui/Section.svelte'
  import Shell from '$components/ui/Shell.svelte'

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  type Draft = Omit<Spell, 'id' | 'user_id' | 'owner_id' | 'created_at' | 'updated_at'> & {
    keep: string
  }

  const LEVELS = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9]
  const PUBLIC = 'public'

  const steps = $derived($resolvedRoute.path.split('/').filter(Boolean))
  const asked = $derived(steps[0] === 'main' && steps[1] === 'spells' ? (steps[2] ?? '') : '')
  const me = $derived($user?.user_id ?? '')

  let spell = $state<Spell | null>(null)
  let campaigns = $state<Campaign[]>([])
  let known = $state<Spell[]>([])
  let draft = $state<Draft | null>(null)
  let missing = $state('')
  let error = $state<string | null>(null)
  let busy = $state(false)
  let tried = $state(false)
  let media = $state<{ kind: MarMediaKind; current?: string; resolve: (asset: MarMediaAsset | null) => void } | null>(null)

  onMount(() => setTheme(getTheme()))

  function getBlank(): Draft {
    return {
      name: '',
      level: 0,
      casting_time: '',
      range_area: '',
      components: [],
      material: '',
      duration: '',
      is_concentration: false,
      is_ritual: false,
      is_homebrew: true,
      school: '',
      attack_save: '',
      damage_effect: '',
      description: '',
      higher_levels: '',
      tags: [],
      classes: [],
      source: '',
      source_page: 0,
      source_url: '',
      is_public: false,
      keep: ''
    }
  }

  $effect(() => {
    const id = asked
    const reader = me
    if (!id || !reader) return
    let live = true
    error = null
    missing = ''
    tried = false
    busy = false
    void (async () => {
      try {
        const held = await getCampaigns(true)
        const [found, reached] = await Promise.all([id === 'new' ? null : (takeGuardRow<Spell>(`spell/${id}`) ?? getSpell(id)), getReachedSpells(held)])
        if (!live) return
        campaigns = held
        known = reached
        if (id === 'new') {
          spell = null
          draft = getBlank()
          return
        }
        if (!found) {
          missing = 'That spell does not exist, or it is not shared with you.'
          return
        }
        if (found.user_id !== reader) {
          navigate(`/main/spells/${found.id}`)
          return
        }
        const { id: _id, user_id: _user, owner_id, created_at: _made, updated_at: _changed, ...fields } = found
        spell = found
        draft = { ...fields, keep: held.some((one) => one.id === owner_id) ? owner_id : found.is_public ? PUBLIC : '' }
      } catch (reason) {
        if (live) error = reason instanceof Error ? reason.message : String(reason)
      }
    })()
    return () => {
      live = false
    }
  })

  const kept = $derived(Boolean(spell && campaigns.some((one) => one.id === spell?.owner_id)))
  const runs = $derived(campaigns.filter((one) => holds(one.access, 'write') || one.id === spell?.owner_id))
  const unnamed = $derived(tried && !draft?.name.trim())
  const tagOptions = $derived(getSpellWords(known, 'tags').map(getPick('tag')))
  const classOptions = $derived(getSpellWords(known, 'classes').map(getPick('class')))
  const componentOptions = $derived([...new Set(known.flatMap((one) => one.components))].map(getPick('component')))

  function getPick(mark: string): (name: string) => Chip {
    return (name) => ({ id: name, mark, word: '', name })
  }

  async function save() {
    if (!draft) return
    tried = true
    if (!draft.name.trim()) return
    const { keep, ...rest } = $state.snapshot(draft)
    const table = campaigns.some((one) => one.id === keep)
    const fields: SpellFields = { ...rest, level: Number(rest.level), source_page: Number(rest.source_page) || 0, is_public: keep === PUBLIC }
    if (!spell && table) fields.owner_id = keep
    if (kept) delete fields.is_public
    busy = true
    error = null
    try {
      const saved = spell ? await putSpell(spell.id, fields) : await postSpell(fields)
      navigate(`/main/spells/${saved.id}`)
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
      busy = false
    }
  }

  function cancel() {
    navigate(spell ? `/main/spells/${spell.id}` : '/main/spells')
  }

  function getMedia(kind: MarMediaKind, current?: string): Promise<MarMediaAsset | null> {
    return new Promise((resolve) => (media = { kind, current, resolve }))
  }

  function postMedia(file: File): Promise<MarMediaAsset> {
    return postFile(file, { kind: 'user' })
  }
</script>

{#snippet acts()}
  <IconBtn title="Leave without saving" disabled={busy} onclick={cancel}><Glyph name={ACTION_GLYPHS.close} /></IconBtn>
  <Button variant="primary" size="sm" loading={busy} onclick={save}>Save</Button>
{/snippet}

<Shell loading={!error && !missing && (!draft)} drawers title={spell ? `Writing ${spell.name}` : 'New spell'} width="full">
  {#if missing}
    <p class="quire-alarm" role="alert">{missing}</p>
  {:else if !draft}
    {#if error}
      <p class="quire-alarm" role="alert">{error}</p>
      {/if}
  {:else}
    <header class="quire-band">
      <div class="dnd-band-line">
        <p class="dnd-label quire-lead">{spell ? 'The spell writer' : 'A new spell'}</p>
        <span class="dnd-band-acts">{@render acts()}</span>
      </div>
    </header>

    {#if error}
      <p class="quire-alarm" role="alert">{error}</p>
    {/if}

    <div class="quire">
      <div class="quire-form">
        <Section title="The spell">
          <div class="quire-group">
            <Field id="quire-name" label="Name" required error={unnamed ? 'Give the spell a name.' : undefined}>
              <input id="quire-name" type="text" maxlength="120" bind:value={draft.name} />
            </Field>
            <div class="quire-fields">
              <Field id="quire-level" label="Level">
                <Dropdown
                  id="quire-level"
                  label="Level"
                  value={String(draft.level)}
                  options={LEVELS.map((level) => ({ value: String(level), label: getSpellLevel(level) }))}
                  onchange={(next) => {
                    if (draft) draft.level = Number(next)
                  }}
                />
              </Field>
              <Field id="quire-school" label="School">
                <input id="quire-school" type="text" list="quire-schools" bind:value={draft.school} />
              </Field>
              <Field id="quire-time" label="Casting time">
                <input id="quire-time" type="text" placeholder="1 action" bind:value={draft.casting_time} />
              </Field>
              <Field id="quire-range" label="Range/Area">
                <input id="quire-range" type="text" placeholder="150 ft (20 ft sphere)" bind:value={draft.range_area} />
              </Field>
              <Field id="quire-duration" label="Duration">
                <input id="quire-duration" type="text" placeholder="Instantaneous" bind:value={draft.duration} />
              </Field>
              <Field id="quire-attack" label="Attack/Save">
                <input id="quire-attack" type="text" placeholder="DEX save" bind:value={draft.attack_save} />
              </Field>
              <Field id="quire-damage" label="Damage/Effect">
                <input id="quire-damage" type="text" placeholder="8d6 fire" bind:value={draft.damage_effect} />
              </Field>
            </div>
            <datalist id="quire-schools">
              {#each getSpellWords(known, 'school') as one (one)}<option value={one}></option>{/each}
            </datalist>
            <div class="quire-checks" role="group" aria-label="Ritual and concentration">
              <label class="quire-check">
                <input type="checkbox" bind:checked={draft.is_ritual} />
                <span>Ritual</span>
              </label>
              <label class="quire-check">
                <input type="checkbox" bind:checked={draft.is_concentration} />
                <span>Concentration</span>
              </label>
            </div>
          </div>
        </Section>

        <Section title="Components">
          <div class="quire-fields">
            <Picker
              id="quire-components"
              label="Components"
              picked={draft.components.map(getPick('component'))}
              options={componentOptions}
              free="component"
              placeholder="Type V, S or M and press Enter"
              onchange={(picked) => draft && (draft.components = picked.map((one) => one.name))}
            />
            <Field id="quire-material" label="Material">
              <input id="quire-material" type="text" placeholder="A tiny ball of bat guano and sulfur" bind:value={draft.material} />
            </Field>
          </div>
        </Section>

        <Section title="Description" note="What the spell does, as the table reads it under the block">
          <div class="quire-group">
            <MarBlockEditor
              value={draft.description}
              placeholder="Write what the spell does, or press slash for a heading, a rule or a table"
              {slashCommands}
              {createPoll}
              readonlyDisplay="block"
              onchange={(next) => { if (draft) draft.description = next }}
              requestMedia={getMedia}
              uploadFile={postMedia}
              openAsset={getAssetTab}
            />
            <Field id="quire-higher" label="At higher levels">
              <textarea id="quire-higher" rows="3" bind:value={draft.higher_levels}></textarea>
            </Field>
          </div>
        </Section>

        <Section title="Tags and classes">
          <div class="quire-pickers">
            <Picker
              id="quire-tags"
              label="Spell tags"
              picked={draft.tags.map(getPick('tag'))}
              options={tagOptions}
              free="tag"
              placeholder="Type a tag and press Enter"
              onchange={(picked) => draft && (draft.tags = picked.map((one) => one.name))}
            />
            <Picker
              id="quire-classes"
              label="Available for"
              picked={draft.classes.map(getPick('class'))}
              options={classOptions}
              free="class"
              placeholder="Type a class and press Enter"
              onchange={(picked) => draft && (draft.classes = picked.map((one) => one.name))}
            />
          </div>
        </Section>

        <Section title="Source">
          <div class="quire-fields">
            <Field id="quire-source" label="Source">
              <input id="quire-source" type="text" placeholder="Player's Handbook" bind:value={draft.source} />
            </Field>
            <Field id="quire-page" label="Page">
              <input id="quire-page" type="number" min="0" bind:value={draft.source_page} />
            </Field>
            <Field id="quire-url" label="Link">
              <input id="quire-url" type="url" bind:value={draft.source_url} />
            </Field>
          </div>
        </Section>

        <Section title="Who keeps it">
          <Field
            id="quire-keep"
            label="Kept by"
            help={kept
              ? 'A campaign keeps it: its dungeon master writes it and its players read it.'
              : spell
                ? 'Yours, or shared with every player to read.'
                : 'Yours alone, a campaign you run, or every player to read.'}
          >
            <Dropdown
              id="quire-keep"
              label="Kept by"
              bind:value={draft.keep}
              disabled={kept}
              options={[
                { value: '', label: 'Yourself' },
                { value: PUBLIC, label: 'Every player' },
                ...(!spell || kept ? runs.map((one) => ({ value: one.id, label: one.name })) : [])
              ]}
            />
          </Field>
        </Section>

        <footer class="quire-foot">{@render acts()}</footer>
      </div>

      <aside class="quire-preview dnd-scroll" aria-label="Preview">
        <SpellBlock spell={draft} />
      </aside>
    </div>
  {/if}
</Shell>

{#if media}
  <MediaDialog
    kind={media.kind}
    current={media.current}
    getAssets={(query, wanted) => getAssets(query, wanted, { kind: 'user' })}
    uploadFile={postMedia}
    onclose={(asset) => {
      media?.resolve(asset)
      media = null
    }}
  />
{/if}

<style>
  .quire-band {
    padding-block: var(--space-2) var(--space-4);
  }

  .quire-lead {
    margin: 0;
    min-width: 0;
  }

  .quire-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .quire {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 34rem);
    align-items: start;
    gap: var(--space-6);
    min-width: 0;
  }

  .quire-form {
    display: grid;
    gap: var(--space-6);
    min-width: 0;
  }

  .quire-group {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
  }

  .quire-fields {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(calc(var(--space-8) * 2.5), 100%), 1fr));
    gap: var(--space-3) var(--space-4);
    min-width: 0;
  }

  .quire-pickers {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(calc(var(--space-8) * 4), 100%), 1fr));
    gap: var(--space-4);
    min-width: 0;
  }

  .quire-checks {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-4);
  }

  .quire-check {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-sm);
    color: var(--ink-dim);
    cursor: pointer;
  }

  .quire-check input {
    accent-color: var(--metal);
  }

  .quire-foot {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-3);
  }

  .quire-preview {
    position: sticky;
    top: var(--space-4);
    max-height: calc(100dvh - var(--size-bar) - var(--space-6));
    min-width: 0;
    padding: var(--space-1);
  }

  @container page (max-width: 1100px) {
    .quire {
      grid-template-columns: minmax(0, 1fr);
    }

    .quire-preview {
      position: static;
      max-height: none;
    }
  }
</style>
