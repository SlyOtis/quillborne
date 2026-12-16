<script lang="ts">
  import * as api from '$lib/api'
  import { getAssets, getCampaign, getCampaignId, getCampaignVehiclesStream, getCharacter, postCharacterCopy, postFile, putCharacterLayout, putCharacterPlayed, putProfilePreferences, putProfileRecentCharacters } from '$lib/api'
  import type { Character, UserPreferences } from '$lib/api/types'
  import { getTheme, setTheme, sheetLayout, SHEET_LAYOUTS } from "$lib/dialogs/theme";
  import PlainBox from "$character-sheet/PlainBox.svelte";
  import Skills from "$character-sheet/Skills.svelte";
  import DefensesNConditions from "$character-sheet/DefensesNConditions.svelte";
  import Initiative from "$character-sheet/Initiative.svelte";
  import Inspiration from "$character-sheet/Inspiration.svelte";
  import SavingThrows from "$character-sheet/SavingThrows.svelte";
  import Abilities from "$character-sheet/Abilities.svelte";
  import Senses from "$character-sheet/Senses.svelte";
  import Proficiencies from "$character-sheet/Proficiencies.svelte";
  import RulePanels from "$character-sheet/RulePanels.svelte";
  import HitPoints from "$character-sheet/HitPoints.svelte";
  import ShortRestDialog from "$components/ShortRestDialog.svelte";
  import type {CharacterContext} from "$lib/types";
  import InventoryTab from "$character-sheet/main_tabs/InventoryTab.svelte";
  import FeaturesTab from "$character-sheet/main_tabs/FeaturesTab.svelte";
  import BackgroundTab from "$character-sheet/main_tabs/BackgroundTab.svelte";
  import Bestiary from "$character-sheet/Bestiary.svelte";
  import ActionsTab from "$character-sheet/main_tabs/ActionsTab.svelte";
  import SpellsTab from "$character-sheet/main_tabs/SpellsTab.svelte";
  import AdditionalSlots from "$character-sheet/main_tabs/AdditionalSlots.svelte";
  import Background from "$components/Background.svelte";
  import { characterWriteError, getCharacterStore, getFeatLeft, getHeld, postLongRest, putFeatureSpent, putSheetReset, putLoadedCharacter, rollView, setCharacterReadOnly } from "$lib/engine";
  import Held from "$character-sheet/Held.svelte";
  import Carried from "$character-sheet/Carried.svelte";
  import { getRulesStore } from "$lib/rules/store";
  import { getArmorClassBreakdown } from "$lib/rules/sheet";
  import { setContext, onDestroy, onMount, untrack, type Snippet } from "svelte";
  import { fly } from "svelte/transition";
  import Overlay from "$components/Overlay.svelte";
  import { putQuery, query, sidebarStore } from "$lib/navigation";
  import { uiStore, anyDialogOpen, menuView, soundBoard, postNotice, sheetViews } from "$lib/stores/ui.store";
  import { navigate, resolvedRoute } from "sly-svelte-location-router";
  import Shell from "$components/ui/Shell.svelte";
  import VehiclesPage from "./VehiclesPage.svelte";
  import VehiclePage from "./VehiclePage.svelte";
  import Portrait, { PORTRAIT_FRAMES } from "$components/ui/Portrait.svelte";
  import Stat from "$components/ui/Stat.svelte";
  import Drawer from "$components/ui/Drawer.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Field from "$components/ui/Field.svelte";
  import Button from "$components/ui/Button.svelte";
  import Pool from "$components/ui/Pool.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";
  import Meter from "$components/ui/Meter.svelte";
  import PageTab, { type PageTabItem } from "$components/ui/PageTab.svelte";
  import DynamicGrid from "$components/ui/DynamicGrid.svelte";
  import Fold from "$components/ui/Fold.svelte";
  import PillTabs from "$components/ui/PillTabs.svelte";
  import type { DynamicGridItem, DynamicGridMode, DynamicGridPlacement } from "$lib/dynamic-grid";
  import BaseDialog from "$components/BaseDialog.svelte";
  import MediaDialog from "$components/MediaDialog.svelte";
  import GalleryDialog from "$components/GalleryDialog.svelte";
  import type { MarMediaAsset } from "@nimling/marblocks/core";
  import { postUIAction } from "$lib/chat";
  import { user, userProfile } from "$lib/stores/auth.store";
  import { currentCharacterId, getRecentCharacters } from "$lib/stores/character.store";

  const characterId = untrack(() => $resolvedRoute.path.split('/')[3]) || "local";

  let campaign = $state<{ id: string, name: string } | null>(null);
  let fleet = $state<number | null>(null);
  let sheetRow = $state<{ owner_id?: string } | null>(null);
  const campaignId = $derived(sheetRow && $userProfile ? getCampaignId(sheetRow, $userProfile) : undefined);

  $effect(() => {
    if (campaignId === undefined) return;
    if (!campaignId) {
      fleet = 0;
      return;
    }
    let gone = false;
    getCampaign(campaignId)
      .then((found) => {
        if (gone) return;
        campaign = found && { id: found.id, name: found.name };
        if (!found) fleet = 0;
      })
      .catch(() => {
        if (gone) return;
        campaign = null;
        fleet = 0;
      });
    return () => (gone = true);
  });

  const VIEWS = [{ id: 'sheet', label: 'Character', glyph: 'character' }, { id: 'bestiary', label: 'Bestiary', glyph: 'bestiary' }, { id: 'dock', label: 'Dock', glyph: 'anchor' }] as const;
  const sheetPath = `/main/character/${characterId}`;
  const dockPath = `${sheetPath}/dock`;
  const tail = $derived($resolvedRoute.path.split('/').filter(Boolean).slice(3));
  const view = $derived(tail[0] === 'dock' || tail[0] === 'bestiary' ? tail[0] : 'sheet');
  const vessel = $derived(tail[1] ?? '');
  const views = $derived(VIEWS.filter((one) => one.id === 'sheet' || (one.id === 'bestiary' ? Boolean(campaign) : Boolean(fleet))));

  $effect(() => {
    sheetViews.set({ characterId, views: views.length > 1 ? [...views] : [] });
  });

  function openView(next: string) {
    if (next !== view || vessel) navigate(next === 'sheet' ? sheetPath : `${sheetPath}/${next}`);
  }

  $effect(() => {
    if (!campaign) return;
    return getCampaignVehiclesStream(campaign.id, (vehicles) => (fleet = vehicles.length));
  });

  $effect(() => {
    if (view === 'dock' && fleet === 0) openView('sheet');
    if (view === 'bestiary' && fleet === 0 && !campaign) openView('sheet');
  });
  const {unsubscribe, ...chStore} = getCharacterStore(characterId)
  const unsubscribeSidebar = sidebarStore.subscribe(() => {});

  setContext<CharacterContext>('character', chStore);
  soundBoard.set(chStore.soundBoard);
  const rules = getRulesStore(chStore);
  setContext('rules', rules);
  setContext('sidebar', sidebarStore)
  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen;
    },
    setDialogState: uiStore.setDialogState
  });

  const {info, inventory, feats, special} = chStore;

  let loaded = $state(false);
  let missing = $state("");

  const PAGES: PageTabItem[] = [
    { id: 'overview', label: 'Overview', glyph: 'character' },
    { id: 'actions', label: 'Actions', glyph: 'weapon' },
    { id: 'spells', label: 'Spells', glyph: 'sparkles' },
    { id: 'features', label: 'Features', glyph: 'book' },
    { id: 'items', label: 'Items', glyph: 'backpack' },
    { id: 'story', label: 'Story', glyph: 'scroll' }
  ];
  const carved = $derived($sheetLayout === 'sheet');
  const paged = $derived(loaded && view === 'sheet' && !missing);
  const leaf = $derived(PAGES.find((one) => one.id === $query.get('tab'))?.id ?? PAGES[0].id);
  const kin = $derived([`Level ${$info.level || 1} ${$info.race?.name || 'Unknown'}`, $info.class?.name || 'Unknown', [$info.size, $info.creatureType].filter(Boolean).join(' '), $info.alignment].filter(Boolean).join(' · '));
  const opened = $derived(view === 'sheet' ? (leaf === PAGES[0].id ? '' : PAGES.find((one) => one.id === leaf)?.label ?? '') : VIEWS.find((one) => one.id === view)?.label ?? '');
  const focus = $derived(getHeld($info, Date.now()).find((one) => one.kind === 'concentration'));
  const crowned = $derived(carved || leaf === PAGES[0].id);
  const SLOT_LEVELS = [1, 2, 3, 4, 5, 6, 7, 8, 9];
  const limited = $derived($feats.filter((feat) => feat.uses && !feat.uses.pool && feat.uses.max > 0));
  const counters = $derived($rules.resolved?.pools.filter((pool) => !['hitPoints', 'hitDice', 'inspiration'].includes(pool.id) && pool.max > 0) ?? []);


  const DESK = PAGES.filter((one) => one.id !== 'overview').map((one) => ({ value: one.id, label: one.label, glyph: one.glyph }));
  const desk = $derived(DESK.find((one) => one.value === leaf)?.value ?? DESK[0].value);

  function openLeaf(next: string) {
    putQuery({ tab: next === PAGES[0].id ? null : next }, 'push');
  }

  async function putPreferences(next: Partial<UserPreferences>) {
    const held: Partial<UserPreferences> = { ...$userProfile?.preferences, sheet_layout: $sheetLayout };
    if ((Object.keys(next) as (keyof UserPreferences)[]).every((key) => held[key] === next[key])) return;
    userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, ...next } } : profile));
    await putProfilePreferences({ ...$userProfile?.preferences, ...next })
      .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)));
  }

  onMount(() => {
    setTheme(getTheme());

    getCharacter(characterId)
      .then((document) => {
        if (!document?.character) {
          missing = "That character does not exist, or it is not shared with you.";
          return;
        }

        setCharacterReadOnly(document.user_id !== $user?.user_id);
        putLoadedCharacter(document.character, document.revision);
        ownerId = document.user_id;
        layout = document.metadata.layout ?? {};
        currentCharacterId.set(characterId);
        putProfileRecentCharacters(getRecentCharacters($userProfile?.preferences?.recent_characters ?? [], characterId))
          .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)));
        if (document.user_id === $user?.user_id) {
          putCharacterPlayed(characterId)
            .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)));
        } else {
          postNotice("Another player's character. You can read the sheet, but only they can change it.");
        }

        sheetRow = document;
      })
      .catch((reason) => (missing = reason instanceof Error ? reason.message : String(reason)))
      .finally(() => (loaded = true));
  });

  function stepNumber(input: HTMLInputElement, delta: number) {
    const min = input.min === '' ? -Infinity : Number(input.min);
    const max = input.max === '' ? Infinity : Number(input.max);
    input.value = String(Math.min(max, Math.max(min, (Number(input.value) || 0) + delta)));
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.dispatchEvent(new Event('change', { bubbles: true }));
  }

  function isNumberField(target: EventTarget | null): target is HTMLInputElement {
    return target instanceof HTMLInputElement && target.type === 'number' && target.classList.contains('dnd-num');
  }

  function wheelNumber(event: WheelEvent) {
    if (!isNumberField(event.target) || event.deltaY === 0) return;
    event.preventDefault();
    stepNumber(event.target, event.deltaY < 0 ? 1 : -1);
  }

  function keyNumber(event: KeyboardEvent) {
    if (!isNumberField(event.target)) return;
    if (event.key === 'ArrowRight') stepNumber(event.target, 1);
    else if (event.key === 'ArrowLeft') stepNumber(event.target, -1);
    else return;
    event.preventDefault();
  }

  $effect(() => {
    window.addEventListener('wheel', wheelNumber, { passive: false });
    window.addEventListener('keydown', keyNumber);
    return () => {
      window.removeEventListener('wheel', wheelNumber);
      window.removeEventListener('keydown', keyNumber);
    };
  });

  onDestroy(() => {
    currentCharacterId.set(null);
    soundBoard.set(null);
    sheetViews.set(null);
    unsubscribe();
    unsubscribeSidebar();
  });

  let ownerId = $state('')
  let naming = $state(false)
  let draftName = $state('')
  let nameInput = $state<HTMLInputElement>()
  let deleting = $state(false)
  let working = $state(false)

  const owned = $derived(Boolean(ownerId) && ownerId === $user?.user_id)
  const reading = $derived(Boolean(ownerId) && !owned)

  const EDITS = 'input, select, textarea, [contenteditable="true"]'
  const BROWSE = '[role="tab"], [aria-expanded]'

  function still(node: HTMLElement, on: boolean) {
    const mark = () => {
      if (!on) return
      for (const one of node.querySelectorAll<HTMLElement>(EDITS)) {
        if (one instanceof HTMLSelectElement || (one instanceof HTMLInputElement && ['checkbox', 'radio', 'range', 'file'].includes(one.type))) one.disabled = true
        else if (one instanceof HTMLInputElement || one instanceof HTMLTextAreaElement) one.readOnly = true
        else one.contentEditable = 'false'
      }
    }
    const block = (event: Event) => {
      const target = event.target as HTMLElement
      if (!on || target.closest(BROWSE)) return
      if (!target.closest('button, [role="button"], label, input, select, textarea')) return
      event.preventDefault()
      event.stopPropagation()
    }
    const watch = new MutationObserver(mark)
    watch.observe(node, { childList: true, subtree: true })
    node.addEventListener('click', block, true)
    mark()

    return {
      update(next: boolean) {
        on = next
        mark()
      },
      destroy() {
        watch.disconnect()
        node.removeEventListener('click', block, true)
      }
    }
  }

  $effect(() => {
    if (naming) nameInput?.focus()
  })

  function openName() {
    draftName = $info.name
    naming = true
  }

  function putName() {
    const name = draftName.trim()
    naming = false
    if (!name || name === $info.name) return
    info.update((state) => ({...state, name}))
  }

  function keyName(event: KeyboardEvent) {
    if (event.key === 'Enter') putName()
    if (event.key !== 'Escape') return
    draftName = $info.name
    naming = false
  }

  function postCopy() {
    if (working) return
    working = true

    postCharacterCopy(characterId)
      .then((copyId) => window.location.assign(`/main/character/${copyId}`))
      .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)))
      .finally(() => (working = false))
  }

  function deleteCharacter() {
    if (working) return
    working = true

    api.deleteCharacter(characterId)
      .then(() => {
        deleting = false
        navigate('/main')
      })
      .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)))
      .finally(() => (working = false))
  }

  let room = $state(0)
  let shut = $state<Record<string, boolean>>({})

  const tight = $derived(room > 0 && room < 760)

  const ROW = 4
  const GAP = 8
  let heights = $state<Record<string, number>>({})
  let natural = $state<Record<string, number>>({})

  $effect(() => {
    for (const [id, height] of Object.entries(heights)) {
      const rows = Math.ceil((height + GAP) / (ROW + GAP))
      if (untrack(() => natural[id]) !== rows) natural = { ...untrack(() => natural), [id]: rows }
    }
  })

  const sheetPlaces: DynamicGridItem[] = [
    { id: 'saves', x: 0, y: 0, w: 3, h: 12, minW: 2, minH: 9 },
    { id: 'skills', x: 0, y: 12, w: 3, h: 78, minW: 2, minH: 18 },
    { id: 'rules', x: 3, y: 78, w: 9, h: 21, minW: 3, minH: 9 }
  ]
  let layout = $state<Record<string, { x: number; y: number; w: number; h: number }>>({})
  let arranging = $state(false)
  let gridMode = $state<DynamicGridMode>('fixed')
  const rulePanels = $derived($rules.resolved?.panels.filter((panel) => !['abilities', 'defence', 'saves', 'senses'].includes(panel.id)) ?? [])
  let sized = $state<string[]>([])

  function putLayout(placements: DynamicGridPlacement[], resized = false) {
    const next = { ...layout }
    for (const { id, x, y, w, h } of placements) {
      const before = places.find((one) => one.id === id)
      if (resized && before && (before.h !== h || before.w !== w) && !sized.includes(id)) sized = [...sized, id]
      next[id] = { x, y, w, h: sized.includes(id) ? h : 0 }
    }
    layout = next
    putCharacterLayout(characterId, next)
      .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)))
  }

  let picking = $state(false)
  let viewing = $state(false)
  const portraits = $derived([...new Set([$info.imageUrl, ...($info.pictures ?? []).map((one) => one.url)].filter((one): one is string => Boolean(one)))])
  let shortResting = $state(false)

  let resetting = $state(false)
  let resetTimer: ReturnType<typeof setTimeout> | undefined

  function resetSheet() {
    clearTimeout(resetTimer)
    if (!resetting) {
      resetting = true
      resetTimer = setTimeout(() => (resetting = false), 3000)
      return
    }
    resetting = false
    putSheetReset()
  }

  function longRest() {
    if (!$rules.resolved) return
    postLongRest($rules.resolved)
  }

  function putPortrait(asset: MarMediaAsset | null) {
    picking = false
    if (!asset) return
    info.update((state) => ({...state, imageUrl: asset.url}))
  }

  const bespokeSlots = ['initiative', 'armorClass', 'speed', 'maxHitPoints']

  const slots = $derived($rules.resolved?.derived.filter((entry) => !bespokeSlots.includes(entry.id)) ?? [])
  const bespoke = (id: string) => $rules.resolved?.derived.find((entry) => entry.id === id)?.value
  const speed = $derived($rules.resolved?.speeds[0])
  const armor = $derived($rules.resolved ? getArmorClassBreakdown($inventory, $rules.resolved) : null)
  let armorOpen = $state(false)
  const wrapped = $derived(5 - slots.length < 2)
  const slotPlaces = $derived<DynamicGridItem[]>([
    { id: 'hp', x: 3, y: 0, w: 2, h: 12, minW: 2, minH: 9 },
    ...['initiative', 'armor', ...slots.map((slot) => slot.id)].map((id, at) => ({ id: `slot/${id}`, x: 5 + at, y: 0, w: 1, h: 12, minW: 1, minH: 9 })),
    wrapped
      ? { id: 'defences', x: 3, y: 12, w: 9, h: 12, minW: 2, minH: 9 }
      : { id: 'defences', x: 7 + slots.length, y: 0, w: 5 - slots.length, h: 12, minW: 2, minH: 9 },
    { id: 'actions', x: 3, y: wrapped ? 24 : 12, w: 9, h: 66, minW: 4, minH: 24 }
  ])
  const grownPlaces = $derived([...sheetPlaces, ...slotPlaces].filter((place) => place.id !== 'rules' || rulePanels.length > 0).map((place) => {
    const own = layout[place.id]
    const grown = place.id === 'actions' ? undefined : natural[place.id]
    const h = own && own.h > 0 ? Math.max(own.h, grown ?? 1) : (grown ?? place.h)
    return { ...place, ...own, h }
  }))
  const columnFoot = $derived(grownPlaces.filter((place) => place.x === 0).reduce((all, place) => all + place.h, 0))
  const inRow = (id: string) => id === 'hp' || id.startsWith('slot/') || (id === 'defences' && !wrapped)
  const slotRow = $derived(Math.max(0, ...grownPlaces.filter((place) => inRow(place.id)).map((place) => place.h)))
  const actionsTop = $derived(slotRow + (wrapped ? Math.max(0, ...grownPlaces.filter((place) => place.id === 'defences').map((place) => place.h)) : 0))
  const places = $derived(grownPlaces.map((place) => {
    if (place.id === 'actions' && !(layout.actions?.h > 0)) return { ...place, h: Math.max(place.minH ?? 1, columnFoot - actionsTop) }
    if (inRow(place.id) && !(layout[place.id]?.h > 0)) return { ...place, h: Math.max(place.minH ?? 1, slotRow) }
    return place
  }))


  let imageUrl = $derived.by(() => {
    if ($info.state?.image?.overlay === false) {
      return $info.state.image.url!!
    }

    for (let condition of $info.conditions) {
      if (condition?.image?.overlay === false) {
        return condition.image.url!!
      }
    }

    return $info.imageUrl
  })
