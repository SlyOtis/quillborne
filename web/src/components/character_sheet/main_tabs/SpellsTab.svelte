<script lang="ts">
  import { collapse } from "$lib/collapse";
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
  import {counted, deleteSpell, getCastingLines, getFeatLeft, getPreparedCounts, getPreparedLine, getPreparingClass, getSpellCasting, getStatisticLines, getUseLine, getUseTitle, hasPreparedRoom, postCast, postItemCast, postSpell, putCharges, putSlots, putSpell, putSpellcasting, rollAttack, rollDamage} from "$lib/engine";
  import {getCampaigns} from "$lib/api";
  import type {Spell} from "$lib/api/types";
  import {getCarriedSpell, getCastingKind, getReachedSpells, getSpellLevel} from "$lib/resources";
  import AdditionalSlots from "./AdditionalSlots.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Dropdown from "$components/ui/Dropdown.svelte";
  import Field from "$components/ui/Field.svelte";
  import Glyph, {type GlyphName} from "$components/ui/Glyph.svelte";
  import Picture from "$components/ui/Picture.svelte";
  import FrameBtn from "$components/ui/FrameBtn.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Fold from "$components/ui/Fold.svelte";
  import Picker, {type Pick} from "$components/ui/Picker.svelte";
  import Marked from "$components/Marked.svelte";
  import Menu from "$components/ui/Menu.svelte";
  import Section from "$components/ui/Section.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";
  import SearchInput from "$components/ui/SearchInput.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";
  import Table, {type TableColumn, type TableRow} from "$components/ui/Table.svelte";
  import type {DropdownOption} from "$components/ui/Dropdown.svelte";

  let {view = 'cards'}: {
    /** The design the tab is drawn in: cards, or the one page layout's panel, a slimmer casting panel and one row per spell whose chips, lines and stats open under it. */
    view?: 'cards' | 'rows'
  } = $props()

  const {info, spells, inventory, feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const LEVELS = [1, 2, 3, 4, 5, 6, 7, 8, 9]
  const ORDINALS = ['', '1st', '2nd', '3rd', '4th', '5th', '6th', '7th', '8th', '9th']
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

  const getPicks = (key: string) => ($query.get(key) ?? '').split(',').filter(Boolean)
  const levels = $derived(getPicks('spellLevel'))
  const kindsPicked = $derived(getPicks('spellKind'))
  const castTimes = $derived(getPicks('spellCast'))
  const casterPicked = $derived(getPicks('spellClass'))

  function putPicks(key: string, next: string[]) {
    putQuery({[key]: next.includes('') || next.length === 0 ? null : next.join(',')})
  }
  const asked = $derived(($query.get('spellSearch') ?? '').trim().toLowerCase())
  const order = $derived($query.get('spellSort') ?? '')
  const falling = $derived($query.get('spellOrder') === 'desc')
  const table = $derived($query.get('layout') === 'table')
  const chosenTerms = $derived(getQueryTerms($query, 'spellTerm'))
  let opened = $state<Record<string, boolean>>({})
  let statted = $state<Record<string, boolean>>({})
  let shut = $state<Record<string, boolean>>({library: true})
  let pickLevel = $state<number | null>(null)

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

  type SpellChip = {label: string, metal: boolean}

  const getSchoolGlyph = (school?: string): GlyphName => SCHOOL_GLYPHS[(school ?? '').trim().toLowerCase()] ?? 'sparkles'

  const getCastTitle = (castingTime: string) => CASTS.find(one => one.id === getCastingKind(castingTime))?.title ?? castingTime

  function getChips(spell: CharacterSpell): SpellChip[] {
    const row = rows.get(spell.spell_id ?? '')
    const cast = getCasting(spell)
    const owner = lines.find(line => line.id === spell.class)
    const time = row?.casting_time ? [getCastTitle(row.casting_time), spell.level === 0 ? 'At will' : ''].filter(Boolean).join(' · ') : ''
    return [
      {label: time, metal: true},
      {label: spell.concentration ? 'Concentration' : '', metal: false},
      {label: isRitual(spell) ? 'Ritual' : '', metal: false},
      {label: spell.alwaysPrepared ? 'Always prepared' : '', metal: false},
      {label: spell.attack ? `${sign(cast.attack)} to hit` : '', metal: false},
      {label: spell.save ? `${spell.save.toUpperCase()} save DC ${cast.saveDc}` : '', metal: false},
      {label: owner?.title ?? '', metal: false}
    ].filter(chip => chip.label)
  }

  function getKey(spell: CharacterSpell): string {
    const cast = getCasting(spell)
    const aim = spell.attack ? `${sign(cast.attack)} to hit` : spell.save ? `${spell.save.toUpperCase()} DC ${cast.saveDc}` : ''
    const hurt = spell.damage?.[0] ? renderDamage(spell.damage[0]) : spell.healing?.[0] ? `heals ${renderDamage(spell.healing[0])}` : ''
    return [aim, hurt].filter(Boolean).join(' · ')
  }

  const getQuiet = (cast: string, range: string, duration: string) => [cast ? getCastTitle(cast) : '', range, duration].filter(Boolean).join(' · ')

  const putTerm = (label: string) => putQueryTerm('spellTerm', label)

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
  const ability = $derived(attributes.find(one => one.id === ($info.spells?.modifier ?? '')))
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
    .filter(spell => (levels.length === 0 || levels.includes(String(spell.level ?? 0))) && (kindsPicked.length === 0 || kindsPicked.some(one => isKind(spell, one))) && (castTimes.length === 0 || castTimes.some(one => isKind(spell, one))) && (casterPicked.length === 0 || casterPicked.includes(spell.class ?? '')))
    .filter(spell => !asked || [spell.title, spell.school, spell.description].some(text => text?.toLowerCase().includes(asked)))
    .filter(spell => chosenTerms.length === 0 || chosenTerms.every(label => getChips(spell).some(chip => chip.label === label)))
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
      .filter(one => pickLevel === null || one.level === pickLevel)
      .map(one => ({id: one.id, mark: 'spell', word: getSpellLevel(one.level), name: one.name}))
  )

  async function openBlank(level?: number) {
    draft = level === undefined ? blank() : {...blank(), level}
    pickLevel = level ?? null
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

  const highestSlot = $derived(Math.max(0, ...LEVELS.filter(one => (spellcasting.slots?.[one] ?? 0) > 0)))
  const isLocked = (one: Spell) => one.level > highestSlot
  const unheld = $derived(reached.filter(one => !($spells ?? []).some(spell => spell.spell_id === one.id || spell.title.toLowerCase() === one.name.toLowerCase())))

  function getLibraryChips(one: Spell): SpellChip[] {
    const time = one.casting_time ? [getCastTitle(one.casting_time), one.level === 0 ? 'At will' : ''].filter(Boolean).join(' · ') : ''
    return [
      {label: time, metal: true},
      {label: one.is_concentration ? 'Concentration' : '', metal: false},
      {label: one.is_ritual ? 'Ritual' : '', metal: false},
      ...one.classes.map(word => ({label: word, metal: false}))
    ].filter(chip => chip.label)
  }

  const isLibraryKind = (one: Spell, id: string) =>
    id === 'concentration' ? one.is_concentration : id === 'ritual' ? one.is_ritual : getCastingKind(one.casting_time) === id

  const library = $derived(unheld
    .filter(one => (levels.length === 0 || levels.includes(String(one.level))) && (kindsPicked.length === 0 || kindsPicked.some(id => isLibraryKind(one, id))) && (castTimes.length === 0 || castTimes.some(id => getCastingKind(one.casting_time) === id)))
    .filter(one => casterPicked.length === 0 || classes.filter(entry => casterPicked.includes(entry.id)).some(entry => one.classes.some(word => word.toLowerCase() === entry.title.toLowerCase())))
    .filter(one => !asked || [one.name, one.school].some(text => text?.toLowerCase().includes(asked)))
    .filter(one => chosenTerms.length === 0 || chosenTerms.every(label => getLibraryChips(one).some(chip => chip.label === label)))
    .sort((a, b) => a.level - b.level || a.name.localeCompare(b.name)))
  const libraryRows = $derived<TableRow[]>(library.map(one => ({
    id: one.id,
    title: one.name,
    level: one.level > 0 ? one.level : 'Cantrip',
    school: one.school ?? '',
    cast: one.casting_time,
    range: one.range_area,
    duration: one.duration,
    components: one.components.join(', '),
    resolve: '',
    damage: '',
    used: ''
  })))

  function getAddLabel(level: number): string {
    if (level === 0) return counts.some(one => one.cantripsMax !== undefined && one.cantrips < one.cantripsMax) ? 'Add a cantrip' : ''
    return (spellcasting.slots?.[level] ?? 0) > 0 && counts.some(one => one.prepares !== undefined && one.prepared < one.prepares) ? `Prepare a level ${level} spell` : ''
  }

  async function openLibrary() {
    shut = {...shut, library: !shut.library}
    if (shut.library || reached.length) return
    try {
      reached = await getReachedSpells(await getCampaigns())
    } catch (reason) {
      note = `Your spells did not load: ${reason instanceof Error ? reason.message : String(reason)}`
    }
  }
</script>

{#snippet spellMore(spell: CharacterSpell)}
    {@const row = rows.get(spell.spell_id ?? '')}
    {@render chips(getChips(spell))}
    {#if row}
        <span class="spell-quiet">{getQuiet(row.casting_time, row.range_area, row.duration)}</span>
    {/if}
    <span class="spell-foot">
        <button type="button" class="spell-stamp dnd-when" aria-expanded={statted[spell.id] === true} title={getUseTitle(spell)} onclick={() => (statted = {...statted, [spell.id]: statted[spell.id] !== true})}>{getUseLine(spell, $clock)}</button>
        <div inert={statted[spell.id] !== true} use:collapse={{ open: statted[spell.id] === true }}>
            <dl class="dnd-facts">{#each getStatisticLines(spell, $clock) as stat (stat.label)}<dt>{stat.label}</dt><dd class="dnd-when" title={getWhenTitle(stat.at ?? '', $clock)}>{stat.value}</dd>{/each}</dl>
        </div>
        {#if spell.prepared_at && !spell.alwaysPrepared && spell.level > 0}
            <span class="spell-prepared dnd-when" title={getWhenTitle(spell.prepared_at ?? '', $clock)}>{getPreparedLine(spell, $clock)}</span>
        {/if}
    </span>
{/snippet}

{#snippet spellDetail(spell: CharacterSpell)}
    {@const row = rows.get(spell.spell_id ?? '')}
    {@const line = getCastLine(spell)}
    {@const free = getFree(spell)}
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
{/snippet}

{#snippet card(spell: CharacterSpell)}
    {@const open = getOpenSlots(spell)}
    {@const free = getFree(spell)}
    {@const more = [
        ...(spell.attack ? [{value: 'attack', label: 'Attack only, no slot spent'}] : []),
        ...(spell.damage?.length ? [{value: 'damage', label: 'Damage only, no slot spent'}] : []),
        ...(spell.level > 0 && open.length > 1 ? open.map(level => ({value: `slot:${level}`, label: `Cast with a level ${level} slot`, on: level === getSlot(spell)})) : []),
        ...(free && free.left > 0 ? [{value: 'free', label: `Cast free from ${free.title}, ${free.left} left`}] : []),
        ...(isRitual(spell) && spell.level > 0 ? [{value: 'ritual', label: 'Cast as a ritual, no slot'}] : []),
        ...(spell.alwaysPrepared || (!spell.prepared && !hasRoom(spell)) ? [] : [{value: 'prepare', label: spell.prepared ? 'Unprepare' : 'Prepare'}]),
        {value: 'edit', label: 'Edit the spell'},
        {value: 'remove', label: 'Remove the spell'}
    ]}
    {@const actSpell = (value: string) => value === 'attack' ? rollSpellAttack(spell) : value === 'damage' ? rollSpellDamage(spell) : value.startsWith('slot:') ? (picked = {...picked, [spell.id]: value.slice(5)}, cast(spell)) : value === 'free' ? cast(spell, true) : value === 'ritual' ? castRitual(spell) : value === 'prepare' ? putPrepared(spell) : value === 'edit' ? openSpell(spell) : deleteSpell(spell.id)}
    {#if view === 'rows'}
    <li use:counted={{part: 'spells', id: spell.id}}>
        <Fold
            variant="row"
            glyph={getSchoolGlyph(spell.school)}
            title={spell.title}
            count={getKey(spell)}
            open={opened[spell.id] === true}
            ontoggle={() => (opened = {...opened, [spell.id]: !opened[spell.id]})}
            menu={[{title: spell.title, items: more}]}
            onact={(value) => actSpell(value)}
        >
            {#snippet acts()}
                <IconBtn title="Cast {spell.title}{spell.level > 0 && open.length ? ` with a level ${getSlot(spell)} slot` : ''}" disabled={spell.level > 0 && !open.length} onclick={() => cast(spell)}><Glyph name="sparkles" /></IconBtn>
            {/snippet}
            {@render spellMore(spell)}
            {@render spellDetail(spell)}
        </Fold>
    </li>
    {:else}
    <li class="spell" use:counted={{part: 'spells', id: spell.id}}>
        <span class="spell-school"><Picture src={spell.image ?? ''} glyph={getSchoolGlyph(spell.school)} alt={spell.title} onput={(address) => putSpell({...spell, image: address})} /></span>
        <span class="spell-name">
            <b class="spell-label" title={spell.title}>{spell.title}</b>
        </span>
        <span class="spell-acts">
            <Menu label="More for {spell.title}" glyph="morevert" groups={[{title: spell.title, items: [{value: 'edit', label: 'Edit the spell'}, {value: 'remove', label: 'Remove the spell'}]}]} onpick={actSpell} />
            <IconBtn title="{opened[spell.id] ? 'Hide' : 'Show'} what {spell.title} does" expanded={opened[spell.id] === true} onclick={() => (opened = {...opened, [spell.id]: !opened[spell.id]})}>
                <Glyph name="info" />
            </IconBtn>
            {#if spell.attack}
                <IconBtn title="Attack only: roll to hit for {spell.title}, no slot spent" onclick={() => rollSpellAttack(spell)}>
                    <Glyph name="bullseye" />
                </IconBtn>
            {/if}
            {#if spell.damage?.length}
                <IconBtn title="Damage only: roll the damage of {spell.title}, no slot spent" onclick={() => rollSpellDamage(spell)}>
                    <Glyph name="flame" />
                </IconBtn>
            {/if}
            {#if spell.level > 0 && open.length > 1}
                {#each open.filter(level => level !== getSlot(spell)) as level (level)}
                    <IconBtn count={level} title="Cast {spell.title} with a level {level} slot" onclick={() => actSpell(`slot:${level}`)}><Glyph name="sparkles" /></IconBtn>
                {/each}
            {/if}
            {#if free}
                <IconBtn count={free.left} disabled={free.left === 0} title="Cast {spell.title} free from {free.title}, {free.left} left" onclick={() => cast(spell, true)}><Glyph name="star" /></IconBtn>
            {/if}
            {#if isRitual(spell) && spell.level > 0}
                <IconBtn title="Cast {spell.title} as a ritual, no slot spent, ten minutes longer" onclick={() => castRitual(spell)}><Glyph name="scroll" /></IconBtn>
            {/if}
            {#if !spell.alwaysPrepared && (spell.prepared || hasRoom(spell))}
                <IconBtn title={spell.prepared ? `Unprepare ${spell.title}` : `Prepare ${spell.title}`} onclick={() => putPrepared(spell)}><Glyph name={spell.prepared ? 'close' : 'add'} /></IconBtn>
            {/if}
            <FrameBtn
                filled
                title="Cast {spell.title}{spell.level > 0 && open.length ? ` with a level ${getSlot(spell)} slot` : ''}"
                disabled={spell.level > 0 && !open.length}
                onclick={() => cast(spell)}
            >
                <Glyph name="sparkles" />
            </FrameBtn>
        </span>
        {@render spellMore(spell)}
        {#if opened[spell.id]}
            <div class="spell-detail">
                {@render spellDetail(spell)}
            </div>
        {/if}
    </li>
    {/if}
{/snippet}

{#snippet libraryCard(one: Spell)}
    {@const locked = isLocked(one)}
    {@const owner = getPreparingClass(counts, one.classes, one.level)}
    <li class="spell" class:spell-locked={locked}>
        <span class="spell-school" title={one.school || 'Spell'}><Glyph name={getSchoolGlyph(one.school)} /></span>
        <span class="spell-name">
            <b class="spell-label" title={one.name}>{one.name}</b>
        </span>
        <span class="spell-acts">
            <IconBtn title={locked ? `${one.name} needs a level ${one.level} slot` : owner === null ? `No class that casts ${one.name} has room. Remove a prepared ${one.level === 0 ? 'cantrip' : 'spell'} of that class first` : `Add ${one.name} to the sheet`} disabled={locked || owner === null} onclick={() => postPrepared(one)}>
                <Glyph name="add" />
            </IconBtn>
        </span>
        {@render chips(getLibraryChips(one))}
        <span class="spell-quiet">{[getQuiet(one.casting_time, one.range_area, one.duration), locked ? `Needs a level ${one.level} slot` : ''].filter(Boolean).join(' · ')}</span>
    </li>
{/snippet}

{#snippet slotRow(level: number)}
    {@const max = spellcasting.slots?.[level] ?? 0}
    {@const left = Math.max(0, max - (spellcasting.expended?.[level] ?? 0))}
    {#if max > 0}
        <div class="slot-row">
            <span class="slot-level">{ORDINALS[level]}</span>
            <span class="slot-pips">
                {#each Array.from({length: max}, (_, at) => at) as at (at)}
                    <IconBtn title="{at < left ? 'Spend' : 'Restore'} a level {level} slot" onclick={() => putSlots(max - (at < left ? at : at + 1), level)}>
                        <span class="slot-pip" class:slot-pip-on={at < left}></span>
                    </IconBtn>
                {/each}
            </span>
        </div>
    {/if}
{/snippet}

{#snippet chips(list: SpellChip[])}
    {#if list.length}
        <span class="spell-chips">
            {#each list as chip (chip.label)}
                <Chip outline tone={chip.metal ? 'metal' : undefined} on={chosenTerms.includes(chip.label)} onclick={() => putTerm(chip.label)}>{chip.label}</Chip>
            {/each}
        </span>
    {/if}
{/snippet}

<div class="root" class:root-compact={view === 'rows'}>
    <div class="casting dnd-frame">
        <dl class="figures">
            <div class="figure dnd-frame dnd-frame-sm">
                <dt>Ability</dt>
                <dd class="figure-word">{ability ? `${ability.short.charAt(0)}${ability.short.slice(1).toLowerCase()} ${sign($rules.resolved?.scope[`mod.${ability.id}`] ?? 0)}` : 'None'}</dd>
            </div>
            <div class="figure dnd-frame dnd-frame-sm"><dt>Save DC</dt><dd>{lines[0]?.saveDc ?? saveDc ?? '--'}</dd></div>
            <div class="figure dnd-frame dnd-frame-sm"><dt>Attack</dt><dd>{sign(lines[0]?.attack ?? attack)}</dd></div>
            {#each lines.slice(1) as line (line.id)}
                <div class="figure dnd-frame dnd-frame-sm" title={line.note || undefined}><dt>{line.title}</dt><dd>{line.saveDc} / {sign(line.attack)}</dd></div>
            {/each}
        </dl>
        <span class="casting-label">Spell slots</span>
        <div class="slots">
            {#each LEVELS as level (level)}
                {@render slotRow(level)}
            {/each}
            <AdditionalSlots />
        </div>
        <p class="hint">Tap a pip to spend a slot, tap again to get it back. Slots return on a long rest. Cantrips are unlimited. Ritual spells cost no slot but take 10 extra minutes.</p>
        <button type="button" class="setting-row" aria-expanded={setting} onclick={() => (setting = !setting)}>
            <span class="casting-label">Casting setup</span>
            <Glyph name="chevrondown" />
        </button>
        <div inert={!setting} use:collapse={{ open: setting }}>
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
                {#if counts.length}
                    <ul class="counts">
                        {#each counts as one (one.id)}
                            <li><span>{one.title} prepared</span><b>{one.prepared}{one.prepares !== undefined ? ` / ${one.prepares}` : ''}</b></li>
                            <li><span>{one.title} cantrips</span><b>{one.cantrips}{one.cantripsMax !== undefined ? ` / ${one.cantripsMax}` : ''}</b></li>
                        {/each}
                    </ul>
                {/if}
                <span class="casting-label">Casting classes</span>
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
                <span class="casting-label">Slots per level</span>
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
                <Dropdown label="Level" glyph="sortnumericup" values={levels} options={[{value: '', label: 'All levels'}, ...[0, ...LEVELS].map(one => ({value: String(one), label: one === 0 ? 'Cantrips' : `Level ${one}`}))]} onpick={(next) => putPicks('spellLevel', next.includes('') && !levels.includes('') ? [] : next)} />
                <Dropdown label="Kind" glyph="blocks" values={kindsPicked} options={[{value: '', label: 'Any kind'}, ...QUALITIES.map(one => ({value: one.id, label: one.title}))]} onpick={(next) => putPicks('spellKind', next.includes('') ? [] : next)} />
                <Dropdown label="Cast time" glyph="clock" values={castTimes} options={[{value: '', label: 'Any cast time'}, ...CASTS.map(one => ({value: one.id, label: one.title}))]} onpick={(next) => putPicks('spellCast', next.includes('') ? [] : next)} />
                {#if classes.length > 1}
                    <Dropdown label="Class" glyph="group" values={casterPicked} options={[{value: '', label: 'Every class'}, ...classes.map(one => ({value: one.id, label: one.title}))]} onpick={(next) => putPicks('spellClass', next.includes('') ? [] : next)} />
                {/if}
                <Dropdown label="Sort" glyph="sort" value={order} options={ORDERS} onchange={(next) => putQuery({spellSort: next || null})} />
                <IconBtn title={falling ? 'Sorted falling: sort rising' : 'Sorted rising: sort falling'} onclick={() => putQuery({spellOrder: falling ? null : 'desc'})}><Glyph name={falling ? 'arrowdown' : 'arrowup'} /></IconBtn>
            {/snippet}
            <IconBtn title="Cards" active={!table} onclick={() => putQuery({layout: null}, 'push')}><Glyph name="list" /></IconBtn>
            <IconBtn title="Table" active={table} onclick={() => putQuery({layout: 'table'}, 'push')}><Glyph name="table" /></IconBtn>
        </ToggleGroup>
        {#if chosenTerms.length}
            <span class="bar-terms" role="group" aria-label="Showing">
                {#each chosenTerms as label (label)}
                    <Chip on>
                        {label}
                        {#snippet action()}
                            <IconBtn title="Stop showing only {label}" onclick={() => putTerm(label)}><Glyph name="close" /></IconBtn>
                        {/snippet}
                    </Chip>
                {/each}
            </span>
        {/if}
    </div>

    <BaseDialog isOpen={Boolean(draft)} onClose={() => (draft = null)} title={draft?.id ? `Edit ${draft.title || 'the spell'}` : 'Add a spell'} description={draft?.id ? 'Change what the spell does on this sheet; Save spell keeps it.' : 'Start from a spell you reach or fill one in by hand; Save spell puts it on this sheet.'} width="56rem">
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
        <form id="spell-draft" class="draft" onsubmit={event => { event.preventDefault(); saveDraft() }}>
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
        </form>
    {/if}
    {#snippet actions()}
        {#if draft}
            <Button size="sm" type="submit" form="spell-draft" disabled={!draft.title.trim()}>Save spell</Button>
        {/if}
    {/snippet}
    </BaseDialog>

    {#if note}
        <span class="note" role="status">{note}</span>
    {/if}

    <div class="list">
    {#if table}
        <Table columns={COLUMNS} rows={tableRows} emptyMessage={($spells ?? []).length ? 'No spells match.' : 'No spells yet.'} onrow={(row) => (opened = {...opened, [row.id]: !opened[row.id]})} />
    {:else}
        {#each groups as group (group.level)}
            {@const title = group.level === -1 ? 'Spells' : group.level === 0 ? 'Cantrips' : `Level ${group.level}`}
            {@const add = group.level >= 0 ? getAddLabel(group.level) : ''}
            <Section {title} note={`${group.entries.length} ${group.entries.length === 1 ? 'spell' : 'spells'}`} fold>
                {#snippet actions()}
                    <IconBtn title={group.level === -1 ? 'Add a spell' : group.level === 0 ? 'Add a cantrip' : `Add a level ${group.level} spell`} onclick={() => openBlank(group.level === -1 ? undefined : group.level)}><Glyph name="add" /></IconBtn>
                {/snippet}
                <ul>
                    {#each group.entries as spell (spell.id)}
                        {@render card(spell)}
                    {/each}
                    {#if add}
                        <li>
                            <button type="button" class="spell spell-add" onclick={() => openBlank(group.level)}>
                                <span class="spell-school"><Glyph name="add" /></span>
                                <span class="spell-name"><b class="spell-label">{add}</b></span>
                            </button>
                        </li>
                    {/if}
                </ul>
            </Section>
        {:else}
            <span class="note">No spells yet.</span>
        {/each}
    {/if}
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
                        <span class="spell-acts">
                            <FrameBtn filled title="Cast {spell.name} from {item.title}" disabled={getChargesLeft(item) < spell.charges} onclick={() => castFrom(item, spell)}>
                                <Glyph name="sparkles" />
                            </FrameBtn>
                        </span>
                    </li>
                {/each}
            </ul>
            </Section>
        {/each}

        <Section title="Spell library" note={shut.library ? undefined : `${library.length} ${library.length === 1 ? 'spell' : 'spells'}`}>
            {#snippet actions()}
                <IconBtn title={shut.library ? 'Open the spell library' : 'Close the spell library'} expanded={!shut.library} onclick={openLibrary}><Glyph name="chevrondown" /></IconBtn>
            {/snippet}
            {#if !shut.library}
                {#if table}
                    <Table columns={COLUMNS} rows={libraryRows} emptyMessage={reached.length ? 'Nothing in the library matches.' : 'No spells to show.'} />
                {:else}
                    <ul>
                        {#each library as one (one.id)}
                            {@render libraryCard(one)}
                        {:else}
                            <li class="note">{reached.length ? 'Nothing in the library matches.' : 'No spells to show.'}</li>
                        {/each}
                    </ul>
                {/if}
            {/if}
        </Section>
    </div>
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
        white-space: nowrap;
        color: var(--ink-faint);
        cursor: pointer;
        transition: color var(--speed) var(--ease);
    }

    .setting-row:hover,
    .setting-row[aria-expanded='true'] {
        color: var(--metal-bright);
    }

    .hint {
        margin: 0;
        font-size: var(--text-sm);
        line-height: 1.5;
        color: var(--ink-dim);
    }

    .spell-label {
        font-size: var(--text-lg);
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
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: var(--space-2);
        margin: 0;
    }

    .figure {
        align-content: center;
        display: grid;
        gap: var(--space-0);
        padding: var(--space-2) var(--space-1);
        border-radius: var(--radius-md);
        background: var(--ground-lift);
        text-align: center;
    }

    .figure dt,
    .casting-label {
        font-family: var(--font-display);
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .figure dd {
        margin: 0;
        font-family: var(--font-figures);
        font-size: var(--text-xl);
        font-weight: 700;
        font-variant-numeric: lining-nums tabular-nums;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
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
        font-weight: 700;
        font-variant-numeric: tabular-nums lining-nums;
        color: var(--metal-bright);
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

    .note {
        font-size: var(--text-sm);
        color: var(--ink-faint);
    }

    .list {
        display: flex;
        flex-direction: column;
        gap: var(--space-5);
        min-width: 0;
    }

    .figure-word {
        font-variant-caps: small-caps;
    }

    .slot-row {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        min-block-size: 2.25rem;
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .slot-row:last-of-type {
        background-image: none;
    }

    .slot-level {
        font-family: var(--font-display);
        font-size: var(--text-md);
        font-weight: 600;
        font-variant-caps: small-caps;
        color: var(--ink);
    }

    .slot-pips {
        display: flex;
        flex-wrap: wrap;
        justify-content: flex-end;
    }

    .slot-pip {
        display: block;
        box-sizing: border-box;
        inline-size: 1.25rem;
        block-size: 1.25rem;
        border: var(--border-hair) solid var(--metal);
        border-radius: var(--radius-pill);
        transition: background-color var(--speed) var(--ease);
    }

    .slot-pip-on {
        background: var(--metal);
    }

    .spell-chips {
        display: flex;
        flex: 1 1 100%;
        flex-wrap: wrap;
        gap: var(--space-1);
        min-width: 0;
    }

    .spell-quiet {
        flex: 1 1 100%;
        min-width: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .spell-add {
        inline-size: 100%;
        border: none;
        font: inherit;
        text-align: start;
        color: var(--ink-faint);
        cursor: pointer;
        transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
    }

    .spell-add:hover {
        background: var(--ground-lift);
        color: var(--ink);
    }

    .spell-add:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .spell-locked {
        opacity: 0.6;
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
        color: var(--ink-faint);
    }

    .spell-foot {
        display: flex;
        flex: 1 1 100%;
        flex-direction: column;
        gap: var(--space-0);
        min-width: 0;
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
        font-family: var(--font-body);
        font-size: var(--text-md);
        line-height: 1.6;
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

    .root-compact {
        grid-template-columns: minmax(0, 1fr);
        gap: var(--space-3);
    }

    .root-compact .casting {
        position: static;
        gap: var(--space-2);
        padding: var(--space-2) var(--space-3);
    }

    .root-compact .figures {
        grid-template-columns: repeat(auto-fit, minmax(min(5rem, 100%), 1fr));
        gap: var(--space-1);
    }

    .root-compact .figure {
        padding: var(--space-1) 0;
    }

    .root-compact .figure dd {
        font-size: var(--text-md);
    }

    .root-compact .slot-row {
        min-block-size: 1.75em;
    }

    .root-compact .slot-level {
        font-size: var(--text-sm);
    }

    .root-compact .book,
    .root-compact .list {
        gap: var(--space-2);
    }

    .root-compact ul {
        gap: 0;
    }
</style>
