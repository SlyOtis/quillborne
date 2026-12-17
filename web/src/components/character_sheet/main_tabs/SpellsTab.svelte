<script lang="ts">
  import { clock, getWhenText, getWhenTitle } from "$lib/dates";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import type {CharacterSpell, Damage, SpellcastingClass} from "$lib/character.types";
  import {getAppliedItems, getChargesLeft} from "$lib/rules/sheet";
  import {getQueryTerms, putQuery, putQueryTerm, query} from "$lib/navigation";
  import type {ItemSpell} from "$lib/rules/item.types";
  import Pool from "$components/ui/Pool.svelte";
  import {getChargesLine, getItemSpellLine} from "$lib/resources";
  import {counted, deleteSpell, getCastingLines, getFeatLeft, getPreparedCounts, getPreparedLine, getPreparingClass, getSpellCasting, getStatisticLines, getUseLine, hasPreparedRoom, postCast, postItemCast, postSpell, putCharges, putSpell, putSpellcasting, rollAttack, rollDamage} from "$lib/engine";
  import {getCampaigns} from "$lib/api";
  import type {Spell} from "$lib/api/types";
  import {getCarriedSpell, getCastingKind, getReachedSpells, getSpellLevel} from "$lib/resources";
  import AdditionalSlots from "./AdditionalSlots.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Dropdown from "$components/ui/Dropdown.svelte";
  import Field from "$components/ui/Field.svelte";
  import Fold from "$components/ui/Fold.svelte";
  import Glyph, {type GlyphName} from "$components/ui/Glyph.svelte";
  import FrameBtn from "$components/ui/FrameBtn.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Picker, {type Pick} from "$components/ui/Picker.svelte";
  import Term from "$components/ui/Term.svelte";
  import Marked from "$components/Marked.svelte";
  import Menu from "$components/ui/Menu.svelte";
  import Section from "$components/ui/Section.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";
  import SearchInput from "$components/ui/SearchInput.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";
  import Table, {type TableColumn, type TableRow} from "$components/ui/Table.svelte";
  import type {DropdownOption} from "$components/ui/Dropdown.svelte";

  const {info, spells, inventory, feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const LEVELS = [1, 2, 3, 4, 5, 6, 7, 8, 9]
  const KINDS = [
    {id: 'prepared', title: 'Prepared'},
    {id: 'attack', title: 'Attack'},
    {id: 'save', title: 'Save'},
    {id: 'healing', title: 'Healing'},
    {id: 'concentration', title: 'Concentration'},
    {id: 'action', title: 'Action'},
    {id: 'bonus', title: 'Bonus action'},
    {id: 'reaction', title: 'Reaction'},
    {id: 'ritual', title: 'Ritual'},
    {id: 'longer', title: 'Longer'}
  ]

  const CASTS = KINDS.filter(one => ['action', 'bonus', 'reaction', 'longer'].includes(one.id))
  const QUALITIES = KINDS.filter(one => !CASTS.includes(one))
  const ORDERS: DropdownOption[] = [{value: '', label: 'Level'}, {value: 'name', label: 'A to Z'}, {value: 'used', label: 'Recently used'}]
  const COLUMNS: TableColumn[] = [
    {key: 'title', label: 'Name', width: 'minmax(9em, 2fr)', sortable: true},
    {key: 'level', label: 'Level', width: 'minmax(4em, 0.6fr)', sortable: true},
    {key: 'school', label: 'School', width: 'minmax(6em, 1fr)', sortable: true},
    {key: 'cast', label: 'Cast time', width: 'minmax(6em, 1fr)'},
    {key: 'range', label: 'Range', width: 'minmax(5em, 1fr)'},
    {key: 'duration', label: 'Duration', width: 'minmax(6em, 1fr)'},
    {key: 'components', label: 'Components', width: 'minmax(5em, 0.8fr)'},
    {key: 'resolve', label: 'To hit or DC', width: 'minmax(6em, 1fr)'},
    {key: 'damage', label: 'Damage', width: 'minmax(5em, 1fr)'},
    {key: 'used', label: 'Last used', width: 'minmax(7em, 1fr)', sortable: true}
  ]

  const level = $derived($query.get('spellLevel') ?? '')
  const kind = $derived($query.get('spellKind') ?? '')
  const castTime = $derived($query.get('spellCast') ?? '')
  const caster = $derived($query.get('spellClass') ?? '')
  const asked = $derived(($query.get('spellSearch') ?? '').trim().toLowerCase())
  const order = $derived($query.get('spellSort') ?? '')
  const falling = $derived($query.get('spellOrder') === 'desc')
  const table = $derived($query.get('layout') === 'table')
  const chosenTerms = $derived(getQueryTerms($query, 'spellTerm'))
  let opened = $state<Record<string, boolean>>({})
  let statted = $state<Record<string, boolean>>({})

  const SCHOOL_GLYPHS: Record<string, GlyphName> = {
    abjuration: 'shield',
    conjuration: 'sparkles',
    divination: 'eye',
    enchantment: 'heart',
    evocation: 'bolt',
    illusion: 'mooncloud',
    necromancy: 'skull',
    transmutation: 'leaf'
  }

  type SpellTerm = {key: string, label: string, tone: 'metal' | 'ink'}

  const getSchoolGlyph = (school?: string): GlyphName => SCHOOL_GLYPHS[(school ?? '').trim().toLowerCase()] ?? 'sparkles'

  const getTermKey = (label: string) => label.replace(/,\s*/g, ' ').trim()

  const getTermLine = (labels: string[], metal = '') =>
    labels.filter(Boolean).map((label): SpellTerm => ({key: getTermKey(label), label, tone: label === metal ? 'metal' : 'ink'}))

  function getTerms(spell: CharacterSpell): SpellTerm[][] {
    const row = rows.get(spell.spell_id ?? '')
    const cast = getCasting(spell)
    const owner = lines.find(line => line.id === spell.class)
    return [
      getTermLine([row?.casting_time ?? '', row?.range_area ?? '', row?.duration ?? '', row?.components.join(', ') ?? '', spell.concentration ? 'Concentration' : '', isRitual(spell) ? 'Ritual' : ''], row?.casting_time ?? ''),
      getTermLine([
        spell.school ?? '',
        owner?.title ?? '',
        spell.attack ? `${sign(cast.attack)} to hit` : '',
        spell.save ? `${spell.save.toUpperCase()} save DC ${cast.saveDc}` : '',
        spell.damage?.[0] ? renderDamage(spell.damage[0]) : '',
        spell.healing?.[0] ? `heals ${renderDamage(spell.healing[0])}` : '',
        spell.alwaysPrepared ? 'Always prepared' : ''
      ])
    ].filter(line => line.length)
  }

  const putTerm = (key: string) => putQueryTerm('spellTerm', key)

  const isKind = (spell: CharacterSpell, id: string) =>
    id === 'prepared' ? spell.prepared || Boolean(spell.alwaysPrepared)
      : id === 'attack' ? Boolean(spell.attack)
        : id === 'save' ? Boolean(spell.save)
          : id === 'healing' ? Boolean(spell.healing?.length)
            : id === 'concentration' ? Boolean(spell.concentration)
              : id === 'ritual' ? isRitual(spell)
                : getCastingKind(rows.get(spell.spell_id ?? '')?.casting_time ?? '') === id

  type Draft = {
    id: string
    spell_id: string
    title: string
    level: number
    school: string
    description: string
    prepared: boolean
    resolve: 'none' | 'attack' | 'save'
    save: string
    damage: Damage
    class: string
    alwaysPrepared: boolean
    concentration: boolean
    lasts: boolean
    healing: Damage
    higherLevel: Damage
    feature: string
    ritual: boolean
    affects: string
    environment: string
  }

  const blankDamage = (): Damage => ({amount: 0, dice: 6, type: '', bonus: 0})

  const blank = (): Draft => ({
    id: '',
    spell_id: '',
    title: '',
    level: 0,
    school: '',
    description: '',
    prepared: true,
    resolve: 'none',
    save: '',
    damage: blankDamage(),
    class: '',
    alwaysPrepared: false,
    concentration: false,
    lasts: false,
    healing: blankDamage(),
    higherLevel: blankDamage(),
    feature: '',
    ritual: false,
    affects: '',
    environment: ''
  })

  const RESOLVES = [
    {value: 'none', label: 'Nothing'},
    {value: 'attack', label: 'Spell attack'},
    {value: 'save', label: 'Saving throw'}
  ]
  let draft = $state<Draft | null>(null)
  let setting = $state(false)
  let note = $state('')
  let reached = $state<Spell[]>([])
  let picked = $state<Record<string, string>>({})
  const rows = $derived(new Map(reached.map(one => [one.id, one])))
  const linking = $derived(($spells ?? []).some(spell => spell.spell_id))

  $effect(() => {
    if (!linking) return
    getCampaigns()
      .then(getReachedSpells)
      .then(found => (reached = found))
      .catch(reason => (note = `Your spells did not load: ${reason instanceof Error ? reason.message : String(reason)}`))
  })

  const attributes = $derived($rules.system?.attributes ?? [])
  const saveDc = $derived($rules.resolved?.scope['derived.spellSaveDc'])
  const attack = $derived($rules.resolved?.scope['derived.spellAttack'] ?? 0)
  const spellcasting = $derived($info.spells ?? {modifier: '', slots: {}})
  const classes = $derived(spellcasting.classes ?? [])
  const lines = $derived($rules.resolved ? getCastingLines($info.spells, $rules.resolved) : [])
  const limited = $derived($feats.filter(feat => feat.uses))
  const spentSlots = $derived(LEVELS.filter(one => (spellcasting.slots_spent?.[one] ?? 0) > 0).map(one => `${spellcasting.slots_spent?.[one]} of level ${one}`).join(', '))

  const held = $derived([0, ...LEVELS].filter(one => ($spells ?? []).some(spell => (spell.level ?? 0) === one)))
  const kinds = $derived(QUALITIES.filter(one => ($spells ?? []).some(spell => isKind(spell, one.id))))

  const shown = $derived(($spells ?? [])
    .filter(spell => (level === '' || String(spell.level ?? 0) === level) && (!kind || isKind(spell, kind)) && (!castTime || isKind(spell, castTime)) && (!caster || spell.class === caster))
    .filter(spell => !asked || [spell.title, spell.school, spell.description].some(text => text?.toLowerCase().includes(asked)))
    .filter(spell => chosenTerms.length === 0 || chosenTerms.every(key => getTerms(spell).flat().some(term => term.key === key)))
    .sort((a, b) => {
      const by = order === 'name' ? a.title.localeCompare(b.title) : order === 'used' ? (b.last_used_at ?? '').localeCompare(a.last_used_at ?? '') : 0
      return falling ? -by : by
    }))
  const groups = $derived(
    (order ? [-1] : held)
      .map(one => ({level: one, entries: shown.filter(spell => one === -1 || (spell.level ?? 0) === one)}))
      .filter(group => group.entries.length)
  )
  const tableRows = $derived<TableRow[]>(shown.map(spell => {
    const row = rows.get(spell.spell_id ?? '')
    return {
      id: spell.id,
      title: spell.title,
      level: spell.level > 0 ? spell.level : 'Cantrip',
      school: spell.school ?? '',
      cast: row?.casting_time ?? '',
      range: row?.range_area ?? '',
      duration: row?.duration ?? '',
      components: row?.components.join(', ') ?? '',
      resolve: getCastLine(spell),
      damage: spell.damage?.[0] ? renderDamage(spell.damage[0]) : spell.healing?.[0] ? `heals ${renderDamage(spell.healing[0])}` : '',
      used: spell.last_used_at ? getWhenText(spell.last_used_at, $clock) : ''
    }
  }))

  const casters = $derived($rules.system ? getAppliedItems($inventory, $rules.system).filter(item => item.grants.spells.length > 0) : [])

  async function castFrom(item: (typeof casters)[number], spell: ItemSpell) {
    note = (await postItemCast(item, spell)) ? '' : `${item.title} has too few charges left for ${spell.name}.`
  }

  const getOpenSlots = (spell: CharacterSpell) =>
    LEVELS.filter(level => level >= spell.level && (spellcasting.slots?.[level] ?? 0) > (spellcasting.expended?.[level] ?? 0))

  const getSlot = (spell: CharacterSpell) => {
    const open = getOpenSlots(spell)
    const chosen = Number(picked[spell.id])
    return open.includes(chosen) ? chosen : open[0]
  }

  const getFree = (spell: CharacterSpell) => {
    const feat = spell.feature ? $feats.find(one => one.id === spell.feature) : undefined
    return feat ? {title: feat.title, left: getFeatLeft($feats, feat)} : undefined
  }

  const sign = (value: number) => `${value >= 0 ? '+' : ''}${value}`

  const getCastLine = (spell: CharacterSpell) => {
    const cast = $rules.resolved ? getSpellCasting(spell, lines, $rules.resolved.scope) : {saveDc: saveDc ?? 0, attack}
    const owner = lines.find(line => line.id === spell.class)
    return [
      owner?.title ?? '',
      spell.attack ? `${sign(cast.attack)} to hit` : '',
      spell.save ? `${spell.save.toUpperCase()} save DC ${cast.saveDc}` : ''
    ].filter(Boolean).join(' · ')
  }

  const renderDamage = (damage: Damage) =>
    `${damage.amount}d${damage.dice}${damage.bonus ? ` + ${damage.bonus}` : ''}${damage.type ? ` ${damage.type}` : ''}`

  function putModifier(modifier: string) {
    putSpellcasting({...spellcasting, modifier})
  }

  function putSlotMax(level: number, event: Event) {
    const max = Math.max(0, parseInt((event.target as HTMLInputElement).value) || 0)
    const expended = {...spellcasting.expended, [level]: Math.min(max, spellcasting.expended?.[level] ?? 0)}
    putSpellcasting({...spellcasting, slots: {...spellcasting.slots, [level]: max}, expended})
  }

  function putClasses(next: SpellcastingClass[]) {
    putSpellcasting({...spellcasting, classes: next})
  }

  function putClass(id: string, change: Partial<SpellcastingClass>) {
    putClasses(classes.map(one => one.id === id ? {...one, ...change} : one))
  }

  function postClass() {
    putClasses([...classes, {id: crypto.randomUUID(), title: 'New class', ability: spellcasting.modifier || attributes[0]?.id || ''}])
  }

  const dice = (damage: Damage): Damage[] =>
    damage.amount > 0 ? [{...damage, amount: Number(damage.amount), dice: Number(damage.dice), bonus: Number(damage.bonus) || 0}] : []

  function openSpell(spell: CharacterSpell) {
    draft = {
      id: spell.id,
      spell_id: spell.spell_id ?? '',
      title: spell.title,
      level: spell.level ?? 0,
      school: spell.school ?? '',
      description: spell.description ?? '',
      prepared: spell.prepared,
      resolve: spell.attack ? 'attack' : spell.save ? 'save' : 'none',
      save: spell.save ?? '',
      damage: {...(spell.damage?.[0] ?? blankDamage())},
      class: spell.class ?? '',
      alwaysPrepared: Boolean(spell.alwaysPrepared),
      concentration: Boolean(spell.concentration),
      lasts: Boolean(spell.lasts),
      healing: {...(spell.healing?.[0] ?? blankDamage())},
      higherLevel: {...(spell.higherLevel?.[0] ?? blankDamage())},
      feature: spell.feature ?? '',
      ritual: isRitual(spell),
      affects: spell.affects ?? '',
      environment: spell.environment ?? ''
    }
  }

  function saveDraft() {
    if (!draft || !draft.title.trim()) return
    const spell: CharacterSpell = {
      id: draft.id || crypto.randomUUID(),
      ...(draft.spell_id ? {spell_id: draft.spell_id} : {}),
      title: draft.title.trim(),
      level: Math.max(0, Math.min(9, Number(draft.level) || 0)),
      school: draft.school.trim(),
      description: draft.description.trim(),
      prepared: draft.prepared || draft.alwaysPrepared,
      attack: draft.resolve === 'attack',
      save: draft.resolve === 'save' ? draft.save : '',
      damage: dice(draft.damage),
      ...(draft.class ? {class: draft.class} : {}),
      alwaysPrepared: draft.alwaysPrepared,
      concentration: draft.concentration,
      lasts: draft.lasts,
      healing: dice(draft.healing),
      higherLevel: dice(draft.higherLevel),
      ...(draft.feature ? {feature: draft.feature} : {}),
      ...(draft.ritual ? {ritual: true} : {}),
      ...(draft.affects.trim() ? {affects: draft.affects.trim()} : {}),
      ...(draft.environment.trim() ? {environment: draft.environment.trim()} : {})
    }
    if (draft.id) putSpell(spell)
    else postSpell(spell)
    draft = null
  }

  const pickable = $derived<Pick[]>(
    reached
      .filter(one => !($spells ?? []).some(spell => spell.spell_id === one.id))
      .map(one => ({id: one.id, mark: 'spell', word: getSpellLevel(one.level), name: one.name}))
  )

  async function openBlank() {
    draft = blank()
    note = ''
    try {
      reached = await getReachedSpells(await getCampaigns())
    } catch (reason) {
      note = `Your spells did not load: ${reason instanceof Error ? reason.message : String(reason)}`
    }
  }

  function postPrepared(one: Spell) {
    const owner = getPreparingClass(counts, one.classes, one.level)
    if (owner === null) {
      note = `No class that casts ${one.name} has room for it. Remove a prepared ${one.level === 0 ? 'cantrip' : 'spell'} of that class first.`
      return
    }
    note = ''
    postSpell({...getCarriedSpell(one, {attributes, damageTypes: $rules.system?.damageTypes ?? []}), ...(owner ? {class: owner} : {})})
  }

  function pickSpell(picked: Pick[]) {
    const one = reached.find(spell => spell.id === picked.at(-1)?.id)
    if (!one) return
    postPrepared(one)
    draft = null
  }

  async function cast(spell: CharacterSpell, free = false) {
    const slot = spell.level > 0 && !free ? getSlot(spell) : 0
    if (slot === undefined) {
      note = `No slot of level ${spell.level} or higher is left for ${spell.title}.`
      return
    }
    note = ''
    if (!(await postCast(spell, slot, $rules.resolved, free))) note = `${spell.title} could not be cast: nothing is left to cast it with.`
  }

  async function castRitual(spell: CharacterSpell) {
    note = ''
    if (await postCast(spell, 0, $rules.resolved)) note = `${spell.title} cast as a ritual: no slot spent, ten minutes longer to cast.`
  }

  const getCasting = (spell: CharacterSpell) =>
    $rules.resolved ? getSpellCasting(spell, lines, $rules.resolved.scope) : {saveDc: saveDc ?? 0, attack}

  async function rollSpellAttack(spell: CharacterSpell) {
    await rollAttack(spell.title, getCasting(spell).attack, {part: 'spells', id: spell.id})
  }

  async function rollSpellDamage(spell: CharacterSpell) {
    for (const damage of spell.damage ?? []) await rollDamage(spell.title, damage.dice, damage.amount, damage.bonus, {part: 'spells', id: spell.id})
  }

  function putPrepared(spell: CharacterSpell) {
    if (!spell.prepared && !hasRoom(spell)) {
      note = `${counts.find(one => one.id === spell.class)?.title ?? 'That class'} has no room for another prepared spell. Unprepare one of its spells first.`
      return
    }
    note = ''
    putSpell({...spell, prepared: !spell.prepared})
  }

  const counts = $derived(getPreparedCounts($spells ?? [], classes))
  const hasRoom = (spell: CharacterSpell) => {
    const count = counts.find(one => one.id === spell.class)
    return !count || hasPreparedRoom(count, spell.level)
  }
  const isRitual = (spell: CharacterSpell) => Boolean(spell.ritual || rows.get(spell.spell_id ?? '')?.is_ritual)

  const LIBRARY_CASTS = CASTS
  let libraryOpen = $state(false)
  const libraryClass = $derived($query.get('libraryClass') ?? '')
  const libraryLevel = $derived($query.get('libraryLevel') ?? '')
  const libraryCast = $derived($query.get('libraryCast') ?? '')
  const highestSlot = $derived(Math.max(0, ...LEVELS.filter(one => (spellcasting.slots?.[one] ?? 0) > 0)))
  const isLocked = (one: Spell) => one.level > highestSlot
  const unheld = $derived(reached.filter(one => !($spells ?? []).some(spell => spell.spell_id === one.id || spell.title.toLowerCase() === one.name.toLowerCase())))
  const library = $derived(unheld.filter(one =>
    (!libraryClass || one.classes.some(word => word.toLowerCase() === libraryClass.toLowerCase()))
    && (libraryLevel === 'locked' ? isLocked(one) : libraryLevel === '' || String(one.level) === libraryLevel)
    && (!libraryCast || getCastingKind(one.casting_time) === libraryCast)
  ))
  const libraryLevels = $derived([0, ...LEVELS].filter(one => unheld.some(spell => spell.level === one)))
  const libraryGroups = $derived(libraryLevels.map(one => ({level: one, entries: library.filter(spell => spell.level === one)})).filter(group => group.entries.length))

  async function openLibrary() {
    libraryOpen = !libraryOpen
    if (!libraryOpen || reached.length) return
    try {
      reached = await getReachedSpells(await getCampaigns())
    } catch (reason) {
      note = `Your spells did not load: ${reason instanceof Error ? reason.message : String(reason)}`
    }
  }
</script>

<div class="root">
    <div class="casting dnd-frame">
    <Section title="Spellcasting">
    <dl class="figures">
            <div class="figure figure-pick">
                <dt><label for="spell-ability-tile">Ability</label></dt>
                <dd>
                    <Dropdown
                        id="spell-ability-tile"
                        label="Spellcasting ability"
                        value={spellcasting.modifier}
                        options={[{value: '', label: 'None'}, ...attributes.map((attribute) => ({value: attribute.id, label: `${attribute.short} ${sign($rules.resolved?.scope[`mod.${attribute.id}`] ?? 0)}`}))]}
                        onchange={putModifier}
                    />
                </dd>
            </div>
            {#each lines as line (line.id)}
                <div class="figure">
                    <dt>{line.title}</dt>
                    <dd>DC {line.saveDc} · {sign(line.attack)}</dd>
                    {#if line.note}<small>{line.note}</small>{/if}
                </div>
            {:else}
                <div class="figure"><dt>Save DC</dt><dd>{saveDc ?? '--'}</dd></div>
                <div class="figure"><dt>Attack</dt><dd>{sign(attack)}</dd></div>
            {/each}
        </dl>
    {#if counts.length}
            <ul class="counts">
                {#each counts as one (one.id)}
                    <li><span>{one.title} prepared</span><b>{one.prepared}{one.prepares !== undefined ? ` / ${one.prepares}` : ''}</b></li>
                    <li><span>{one.title} cantrips</span><b>{one.cantrips}{one.cantripsMax !== undefined ? ` / ${one.cantripsMax}` : ''}</b></li>
                {/each}
            </ul>
        {/if}
    <div class="slots">
        {#each LEVELS as level (level)}
            <AdditionalSlots {level} />
        {/each}
        <AdditionalSlots />
    </div>
        <p class="hint">Press a pip to spend a slot, press it again to get it back. Slots return on a long rest; cantrips are unlimited, and a ritual costs no slot but takes ten minutes longer.</p>
    </Section>
    <button type="button" class="setting-row" aria-expanded={setting} onclick={() => (setting = !setting)}>
        <span>Ability, casting classes and slots per level</span>
        <Glyph name={setting ? 'fold' : 'unfold'} />
    </button>
    <div class="dnd-unfold" class:dnd-unfold-open={setting} inert={!setting} style:--unfold-reach="calc(var(--space-8) * 14)">
    <div class="setting">
    <Field label="Spellcasting ability" id="spell-ability">
            <Dropdown
                id="spell-ability"
                label="Spellcasting ability"
                value={spellcasting.modifier}
                options={[{value: '', label: 'None'}, ...attributes.map((attribute) => ({value: attribute.id, label: attribute.title}))]}
                onchange={putModifier}
            />
        </Field>
    <Section title="Casting classes">
        <div class="classes">
            {#each classes as one (one.id)}
                <div class="class-row">
                    <Field label="Class" id="class-title-{one.id}">
                        <input id="class-title-{one.id}" value={one.title} onchange={event => putClass(one.id, {title: event.currentTarget.value})} />
                    </Field>
                    <Field label="Ability" id="class-ability-{one.id}">
                        <Dropdown
                            id="class-ability-{one.id}"
                            label="Ability"
                            value={one.ability}
                            options={attributes.map((attribute) => ({value: attribute.id, label: attribute.title}))}
                            onchange={(ability) => putClass(one.id, {ability})}
                        />
                    </Field>
                    <Field label="Bonus" id="class-bonus-{one.id}">
                        <input id="class-bonus-{one.id}" type="number" value={one.bonus ?? 0} onchange={event => putClass(one.id, {bonus: Number(event.currentTarget.value) || 0})} />
                    </Field>
                    <Field label="Class level" id="class-level-{one.id}">
                        <input id="class-level-{one.id}" type="number" min="0" value={one.level ?? ''} onchange={event => putClass(one.id, {level: Number(event.currentTarget.value) || undefined})} />
                    </Field>
                    <Field label="Prepares" id="class-prepares-{one.id}" help="Spells above cantrips it keeps prepared">
                        <input id="class-prepares-{one.id}" type="number" min="0" value={one.prepares ?? ''} onchange={event => putClass(one.id, {prepares: event.currentTarget.value === '' ? undefined : Math.max(0, Number(event.currentTarget.value) || 0)})} />
                    </Field>
                    <Field label="Cantrips" id="class-cantrips-{one.id}" help="Cantrips it knows">
                        <input id="class-cantrips-{one.id}" type="number" min="0" value={one.cantrips ?? ''} onchange={event => putClass(one.id, {cantrips: event.currentTarget.value === '' ? undefined : Math.max(0, Number(event.currentTarget.value) || 0)})} />
                    </Field>
                    <Field label="From" id="class-note-{one.id}">
                        <input id="class-note-{one.id}" value={one.note ?? ''} onchange={event => putClass(one.id, {note: event.currentTarget.value})} />
                        {#snippet action()}
                            <IconBtn title="Remove {one.title}" onclick={() => putClasses(classes.filter(entry => entry.id !== one.id))}>
                                <Glyph name="remove" />
                            </IconBtn>
                        {/snippet}
                    </Field>
                </div>
            {/each}
            <Button variant="plain" size="sm" onclick={postClass}>Add a casting class</Button>
        </div>
    </Section>
    <Section title="Slots per level">
        <div class="maxima">
            {#each LEVELS as level (level)}
                <Field label="Level {level}" id="slot-max-{level}">
                    <input
                        id="slot-max-{level}"
                        type="number"
                        min="0"
                        value={spellcasting.slots?.[level] ?? 0}
                        onchange={event => putSlotMax(level, event)}
                    />
                </Field>
            {/each}
        </div>
    </Section>
    {#if spentSlots}
        <p class="spent">Slots spent: {spentSlots}</p>
    {/if}
    </div>
    </div>
    </div>


    <div class="book">
    <div class="bar">
        <span class="bar-search">
            <SearchInput value={$query.get('spellSearch') ?? ''} label="Spell name" placeholder="Search spells" autofocus={Boolean(asked)} onsearch={(next) => putQuery({spellSearch: next || null})} />
        </span>
        <ToggleGroup label="View">
            {#snippet actions()}
                <Dropdown label="Level" glyph="sortnumericup" value={level} options={[{value: '', label: 'All levels'}, ...held.map(one => ({value: String(one), label: one === 0 ? 'Cantrips' : `Level ${one}`}))]} onchange={(next) => putQuery({spellLevel: next || null})} />
                <Dropdown label="Kind" glyph="blocks" value={kind} options={[{value: '', label: 'Any kind'}, ...kinds.map(one => ({value: one.id, label: one.title}))]} onchange={(next) => putQuery({spellKind: next || null})} />
                <Dropdown label="Cast time" glyph="clock" value={castTime} options={[{value: '', label: 'Any cast time'}, ...CASTS.map(one => ({value: one.id, label: one.title}))]} onchange={(next) => putQuery({spellCast: next || null})} />
                {#if classes.length > 1}
                    <Dropdown label="Class" glyph="group" value={caster} options={[{value: '', label: 'Every class'}, ...classes.map(one => ({value: one.id, label: one.title}))]} onchange={(next) => putQuery({spellClass: next || null})} />
                {/if}
                <Dropdown label="Sort" glyph="sort" value={order} options={ORDERS} onchange={(next) => putQuery({spellSort: next || null})} />
                <IconBtn title={falling ? 'Sorted falling: sort rising' : 'Sorted rising: sort falling'} onclick={() => putQuery({spellOrder: falling ? null : 'desc'})}><Glyph name={falling ? 'arrowdown' : 'arrowup'} /></IconBtn>
            {/snippet}
            <IconBtn title="Cards" active={!table} onclick={() => putQuery({layout: null}, 'push')}><Glyph name="list" /></IconBtn>
            <IconBtn title="Table" active={table} onclick={() => putQuery({layout: 'table'}, 'push')}><Glyph name="table" /></IconBtn>
        </ToggleGroup>
        {#if chosenTerms.length}
            <span class="bar-terms" role="group" aria-label="Short-hand filters">
                {#each chosenTerms as key (key)}
                    <Chip on>
                        {key}
                        {#snippet action()}
                            <IconBtn title="Remove the filter {key}" onclick={() => putTerm(key)}><Glyph name="close" /></IconBtn>
                        {/snippet}
                    </Chip>
                {/each}
            </span>
        {/if}
    </div>

    <BaseDialog isOpen={Boolean(draft)} onClose={() => (draft = null)} title={draft?.id ? `Edit ${draft.title || 'the spell'}` : 'Add a spell'} width="56rem">
    <p class="draft-note">{draft?.id ? 'Change what the spell does on this sheet.' : 'Pick a spell from your list and your tables, or write one by hand.'}</p>
    {#if draft && !draft.id}
        <Picker
            id="spell-pick"
            label="Pick a spell"
            note="From your own spells and those of the tables you sit at, or write one by hand below."
            picked={[]}
            options={pickable}
            placeholder="Type a spell's name"
            onchange={pickSpell}
        />
    {/if}

    {#if draft}
        <form class="draft" onsubmit={event => { event.preventDefault(); saveDraft() }}>
            <Field label="Name" id="spell-title" required>
                <input id="spell-title" bind:value={draft.title} />
            </Field>
            <Field label="Level" id="spell-level" help="0 is a cantrip">
                <input id="spell-level" type="number" min="0" max="9" bind:value={draft.level} />
            </Field>
            <Field label="School" id="spell-school">
                <input id="spell-school" bind:value={draft.school} />
            </Field>
            <Field label="Class" id="spell-class">
                <Dropdown
                    id="spell-class"
                    label="Class"
                    bind:value={draft.class}
                    options={[{value: '', label: 'None'}, ...classes.map((one) => ({value: one.id, label: one.title}))]}
                />
            </Field>
            <Field label="Resolves by" id="spell-resolve">
                <Dropdown
                    id="spell-resolve"
                    label="Resolves by"
                    value={draft.resolve}
                    options={RESOLVES}
                    onchange={(next) => {
                        if (draft) draft.resolve = next as Draft['resolve']
                    }}
                />
            </Field>
            {#if draft.resolve === 'save'}
                <Field label="Save" id="spell-save">
                    <Dropdown
                        id="spell-save"
                        label="Save"
                        bind:value={draft.save}
                        options={attributes.map((attribute) => ({value: attribute.id, label: attribute.title}))}
                    />
                </Field>
            {/if}
            <Field label="Damage dice" id="spell-dice-amount">
                <input id="spell-dice-amount" type="number" min="0" bind:value={draft.damage.amount} />
            </Field>
            <Field label="Die" id="spell-die">
                <Dropdown
                    id="spell-die"
                    label="Die"
                    value={String(draft.damage.dice)}
                    options={[4, 6, 8, 10, 12, 20].map((die) => ({value: String(die), label: `d${die}`}))}
                    onchange={(next) => {
                        if (draft) draft.damage.dice = Number(next)
                    }}
                />
            </Field>
            <Field label="Bonus" id="spell-bonus">
                <input id="spell-bonus" type="number" bind:value={draft.damage.bonus} />
            </Field>
            <Field label="Damage type" id="spell-damage-type">
                <Dropdown
                    id="spell-damage-type"
                    label="Damage type"
                    bind:value={draft.damage.type}
                    options={[{value: '', label: 'None'}, ...($rules.system?.damageTypes ?? []).map((damage) => ({value: damage.id, label: damage.title}))]}
                />
            </Field>
            <Field label="Healing dice" id="spell-heal-amount">
                <input id="spell-heal-amount" type="number" min="0" bind:value={draft.healing.amount} />
            </Field>
            <Field label="Healing die" id="spell-heal-die">
                <Dropdown
                    id="spell-heal-die"
                    label="Healing die"
                    value={String(draft.healing.dice)}
                    options={[4, 6, 8, 10, 12].map((die) => ({value: String(die), label: `d${die}`}))}
                    onchange={(next) => {
                        if (draft) draft.healing.dice = Number(next)
                    }}
                />
            </Field>
            <Field label="Healing bonus" id="spell-heal-bonus">
                <input id="spell-heal-bonus" type="number" bind:value={draft.healing.bonus} />
            </Field>
            <Field label="Per higher slot" id="spell-higher-amount" help="Dice added for each slot level above">
                <input id="spell-higher-amount" type="number" min="0" bind:value={draft.higherLevel.amount} />
            </Field>
            <Field label="Higher die" id="spell-higher-die">
                <Dropdown
                    id="spell-higher-die"
                    label="Higher die"
                    value={String(draft.higherLevel.dice)}
                    options={[4, 6, 8, 10, 12].map((die) => ({value: String(die), label: `d${die}`}))}
                    onchange={(next) => {
                        if (draft) draft.higherLevel.dice = Number(next)
                    }}
                />
            </Field>
            <Field label="Free cast from" id="spell-feature">
                <Dropdown
                    id="spell-feature"
                    label="Free cast from"
                    bind:value={draft.feature}
                    options={[{value: '', label: 'No feature'}, ...limited.map((feat) => ({value: feat.id, label: feat.title}))]}
                />
            </Field>
            <Field label="Concentration" id="spell-concentration">
                <input id="spell-concentration" type="checkbox" bind:checked={draft.concentration} />
            </Field>
            <Field label="Lasts until dropped" id="spell-lasts">
                <input id="spell-lasts" type="checkbox" bind:checked={draft.lasts} />
            </Field>
            <Field label="Ritual" id="spell-ritual">
                <input id="spell-ritual" type="checkbox" bind:checked={draft.ritual} />
            </Field>
            <Field label="Affects" id="spell-affects">
                <input id="spell-affects" bind:value={draft.affects} />
            </Field>
            <Field label="Environment and details" id="spell-environment">
                <input id="spell-environment" bind:value={draft.environment} />
            </Field>
            <Field label="Always prepared" id="spell-always">
                <input id="spell-always" type="checkbox" bind:checked={draft.alwaysPrepared} />
            </Field>
            <Field label="Description" id="spell-description">
                <textarea id="spell-description" rows="3" bind:value={draft.description}></textarea>
            </Field>
            <span class="draft-acts">
                <Button type="submit" size="sm" disabled={!draft.title.trim()}>Save spell</Button>
                <Button variant="ghost" size="sm" onclick={() => (draft = null)}>Cancel</Button>
            </span>
        </form>
    {/if}
    </BaseDialog>

    {#if note}
        <span class="note" role="status">{note}</span>
    {/if}

    {#if table}
        <Table columns={COLUMNS} rows={tableRows} emptyMessage={($spells ?? []).length ? 'No spells match.' : 'No spells yet.'} onrow={(row) => (opened = {...opened, [row.id]: !opened[row.id]})} />
    {:else}
    <div class="list">
        <span class="list-acts"><IconBtn title="Add a spell" onclick={openBlank}><Glyph name="add" /></IconBtn></span>
        {#each groups as group (group.level)}
            <Section title={group.level === -1 ? 'Spells' : group.level === 0 ? 'Cantrips' : `Level ${group.level}`} note={`${group.entries.length} ${group.entries.length === 1 ? 'spell' : 'spells'}`}>
            <ul>
                {#each group.entries as spell (spell.id)}
                    {@const open = getOpenSlots(spell)}
                    {@const free = getFree(spell)}
                    {@const line = getCastLine(spell)}
                    {@const row = rows.get(spell.spell_id ?? '')}
                    <li class="spell" use:counted={{part: 'spells', id: spell.id}}>
                        <span class="spell-school" title={spell.school || 'Spell'}><Glyph name={getSchoolGlyph(spell.school)} /></span>
                        <span class="spell-name">
                            <b class="spell-label" title={spell.title}>{spell.title}</b>
                        </span>
                        <span class="spell-acts">
                            {#if !spell.alwaysPrepared}
                                <IconBtn
                                    title={!spell.prepared && !hasRoom(spell) ? `No room to prepare ${spell.title}: unprepare a spell of its class first` : `${spell.prepared ? 'Unprepare' : 'Prepare'} ${spell.title}`}
                                    disabled={!spell.prepared && !hasRoom(spell)}
                                    onclick={() => putPrepared(spell)}
                                >
                                    <Glyph name={spell.prepared ? 'close' : 'add'} />
                                </IconBtn>
                            {/if}
                            <IconBtn title="{opened[spell.id] ? 'Hide' : 'Show'} what {spell.title} does" expanded={opened[spell.id] === true} onclick={() => (opened = {...opened, [spell.id]: !opened[spell.id]})}>
                                <Glyph name="info" />
                            </IconBtn>
                            {#if spell.attack}
                                <IconBtn title="Attack only: roll to hit for {spell.title}, no slot spent" onclick={() => rollSpellAttack(spell)}>
                                    <Glyph name="bullseye" />
                                </IconBtn>
                            {/if}
                            {#if spell.damage?.length}
                                <IconBtn title="Damage only: roll the damage of {spell.title} again, no slot spent" onclick={() => rollSpellDamage(spell)}>
                                    <Glyph name="droplet" />
                                </IconBtn>
                            {/if}
                            {#if isRitual(spell) && spell.level > 0}
                                <IconBtn title="Cast {spell.title} as a ritual: no slot, ten minutes longer" onclick={() => castRitual(spell)}>
                                    <Glyph name="scroll" />
                                </IconBtn>
                            {/if}
                            {#if free}
                                <IconBtn title="Cast {spell.title} free from {free.title}, {free.left} left" count={free.left} disabled={free.left === 0} onclick={() => cast(spell, true)}>
                                    <Glyph name="star" />
                                </IconBtn>
                            {/if}
                            {#if spell.level > 0 && open.length > 1}
                                <Menu
                                    label="Cast {spell.title}"
                                    title="Cast {spell.title}: pick the slot"
                                    glyph="sparkles"
                                    groups={[{title: 'Cast with a slot', items: open.map(level => ({value: String(level), label: `Level ${level}`, on: level === getSlot(spell)}))}]}
                                    onpick={value => { picked = {...picked, [spell.id]: value}; cast(spell) }}
                                />
                            {:else}
                                <FrameBtn
                                    title="Cast {spell.title}{spell.level > 0 && open.length ? ` with a level ${getSlot(spell)} slot` : ''}"
                                    disabled={spell.level > 0 && !open.length}
                                    onclick={() => cast(spell)}
                                >
                                    <Glyph name="sparkles" />
                                </FrameBtn>
                            {/if}
                            <Menu
                                label="More for {spell.title}"
                                glyph="more"
                                groups={[{title: spell.title, items: [{value: 'edit', label: 'Edit the spell'}, {value: 'remove', label: 'Remove the spell'}]}]}
                                onpick={value => value === 'edit' ? openSpell(spell) : deleteSpell(spell.id)}
                            />
                        </span>
                        <span class="spell-foot">
                            {#each getTerms(spell) as terms, at (at)}
                                <span class="spell-terms">
                                    {#each terms as term, index (term.key)}{#if index > 0}<span class="spell-dot" aria-hidden="true"> · </span>{/if}<Term label={term.label} tone={term.tone} on={chosenTerms.includes(term.key)} title={chosenTerms.includes(term.key) ? `Stop showing only ${term.label}` : `Show only spells with ${term.label}`} onclick={() => putTerm(term.key)} />{/each}
                                </span>
                            {/each}
                            {#if spell.last_used_at}
                                <button type="button" class="spell-stamp dnd-when" aria-expanded={statted[spell.id] === true} title={getWhenTitle(spell.last_used_at ?? '', $clock)} onclick={() => (statted = {...statted, [spell.id]: statted[spell.id] !== true})}>{getUseLine(spell, $clock)}</button>
                                <div class="dnd-unfold" class:dnd-unfold-open={statted[spell.id] === true} inert={statted[spell.id] !== true}>
                                    <dl class="dnd-facts">{#each getStatisticLines(spell, $clock) as stat (stat.label)}<dt>{stat.label}</dt><dd class="dnd-when" title={getWhenTitle(stat.at ?? '', $clock)}>{stat.value}</dd>{/each}</dl>
                                </div>
                            {/if}
                            {#if spell.prepared_at && !spell.alwaysPrepared && spell.level > 0}
                                <span class="spell-prepared dnd-when" title={getWhenTitle(spell.prepared_at ?? '', $clock)}>{getPreparedLine(spell, $clock)}</span>
                            {/if}
                        </span>
                        {#if opened[spell.id]}
                            <div class="spell-detail">
                                <dl class="dnd-facts">
                                    <dt>Level</dt><dd>{spell.level > 0 ? spell.level : 'Cantrip'}</dd>
                                    {#if spell.school}<dt>School</dt><dd>{spell.school}</dd>{/if}
                                    {#if row?.casting_time}<dt>Casting time</dt><dd>{row.casting_time}{row.is_ritual ? ', or as a ritual' : ''}</dd>{/if}
                                    {#if row?.range_area}<dt>Range</dt><dd>{row.range_area}</dd>{/if}
                                    {#if row?.duration}<dt>Duration</dt><dd>{row.is_concentration ? `Concentration, ${row.duration}` : row.duration}</dd>{/if}
                                    {#if row?.components.length}<dt>Components</dt><dd>{row.components.join(', ')}{row.components.includes('M') && row.material.trim() ? ` (${row.material.trim()})` : ''}</dd>{/if}
                                    {#if line}<dt>Cast</dt><dd>{line}</dd>{/if}
                                    {#if spell.damage?.[0]}<dt>Damage</dt><dd>{renderDamage(spell.damage[0])}</dd>{/if}
                                    {#if spell.healing?.[0]}<dt>Healing</dt><dd>{renderDamage(spell.healing[0])}</dd>{/if}
                                    {#if spell.higherLevel?.[0]}<dt>Per higher slot</dt><dd>{renderDamage(spell.higherLevel[0])}</dd>{/if}
                                    {#if spell.affects}<dt>Affects</dt><dd>{spell.affects}</dd>{/if}
                                    {#if spell.environment}<dt>Environment and details</dt><dd>{spell.environment}</dd>{/if}
                                    {#if free}<dt>Free</dt><dd>{free.title}, {free.left} left</dd>{/if}
                                </dl>
                                {#if spell.description}<Marked content={spell.description} />{/if}
                            </div>
                        {/if}
                    </li>
                {/each}
            </ul>
            </Section>
        {:else}
            <span class="note">No spells yet.</span>
        {/each}
        {#each casters as item (item.id)}
            <Section title={item.title}>
            {#if item.grants.charges.max > 0 && $rules.system}
                <Pool
                    title="Charges"
                    note={getChargesLine(item.grants.charges, $rules.system)}
                    max={item.grants.charges.max}
                    current={getChargesLeft(item)}
                    view="pips"
                    onput={current => putCharges(item, item.grants.charges.max - current)}
                />
            {/if}
            <ul>
                {#each item.grants.spells as spell (spell.name)}
                    <li class="spell">
                        <span class="spell-name">
                            <b>{spell.name}</b>
                            <span class="spell-sub">{getItemSpellLine(spell)}</span>
                        </span>
                        <IconBtn title="Cast {spell.name} from {item.title}" disabled={getChargesLeft(item) < spell.charges} onclick={() => castFrom(item, spell)}>
                            <Glyph name="sparkles" />
                        </IconBtn>
                    </li>
                {/each}
            </ul>
            </Section>
        {/each}
    </div>
    {/if}

    <Section title="Spell library">
        {#snippet actions()}
            <IconBtn title={libraryOpen ? 'Close the spell library' : 'Open the spell library'} expanded={libraryOpen} onclick={openLibrary}><Glyph name={libraryOpen ? 'fold' : 'unfold'} /></IconBtn>
        {/snippet}
        {#if libraryOpen}
        <div class="library">
            <p class="note">Spells from your own list and your tables that are not on the sheet. A spell is locked until you hold a slot of its level.</p>
            <div class="filters">
                {#if classes.length}
                    <span class="filter" role="group" aria-label="Library class">
                        <Chip on={libraryClass === ''} onclick={() => putQuery({libraryClass: null})}>All</Chip>
                        {#each classes as one (one.id)}
                            <Chip on={libraryClass === one.title} onclick={() => putQuery({libraryClass: libraryClass === one.title ? null : one.title})}>{one.title}</Chip>
                        {/each}
                    </span>
                {/if}
                <span class="filter" role="group" aria-label="Library level">
                    <Chip on={libraryLevel === ''} onclick={() => putQuery({libraryLevel: null})}>All</Chip>
                    {#each libraryLevels as one (one)}
                        <Chip on={libraryLevel === String(one)} onclick={() => putQuery({libraryLevel: libraryLevel === String(one) ? null : String(one)})}>{one === 0 ? 'Cantrips' : `Level ${one}`}</Chip>
                    {/each}
                    <Chip on={libraryLevel === 'locked'} onclick={() => putQuery({libraryLevel: libraryLevel === 'locked' ? null : 'locked'})}>Locked</Chip>
                </span>
                <span class="filter" role="group" aria-label="Library casting time">
                    <Chip on={libraryCast === ''} onclick={() => putQuery({libraryCast: null})}>Any</Chip>
                    {#each LIBRARY_CASTS as one (one.id)}
                        <Chip on={libraryCast === one.id} onclick={() => putQuery({libraryCast: libraryCast === one.id ? null : one.id})}>{one.title}</Chip>
                    {/each}
                </span>
            </div>
            {#each libraryGroups as group (group.level)}
                <Section title={group.level === 0 ? 'Cantrips' : `Level ${group.level}`} note={`${group.entries.length} ${group.entries.length === 1 ? 'spell' : 'spells'}`}>
                <ul>
                    {#each group.entries as one (one.id)}
                        {@const locked = isLocked(one)}
                        {@const owner = getPreparingClass(counts, one.classes, one.level)}
                        <li class="spell">
                            <span class="spell-name">
                                <b title={one.name}>{one.name}</b>
                                <span class="spell-sub">{[one.classes.join(' or '), one.school, locked ? `Needs a level ${one.level} slot` : ''].filter(Boolean).join(' · ')}</span>
                                <span class="spell-sub">{[one.casting_time, one.range_area, one.duration, one.is_concentration ? 'Concentration' : '', one.is_ritual ? 'Ritual' : ''].filter(Boolean).join(' · ')}</span>
                            </span>
                            <IconBtn title={locked ? `${one.name} needs a level ${one.level} slot` : owner === null ? `No class that casts ${one.name} has room. Remove a prepared ${one.level === 0 ? 'cantrip' : 'spell'} of that class first` : `Prepare ${one.name}`} disabled={locked || owner === null} onclick={() => postPrepared(one)}>
                                <Glyph name="add" />
                            </IconBtn>
                        </li>
                    {/each}
                </ul>
                </Section>
            {:else}
                <span class="note">{reached.length ? 'Nothing in the library matches.' : 'No spells to show.'}</span>
            {/each}
        </div>
        {/if}
    </Section>
    </div>
</div>

<style>
    .root {
        position: relative;
        width: 100%;
        display: grid;
        grid-template-columns: minmax(0, 18rem) minmax(0, 1fr);
        align-items: start;
        gap: var(--space-6);
        min-width: 0;
    }

    .casting {
        position: sticky;
        inset-block-start: var(--stick-top, calc(var(--space-7) + var(--space-4)));
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .setting {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
        padding-block-start: var(--space-2);
    }

    .setting-row {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        inline-size: 100%;
        min-block-size: 2.25rem;
        padding: var(--space-1) 0;
        border: none;
        background: var(--rule-fade) top / 100% var(--border-hair) no-repeat;
        font: inherit;
        font-size: var(--text-sm);
        color: var(--ink-dim);
        cursor: pointer;
        transition: color var(--speed) var(--ease);
    }

    .setting-row:hover,
    .setting-row[aria-expanded='true'] {
        color: var(--metal-bright);
    }

    .draft-note {
        margin: 0 0 var(--space-3);
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .hint {
        margin: 0;
        font-size: var(--text-sm);
        line-height: 1.5;
        color: var(--ink-dim);
    }

    .spell-label {
        font-size: var(--text-md);
    }

    .list-acts {
        display: flex;
        justify-content: flex-end;
    }

    .spell-acts {
        display: flex;
        flex: none;
        align-items: center;
        block-size: 2.25rem;
        margin-inline-start: auto;
    }

    .book {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
    }

    .figures {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(min(7rem, 100%), 1fr));
        gap: var(--space-2);
        margin: 0;
    }

    .figure {
        align-content: center;
        display: grid;
        gap: var(--space-0);
        text-align: center;
    }

    .figure dt {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .figure dd {
        margin: 0;
        font-family: var(--font-figures);
        font-size: var(--text-lg);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
    }

    .figure small {
        font-size: var(--text-xs);
        line-height: 1.3;
        color: var(--ink-faint);
    }

    .slots {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
    }

    .maxima {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(5rem, 1fr));
        gap: var(--space-2);
        padding-block: var(--space-2);
    }

    .classes {
        display: flex;
        flex-direction: column;
        align-items: flex-start;
        gap: var(--space-2);
        padding-block: var(--space-2);
    }

    .class-row {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(9rem, 100%), 1fr));
        align-items: end;
        gap: var(--space-2);
        inline-size: 100%;
    }

    .spent {
        margin: 0;
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .counts {
        display: flex;
        flex-direction: column;
        margin: 0;
        padding: 0;
        list-style: none;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .counts li {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: var(--space-2);
        padding-block: var(--space-1);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .counts b {
        font-family: var(--font-figures);
        font-weight: 600;
        font-variant-numeric: tabular-nums lining-nums;
        color: var(--metal-bright);
    }

    .library {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
        padding-block: var(--space-2);
    }

    .library .note {
        margin: 0;
    }

    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-3);
        min-width: 0;
    }

    .bar-search {
        display: flex;
        flex: 1 1 12rem;
        min-width: 0;
    }

    .bar-search > :global(*) {
        flex: 1;
        min-width: 0;
    }

    .filters {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    .filter {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .filter > :global(.dnd-button) {
        margin-inline-start: auto;
    }

    .draft {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(9rem, 100%), 1fr));
        gap: var(--space-3);
        align-items: end;
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .draft-acts {
        display: flex;
        gap: var(--space-2);
        grid-column: 1 / -1;
    }

    .note {
        font-size: var(--text-sm);
        color: var(--ink-faint);
    }

    .list {
        display: flex;
        flex-direction: column;
        min-width: 0;
    }

    ul {
        margin: 0;
        padding: 0;
        list-style: none;
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    .spell {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-3);
        min-width: 0;
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .spell b {
        font-family: var(--font-body);
        font-size: var(--text-sm);
        font-weight: 600;
        color: var(--ink);
    }

    .spell-name {
        display: flex;
        flex: 1 1 14rem;
        flex-direction: column;
        gap: var(--space-0);
        min-width: 0;
    }

    .spell-name > * {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .spell-school {
        display: flex;
        flex: none;
        font-size: var(--text-lg);
        color: var(--metal);
    }

    .spell-foot {
        display: flex;
        flex: 1 1 100%;
        flex-direction: column;
        gap: var(--space-0);
        min-width: 0;
    }

    .spell-terms {
        font-size: var(--text-sm);
        line-height: 1.5;
        color: var(--ink-faint);
    }

    .spell-dot {
        color: var(--ink-faint);
    }

    .spell-prepared {
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .bar-terms {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
        min-width: 0;
    }

    .figure-pick :global(.dnd-dropdown) {
        justify-self: center;
    }

    .figure-pick label {
        cursor: pointer;
    }

    .spell-sub {
        white-space: normal;
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .spell-stamp {
        align-self: flex-start;
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        font-size: var(--text-xs);
        color: var(--ink-faint);
        cursor: pointer;
        transition: color var(--speed) var(--ease);
    }

    .spell-stamp:hover {
        color: var(--ink);
    }

    .spell-stamp:focus-visible {
        outline: none;
        border-radius: var(--radius-sm);
        box-shadow: var(--focus-ring);
    }

    .spell-detail {
        display: flex;
        flex: 1 1 100%;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
        padding: 0;
        font-family: var(--font-prose);
        font-size: var(--text-sm);
        line-height: 1.65;
        color: var(--ink-dim);
    }

    .spell-detail :global(.dnd-facts) {
        font-family: var(--font-body);
    }

    @container page (max-width: 900px) {
        .root {
            grid-template-columns: minmax(0, 1fr);
        }

        .casting {
            position: static;
        }
    }

    @container page (max-width: 520px) {
        .spell-name {
            flex-basis: calc(100% - var(--space-7));
        }

        .spell-detail {
            padding-inline-start: 0;
        }
    }
</style>