</script>

<Overlay />

{#snippet saves()}<SavingThrows/>{/snippet}
{#snippet ruleBlocks()}<RulePanels skip={['abilities', 'defence', 'saves', 'senses']}/>{/snippet}
{#snippet skills()}<Skills/>{/snippet}
{#snippet defences()}
  <DefensesNConditions />
{/snippet}
{#snippet tabs()}
  <section class="sheet-desk" class:sheet-desk-held={!tight} aria-label="Actions and inventory">
    <PillTabs value={desk} options={DESK} name="sheet-desk" onchange={openLeaf} />
    {#key desk}
      <div class="sheet-desk-pane" role="tabpanel" id="sheet-desk-panel-{desk}" aria-labelledby="sheet-desk-tab-{desk}" in:fly={{ y: 8, duration: 180 }}>
        {@render part(desk)}
      </div>
    {/key}
  </section>
{/snippet}

{#snippet group(id: string, title: string, body: Snippet)}
  {#if tight}
    <Fold {title} open={shut[id] !== true} ontoggle={() => (shut = { ...shut, [id]: shut[id] !== true })}>
      {@render body()}
    </Fold>
  {:else}
    {@render body()}
  {/if}
{/snippet}

{#snippet hitPoints()}
  <div class="sheet-still" class:sheet-still-on={reading} use:still={reading}>
    <HitPoints onrest={() => (shortResting = true)} />
  </div>
{/snippet}

{#snippet vitals()}
  {@render hitPoints()}
  {@render armorStat()}
  <Initiative initiative={bespoke('initiative') ?? $info.initiative}/>
  {@render paceStats()}
  {#each slots as slot (slot.id)}
    <PlainBox value={slot.value} title={slot.title} subTitle={slot.unit}/>
  {/each}
{/snippet}
{#snippet part(id: string)}
  {#if id === 'overview'}
    <Held />
    <div class="sheet-vitals" style:--sheet-tiles={4 + slots.length}>{@render vitals()}</div>
    <Carried />
    <div class="sheet-stats">
      <Abilities/>
    </div>
    <div class="sheet-columns">
      <div class="sheet-stack">
        {@render saves()}
        <DefensesNConditions part="defences" />
      </div>
      {@render skills()}
      <div class="sheet-stack">
        <Senses />
        <Proficiencies />
      </div>
    </div>
    <DefensesNConditions part="conditions" />
    {@render ruleBlocks()}
  {:else if id === 'actions'}
    <ActionsTab/>
  {:else if id === 'spells'}
    <SpellsTab/>
  {:else if id === 'features'}
    <FeaturesTab/>
  {:else if id === 'items'}
    <InventoryTab/>
  {:else if id === 'story'}
    <BackgroundTab />
  {/if}
{/snippet}

{#snippet face(size: 'sm' | 'md')}
  <button
    type="button"
    class="sheet-face"
    class:sheet-face-crest={size === 'sm'}
    title="View portrait"
    disabled={portraits.length === 0}
    onclick={() => (viewing = true)}
  >
    <Portrait
      src={$info.imageUrl}
      alt={$info.name || 'Character'}
      frame={PORTRAIT_FRAMES.find((choice) => choice.id === $info.imageFrame)?.id ?? 'arch'}
      {size}
    />
  </button>
{/snippet}

{#snippet named()}
  {#if naming}
    <Field label="Name" id="character-name">
      <input
        id="character-name"
        type="text"
        bind:this={nameInput}
        bind:value={draftName}
        onkeydown={keyName}
        onblur={putName}
      />
    </Field>
  {:else}
    <h1 class="dnd-heading sheet-name">{$info.name || 'Unnamed Character'}</h1>
  {/if}
  <IconBtn title="Change design" onclick={() => postUIAction('openThemeDialog')}>
    <Glyph name="gear" />
  </IconBtn>
{/snippet}

{#snippet armorStat()}
  <Stat label="Armor" value={bespoke('armorClass') ?? $info.ac} glyph="shield" tone="metal" frame="shield" title="Show armor class" onclick={() => (armorOpen = true)} />
{/snippet}

{#snippet paceStats()}
  <PlainBox value={$rules.resolved?.proficiency ?? $info.proficiencyBonus}
            title="Proficiency"
            prefix="+"
            glyph="star"
  />
  {#if speed}
    <Stat over={speed.title} value={speed.value} unit={speed.unit} label="Speed" glyph="sportshoe" frame="shield" />
  {:else}
    <Stat over="Walking" value={$info.speed} label="Speed" glyph="sportshoe" frame="shield" />
  {/if}
{/snippet}

{#snippet marks()}
  <span class="sheet-marks" aria-label="Spell slots and limited use features">
    {#each SLOT_LEVELS as level (level)}
      <AdditionalSlots {level} view="dots" />
    {/each}
    <AdditionalSlots view="dots" />
    <Inspiration />
    {#each limited as feat (feat.id)}
      {@const own = (feat.uses?.options ?? []).filter((one) => one.max !== undefined)}
      {#if own.length}
        {#each own as option (option.id)}
          <Pool title={option.title} max={option.max ?? 0} current={getFeatLeft($feats, feat, option)} view="dots" onput={(current) => putFeatureSpent(feat.id, (option.max ?? 0) - current, option.id)} />
        {/each}
      {:else}
        <Pool title={feat.title} max={feat.uses?.max ?? 0} current={getFeatLeft($feats, feat)} view="dots" onput={(current) => putFeatureSpent(feat.id, (feat.uses?.max ?? 0) - current)} />
      {/if}
    {/each}
    {#if $special && $special.max > 0}
      <Pool title={$special.name} note={$special.regain} max={$special.max} current={$special.current} view="dots" onput={(current) => special.update((held) => ({ ...held, current }))} />
    {/if}
    {#each counters as pool (pool.id)}
      <Pool title={pool.title} note={pool.description} max={pool.max} current={pool.remaining} view="dots" />
    {/each}
  </span>
{/snippet}

{#snippet rests()}
  <span class="sheet-still" class:sheet-still-on={reading} use:still={reading}>
    {@render marks()}
    <IconBtn title="Short rest" tone="ink" frame="corners" disabled={!$rules.resolved} onclick={() => (shortResting = true)}>
      <Glyph name="bonfire" size="sm" />
    </IconBtn>
    <IconBtn title="Long rest" frame="corners" disabled={!$rules.resolved} onclick={longRest}>
      <Glyph name="moon" size="sm" />
    </IconBtn>
  </span>
{/snippet}

{#snippet alarm()}
  {#if $characterWriteError}
    <p class="sheet-alarm" role="alert">{$characterWriteError}</p>
  {/if}
{/snippet}

{#snippet nav()}
  <nav class="sheet-nav" class:dnd-rail={true} aria-label="Sheet pages">
    {#if !carved}
      <span class="sheet-nav-tabs"><PageTab value={leaf} tabs={PAGES} onchange={openLeaf} /></span>
    {/if}
    <span class="sheet-pills" aria-label="Hit points and armor class">
      {#if !crowned}
        <span class="sheet-pill sheet-pill-name">{$info.name || 'Unnamed Character'}</span>
        <span class="sheet-pill-sep" aria-hidden="true"></span>
      {/if}
      <span class="sheet-pill" title="Hit points">
        <Glyph name="heart" size="sm" />
        <span>{$info.hp.current}/{$info.hp.max}{$info.hp.temporary ? ` +${$info.hp.temporary}` : ''}</span>
        <span class="sheet-pill-bar"><Meter value={$info.hp.current} max={$info.hp.max} tone="life" size="sm" label="Hit points" /></span>
      </span>
      <span class="sheet-pill-sep" aria-hidden="true"></span>
      <button type="button" class="sheet-pill" title="Show armor class" onclick={() => (armorOpen = true)}>
        <Glyph name="shield" size="sm" />
        <span>{bespoke('armorClass') ?? $info.ac}</span>
      </button>
      {#if focus}
        <span class="sheet-pill-sep" aria-hidden="true"></span>
        <span class="sheet-pill sheet-pill-focus" title="Concentrating on {focus.title}">
          <Glyph name="eye" size="sm" />
          <span>{focus.title}</span>
        </span>
      {/if}
    </span>
  </nav>
{/snippet}

<Shell
  title={opened || $info.name || 'Character'}
  width="full"
  drawers
  crumbs={opened ? [{ id: sheetPath, title: $info.name || 'Character' }] : []}
  oncrumb={(id) => navigate(id)}
  band={paged ? nav : undefined}
>
  {#snippet tools()}
    {#if owned}
      <button type="button" class="sheet-tool" onclick={openName}>
        <span class="sheet-tool-glyph"><Glyph name="edit" size="sm" /></span>
        <span class="sheet-tool-word">Rename this character</span>
      </button>
    {/if}
    {#if owned}
      <button type="button" class="sheet-tool" aria-pressed={$menuView === 'soundboard'} onclick={uiStore.openSoundboard}>
        <span class="sheet-tool-glyph"><Glyph name="sound" size="sm" /></span>
        <span class="sheet-tool-word">Soundboard</span>
      </button>
    {/if}
    <button type="button" class="sheet-tool" onclick={() => postUIAction('exportCharacter')}>
      <span class="sheet-tool-glyph"><Glyph name="export" size="sm" /></span>
      <span class="sheet-tool-word">Export this character</span>
    </button>
    {#if owned}
      <button type="button" class="sheet-tool" onclick={() => postUIAction('openLevelUpDialog')}>
        <span class="sheet-tool-glyph"><Glyph name="levelup" size="sm" /></span>
        <span class="sheet-tool-word">Level up</span>
      </button>
      <button type="button" class="sheet-tool" onclick={() => postUIAction('openSourceImport')}>
        <span class="sheet-tool-glyph"><Glyph name="sources" size="sm" /></span>
        <span class="sheet-tool-word">Import sources</span>
      </button>
      {#if carved}
      <button type="button" class="sheet-tool" aria-pressed={arranging} onclick={() => (arranging = !arranging)}>
        <span class="sheet-tool-glyph"><Glyph name="blocks" size="sm" /></span>
        <span class="sheet-tool-word">Lay out the sheet</span>
      </button>
      {#if arranging}
        <button type="button" class="sheet-tool sheet-tool-under" aria-pressed={gridMode === 'fixed'} onclick={() => (gridMode = 'fixed')}>
          <span class="sheet-tool-glyph"><Glyph name="rectangle" size="sm" /></span>
          <span class="sheet-tool-word">Fixed grid</span>
        </button>
        <button type="button" class="sheet-tool sheet-tool-under" aria-pressed={gridMode === 'flow'} onclick={() => (gridMode = 'flow')}>
          <span class="sheet-tool-glyph"><Glyph name="lines" size="sm" /></span>
          <span class="sheet-tool-word">Flowing grid</span>
        </button>
      {/if}
      {/if}
      <button type="button" class="sheet-tool" onclick={() => (picking = true)}>
        <span class="sheet-tool-glyph"><Glyph name="picture" size="sm" /></span>
        <span class="sheet-tool-word">Choose the portrait picture</span>
      </button>
      <button type="button" class="sheet-tool" onclick={() => postUIAction('openFrameDialog')}>
        <span class="sheet-tool-glyph"><Glyph name="gear" size="sm" /></span>
        <span class="sheet-tool-word">Choose the portrait frame</span>
      </button>
    {/if}
    <div class="sheet-tool sheet-tool-choice">
      <span class="sheet-tool-glyph"><Glyph name={$sheetLayout === 'sheet' ? 'alignjustify' : 'blocks'} size="sm" /></span>
      <span class="sheet-tool-word">Layout</span>
      <ToggleGroup label="Sheet layout">
        {#each SHEET_LAYOUTS as one (one.id)}
          <IconBtn title="{one.title}: {one.note}" active={$sheetLayout === one.id} onclick={() => putPreferences({ sheet_layout: one.id })}>
            <Glyph name={one.id === 'sheet' ? 'alignjustify' : 'blocks'} size="sm" />
          </IconBtn>
        {/each}
      </ToggleGroup>
    </div>
    <button type="button" class="sheet-tool" aria-pressed={$userProfile?.preferences?.sound_enabled !== false} onclick={() => putPreferences({ sound_enabled: $userProfile?.preferences?.sound_enabled === false })}>
      <span class="sheet-tool-glyph"><Glyph name="sound" size="sm" /></span>
      <span class="sheet-tool-word">Sound</span>
    </button>
    <button type="button" class="sheet-tool" aria-pressed={$userProfile?.preferences?.animations_enabled !== false} onclick={() => putPreferences({ animations_enabled: $userProfile?.preferences?.animations_enabled === false })}>
      <span class="sheet-tool-glyph"><Glyph name="sparkles" size="sm" /></span>
      <span class="sheet-tool-word">Animations</span>
    </button>
    <button type="button" class="sheet-tool" aria-pressed={$rollView.labels} onclick={() => rollView.update((held) => ({ ...held, labels: !held.labels }))}>
      <span class="sheet-tool-glyph"><Glyph name="tag" size="sm" /></span>
      <span class="sheet-tool-word">Labels</span>
    </button>
    <button type="button" class="sheet-tool" onclick={() => postUIAction('openThemeDialog')}>
      <span class="sheet-tool-glyph"><Glyph name="theme" size="sm" /></span>
      <span class="sheet-tool-word">Change theme</span>
    </button>
    <button type="button" class="sheet-tool" disabled={working} onclick={postCopy}>
      <span class="sheet-tool-glyph"><Glyph name="copy" size="sm" /></span>
      <span class="sheet-tool-word">Copy this character</span>
    </button>
    {#if owned}
      <button type="button" class="sheet-tool" class:sheet-tool-warn={resetting} onclick={resetSheet}>
        <span class="sheet-tool-glyph"><Glyph name="revert" size="sm" /></span>
        <span class="sheet-tool-word">{resetting ? 'Press again to reset' : 'Reset the whole sheet'}</span>
      </button>
    {/if}
    {#if owned}
      <button type="button" class="sheet-tool" disabled={working} onclick={() => (deleting = true)}>
        <span class="sheet-tool-glyph"><Glyph name="remove" size="sm" /></span>
        <span class="sheet-tool-word">Delete this character</span>
      </button>
    {/if}
  {/snippet}

  {#snippet backdrop()}
    <Background />
  {/snippet}

  {#if missing}
    <p class="sheet-alarm" role="alert">{missing}</p>
  {:else if loaded && view === 'dock' && campaign && fleet}
    <div class="sheet-dock">
      {#if vessel}
        <VehiclePage dock={{ base: dockPath, aboard: characterId }} />
      {:else}
        <VehiclesPage dock={{ campaignId: campaign.id, base: dockPath }} />
      {/if}
    </div>
  {:else if loaded && view === 'bestiary' && campaign}
    <div class="sheet-bestiary">
      <Bestiary campaignId={campaign.id} />
    </div>
  {:else if loaded}
    {#if crowned}
    <div class="sheet-band">
      <header class="sheet-crown">
        {@render face('sm')}
        <span class="sheet-lines">
          <span class="sheet-title">
            {@render named()}
          </span>
          <span class="sheet-meta">
            <span class="sheet-kin">{kin}</span>
            {#if campaign}
              <a class="sheet-campaign" href="/main/campaign/{campaign.id}">{campaign.name}</a>
            {:else}
              <span class="sheet-campaign">No campaign</span>
            {/if}
          </span>
        </span>
        <span class="sheet-head-tools">
          {@render rests()}
        </span>
      </header>
    </div>
    {/if}

    <ShortRestDialog bind:isOpen={shortResting} />

    {@render alarm()}

    {#if carved}
    <div class="sheet-still" class:sheet-still-on={reading} use:still={reading}>
      <div class="sheet-page">
        <Held />
        <Carried />
        <div class="sheet-stats">
          <Abilities/>
          {@render paceStats()}
        </div>
        <div class="sheet-grid" class:sheet-grid-arranging={arranging} bind:clientWidth={room}>
          <DynamicGrid
            items={places}
            columns={12}
            mode={gridMode}
            minColWidth={60}
            rowHeight={ROW}
            margin={[GAP, GAP]}
            padding={[0, 0]}
            draggable={arranging}
            resizable={arranging}
            onmove={(placements) => putLayout(placements)}
            onresize={(placements) => putLayout(placements, true)}
          >
            {#snippet item(placed)}
              <div class="sheet-cell" class:sheet-cell-fill={(layout[placed.id]?.h ?? 0) > 0 || placed.id === 'actions'} class:sheet-cell-row={inRow(placed.id)} bind:offsetHeight={heights[placed.id]}>
              {#if placed.id === 'hp'}
                {@render hitPoints()}
              {:else if placed.id === 'saves'}
                {@render group('saves', 'Saving throws', saves)}
              {:else if placed.id === 'rules'}
                {@render group('rules', 'Rules', ruleBlocks)}
              {:else if placed.id === 'skills'}
                {@render group('skills', 'Skills', skills)}
              {:else if placed.id === 'defences'}
                {@render group('defences', 'Defences and conditions', defences)}
              {:else if placed.id === 'slot/initiative'}
                <Initiative initiative={bespoke('initiative') ?? $info.initiative}/>
              {:else if placed.id === 'slot/armor'}
                {@render armorStat()}
              {:else if placed.id.startsWith('slot/')}
                {@const slot = slots.find((one) => `slot/${one.id}` === placed.id)}
                {#if slot}
                  <PlainBox value={slot.value} title={slot.title} subTitle={slot.unit}/>
                {/if}
              {:else if placed.id === 'actions'}
                <div class="sheet-tabs">
                  {@render group('actions', 'Actions and inventory', tabs)}
                </div>
              {/if}
              </div>
            {/snippet}
          </DynamicGrid>
        </div>
      </div>
    </div>
    {:else}
    <div class="sheet-still" class:sheet-still-on={reading} use:still={reading}>
      <div class="sheet-page">
        {#key leaf}
          <div class="sheet-leaf" in:fly={{ y: 8, duration: 180 }}>
            {#if leaf !== PAGES[0].id && leaf !== 'items'}<Carried />{/if}
            {@render part(leaf)}
          </div>
        {/key}
      </div>
    </div>
    {/if}
  {/if}
</Shell>

<GalleryDialog bind:isOpen={viewing} images={portraits} main={$info.imageUrl} alt={$info.name || 'Character'} canWrite={owned} onmain={(address) => info.update((state) => ({...state, imageUrl: address}))} />

{#if picking}
  <MediaDialog
    kind="image"
    current={$info.imageUrl}
    getAssets={(query, wanted) => getAssets(query, wanted, { kind: 'user' })}
    uploadFile={(file) => postFile(file, { kind: 'user' })}
    onclose={putPortrait}
  />
{/if}

<Drawer bind:open={armorOpen} title="Armor class">
  {#if armor}
    <div class="sheet-armor">
      <dl class="dnd-facts">
        {#each armor.lines as line, index (index)}<dt>{line.title}</dt><dd>{line.value}</dd>{/each}
        <dt>Total</dt><dd>{armor.total}</dd>
      </dl>
      {#each armor.categories as category (category.id)}
        {#if category.description}<p class="sheet-armor-note"><b>{category.title}.</b> {category.description}</p>{/if}
      {/each}
    </div>
  {/if}
</Drawer>

<BaseDialog isOpen={deleting} onClose={() => (deleting = false)} title="Delete {$info.name || 'this character'}?" width="32rem">
  <div class="sheet-doom">
    <p class="sheet-doom-note">
      The sheet and the source material stored with it are removed for good. A copy made earlier stays.
    </p>
    <div class="sheet-doom-acts">
      <Button variant="ghost" onclick={() => (deleting = false)}>Keep</Button>
      <Button variant="danger" loading={working} onclick={deleteCharacter}>Delete</Button>
    </div>
  </div>
</BaseDialog>

<style>
  .sheet-still {
    display: contents;
  }

  .sheet-still-on :global(:is(button, [role='button'], label, input, select, textarea):not([role='tab'], [aria-expanded])) {
    cursor: default;
  }

  .sheet-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .sheet-dock,
  .sheet-bestiary {
    min-width: 0;
  }

  .sheet-bestiary {
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
    inline-size: 100%;
    min-block-size: 100%;
  }

  .sheet-armor {
    display: grid;
    gap: var(--space-4);
  }

  .sheet-armor-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .sheet-tool {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    inline-size: 100%;
    min-block-size: 2.25rem;
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    font: inherit;
    text-align: start;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .sheet-tool:hover:not(:disabled) {
    background: color-mix(in srgb, var(--ink) 6%, transparent);
  }

  .sheet-tool:hover:not(:disabled) .sheet-tool-word,
  .sheet-tool[aria-pressed='true'] .sheet-tool-word {
    color: var(--metal-bright);
  }

  .sheet-tool:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .sheet-tool:disabled {
    cursor: not-allowed;
    opacity: 0.5;
  }

  .sheet-tool-warn .sheet-tool-word,
  .sheet-tool-warn .sheet-tool-glyph {
    color: var(--state-bad);
  }

  .sheet-tool-glyph {
    display: flex;
    flex: none;
    color: var(--ink-faint);
  }

  .sheet-tool[aria-pressed='true'] .sheet-tool-glyph {
    color: var(--metal);
  }

  .sheet-tool-word {
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink);
    white-space: nowrap;
  }

  .sheet-face {
    display: flex;
    flex: none;
    padding: 0;
    border: none;
    border-radius: var(--radius-md);
    background: none;
    cursor: pointer;
    transition: transform var(--speed) var(--ease), opacity var(--speed) var(--ease);
  }

  .sheet-face:hover:not(:disabled) {
    opacity: 0.9;
  }

  .sheet-face:active:not(:disabled) {
    transform: scale(0.98);
  }

  .sheet-face:disabled {
    cursor: default;
  }

  .sheet-face:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .sheet-title {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .sheet-doom {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding: var(--space-5);
  }

  .sheet-doom-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .sheet-doom-acts {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-3);
  }

  .sheet-name::first-letter {
    color: var(--metal-bright);
    font-variation-settings: var(--font-flourish-axes);
  }

  .sheet-name {
    min-width: 0;
    margin: 0;
    overflow: hidden;
    font-size: var(--text-3xl);
    line-height: 1.1;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sheet-kin {
    overflow: hidden;
    font-size: var(--text-sm);
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--ink-dim);
  }

  .sheet-band {
    min-width: 0;
  }

  .sheet-crown {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    padding-block: var(--space-2);
  }

  .sheet-lines {
    display: grid;
    flex: 0 1 auto;
    gap: var(--space-1);
    min-width: 0;
  }

  .sheet-meta {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-3);
    min-width: 0;
  }

  .sheet-campaign {
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--verdigris);
    text-decoration: none;
  }

  .sheet-campaign:hover {
    color: var(--ink);
  }

  .sheet-campaign:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }

  .sheet-grid {
    min-width: 0;
  }

  .sheet-grid :global(.dnd-grid-item) {
    overflow: visible;
  }

  .sheet-cell {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .sheet-cell-fill {
    block-size: 100%;
  }

  .sheet-cell-row {
    min-block-size: 100%;
  }

  .sheet-cell > :global(*) {
    flex: 1 1 auto;
    min-block-size: 0;
  }

  .sheet-cell > .sheet-still > :global(*) {
    flex: 1 1 auto;
    min-block-size: 0;
  }

  .sheet-grid-arranging :global(.dnd-grid-item) {
    overflow: hidden;
    border-radius: var(--radius-lg);
    outline: var(--border-hair) dashed color-mix(in srgb, var(--metal) 50%, transparent);
    outline-offset: calc(-1 * var(--border-hair));
  }

  .sheet-tabs {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    contain: inline-size;
  }

  .sheet-desk {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto 1fr;
    justify-items: start;
    gap: var(--space-4);
    min-width: 0;
    padding: var(--space-4);
    flex: 1 1 auto;
    min-block-size: 0;
    border-radius: var(--radius-xl);
    background: var(--ground-deep);
    container-type: inline-size;
  }

  .sheet-desk-pane {
    justify-self: stretch;
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
  }

  .sheet-desk-held .sheet-desk-pane {
    --stick-top: 0;
    min-block-size: 0;
    overflow-y: auto;
  }

  .sheet-leaf {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
  }


  .sheet-head-tools {
    display: flex;
    flex-wrap: nowrap;
    flex: 1 1 0;
    justify-content: flex-end;
    min-width: 0;
    align-items: center;
    gap: var(--space-1);
    margin-inline-start: auto;
  }

  .sheet-nav {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-4);
    min-width: 0;
    padding-block: var(--space-2);
    padding-inline: var(--shell-hold-pad);
    background: var(--ground);
  }

  .sheet-nav-tabs {
    display: flex;
    flex: 1 1 16rem;
    min-width: 0;
  }

  .sheet-pills {
    position: relative;
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    margin-inline-start: auto;
    padding: var(--space-1) var(--space-5);
    background:
      linear-gradient(color-mix(in srgb, var(--metal) 38%, transparent), color-mix(in srgb, var(--metal) 38%, transparent)) left var(--space-3) top 0 / calc(100% - 2 * var(--space-3)) var(--border-hair) no-repeat,
      linear-gradient(color-mix(in srgb, var(--metal) 38%, transparent), color-mix(in srgb, var(--metal) 38%, transparent)) left var(--space-3) bottom 0 / calc(100% - 2 * var(--space-3)) var(--border-hair) no-repeat;
  }

  .sheet-pills::before,
  .sheet-pills::after {
    content: '';
    position: absolute;
    inset-block: 0;
    inline-size: var(--space-4);
    background: var(--metal);
    opacity: 0.6;
    -webkit-mask: var(--mark-capsule) center / 100% 100% no-repeat;
    mask: var(--mark-capsule) center / 100% 100% no-repeat;
    pointer-events: none;
  }

  .sheet-pills::before {
    inset-inline-start: calc(-1 * var(--border-hair));
  }

  .sheet-pills::after {
    inset-inline-end: calc(-1 * var(--border-hair));
    transform: scaleX(-1);
  }

  .sheet-pill {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: 0;
    border: none;
    background: none;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    letter-spacing: var(--tracking-wide);
    line-height: 1.5;
    white-space: nowrap;
    color: var(--ink);
  }

  .sheet-pill > :global(svg) {
    flex: none;
    color: var(--metal);
  }

  button.sheet-pill {
    cursor: pointer;
    transition: color var(--speed) var(--ease);
  }

  button.sheet-pill:hover {
    color: var(--metal-bright);
  }

  button.sheet-pill:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }

  .sheet-pill-name,
  .sheet-pill-focus > span {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .sheet-pill-name {
    max-inline-size: 16rem;
  }

  .sheet-pill-focus {
    max-inline-size: 14rem;
  }

  .sheet-pill-bar {
    inline-size: var(--space-7);
  }

  .sheet-pill-sep {
    position: relative;
    align-self: stretch;
    flex: none;
    inline-size: var(--space-1);
    background: linear-gradient(color-mix(in srgb, var(--metal) 50%, transparent), color-mix(in srgb, var(--metal) 50%, transparent)) center / var(--border-hair) calc(100% - 2 * var(--space-2)) no-repeat;
  }

  .sheet-pill-sep::before,
  .sheet-pill-sep::after {
    content: '';
    position: absolute;
    inset-inline-start: 50%;
    inline-size: 0.2rem;
    block-size: 0.2rem;
    background: var(--metal);
    opacity: 0.7;
    transform: translateX(-50%) rotate(45deg);
  }

  .sheet-pill-sep::before {
    inset-block-start: var(--space-1);
  }

  .sheet-pill-sep::after {
    inset-block-end: var(--space-1);
  }

  .sheet-marks {
    display: flex;
    flex: 0 1 auto;
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: 0 var(--space-3);
    min-width: 0;
    max-inline-size: min(62vw, 47.5rem);
    block-size: 1lh;
    margin-inline-end: var(--space-2);
    overflow: hidden;
    font-size: var(--text-xs);
    line-height: 1.5;
  }

  .sheet-marks:empty {
    display: none;
  }

  .sheet-page {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
    contain: inline-size;
  }

  .sheet-vitals {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr));
    align-items: start;
    gap: var(--space-3);
    min-width: 0;
  }

  .sheet-vitals > .sheet-still > :global(*) {
    grid-column: 1 / -1;
  }

  @container page (min-width: 1100px) {
    .sheet-vitals {
      grid-template-columns: minmax(0, 2.3fr) repeat(var(--sheet-tiles), minmax(0, 1fr));
    }

    .sheet-vitals > .sheet-still > :global(*) {
      grid-column: auto;
    }
  }

  .sheet-stats {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    gap: var(--space-3);
    min-width: 0;
  }

  @container page (max-width: 48rem) {
    .sheet-stats {
      grid-auto-flow: row;
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }

  @container page (max-width: 40rem) {
    .sheet-vitals {
      grid-template-columns: repeat(var(--sheet-tiles), minmax(0, 1fr));
      gap: var(--space-1);
    }
  }

  .sheet-columns {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(17rem, 100%), 1fr));
    gap: var(--space-4);
    min-width: 0;
  }

  .sheet-stack {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    min-width: 0;
  }

  .sheet-stack > :global(*) {
    flex: 1 1 auto;
    min-block-size: 0;
  }

  @container page (min-width: 1100px) {
    .sheet-columns {
      grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.7fr) minmax(0, 1fr);
    }
  }

  .sheet-tool-choice {
    cursor: default;
  }

  .sheet-tool-choice > :global(.dnd-togglegroup) {
    margin-inline-start: auto;
  }


  @media (max-width: 40rem) {
    .sheet-nav {
      display: grid;
      grid-template-columns: minmax(0, 1fr);
      gap: var(--space-2);
      padding-inline: var(--space-3);
    }

    .sheet-nav-tabs {
      grid-column: 1 / -1;
      grid-row: 2;
    }

    .sheet-pills {
      justify-self: stretch;
      justify-content: space-between;
      margin-inline-start: 0;
    }

    .sheet-pill-bar {
      flex: 1 1 auto;
      inline-size: auto;
      min-inline-size: var(--space-6);
    }

    .sheet-pill:first-child {
      flex: 1 1 auto;
    }
  }

  @media (max-width: 43.75rem) {
    .sheet-crown {
      flex-wrap: wrap;
    }

    .sheet-lines {
      flex: 1 1 12rem;
    }

    .sheet-marks {
      display: none;
    }
  }
</style>
