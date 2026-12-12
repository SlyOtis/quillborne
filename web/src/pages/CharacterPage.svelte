<script lang="ts">
  import * as api from '$lib/api'
  import { getAssets, getCampaign, getCampaignId, getCampaignVehiclesStream, getCharacter, postCharacterCopy, postFile, putCharacterPlayed, putProfilePreferences, putProfileRecentCharacters } from '$lib/api'
  import type { Character } from '$lib/api/types'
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
  import Background from "$components/Background.svelte";
  import { characterWriteError, getCharacterStore, getHeld, postLongRest, putLoadedCharacter, setCharacterReadOnly } from "$lib/engine";
  import Held from "$character-sheet/Held.svelte";
  import { getRulesStore } from "$lib/rules/store";
  import { getArmorClassBreakdown } from "$lib/rules/sheet";
  import { setContext, onDestroy, onMount, untrack, type Snippet } from "svelte";
  import Overlay from "$components/Overlay.svelte";
  import { sidebarStore } from "$lib/navigation";
  import { uiStore, anyDialogOpen, chatOpen, menuView, soundBoard, postNotice } from "$lib/stores/ui.store";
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
  import Chip from "$components/ui/Chip.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";
  import Meter from "$components/ui/Meter.svelte";
  import PageTab, { type PageTabItem } from "$components/ui/PageTab.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";
  import MediaDialog from "$components/MediaDialog.svelte";
  import type { MediaAsset } from "$lib/blocks";
  import { postUIAction } from "$lib/chat";
  import { user, userProfile } from "$lib/stores/auth.store";
  import { currentCharacterId, getRecentCharacters } from "$lib/stores/character.store";

  const characterId = untrack(() => $resolvedRoute.path.split('/')[3]) || "local";

  let campaign = $state<{ id: string, name: string } | null>(null);
  let fleet = $state<number | null>(null);

  const VIEWS = [{ id: 'sheet', label: 'Character', glyph: 'character' }, { id: 'bestiary', label: 'Bestiary', glyph: 'bestiary' }, { id: 'dock', label: 'Dock', glyph: 'anchor' }] as const;
  const sheetPath = `/main/character/${characterId}`;
  const dockPath = `${sheetPath}/dock`;
  const tail = $derived($resolvedRoute.path.split('/').filter(Boolean).slice(3));
  const view = $derived(tail[0] === 'dock' || tail[0] === 'bestiary' ? tail[0] : 'sheet');
  const vessel = $derived(tail[1] ?? '');
  const views = $derived(VIEWS.filter((one) => one.id === 'sheet' || (one.id === 'bestiary' ? Boolean(campaign) : Boolean(fleet))));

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

  const {info, inventory} = chStore;

  let loaded = $state(false);
  let missing = $state("");

  const PAGES: PageTabItem[] = [
    { id: 'overview', label: 'Overview', glyph: 'character' },
    { id: 'actions', label: 'Actions', glyph: 'weapon' },
    { id: 'spells', label: 'Spells', glyph: 'sparkles' },
    { id: 'features', label: 'Features', glyph: 'book' },
    { id: 'gear', label: 'Gear', glyph: 'armor' },
    { id: 'items', label: 'Items', glyph: 'potion' },
    { id: 'story', label: 'Story', glyph: 'scroll' }
  ];
  const paged = $derived(loaded && view === 'sheet' && !missing);
  const leaf = $derived(PAGES.find((one) => one.id === new URLSearchParams($resolvedRoute.search).get('page'))?.id ?? PAGES[0].id);
  const summary = $derived([`Level ${$info.level || 1} ${$info.race?.name || 'Unknown'}`, $info.class?.name || 'Unknown'].join(' · '));
  const focus = $derived(getHeld($info, Date.now()).find((one) => one.kind === 'concentration'));

  const scrolling = $derived($sheetLayout === 'scroll');
  let seen = $state(PAGES[0].id);
  let pageEl = $state<HTMLElement>();

  function openLeaf(next: string) {
    if (scrolling) {
      seen = next;
      document.getElementById(`sheet-${next}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      return;
    }
    if (next !== leaf) navigate(`${sheetPath}?page=${next}`);
  }

  async function putLayout(next: string) {
    const layout = SHEET_LAYOUTS.find((one) => one.id === next)?.id;
    if (!layout || layout === $sheetLayout) return;
    userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, sheet_layout: layout } } : profile));
    await putProfilePreferences({ ...$userProfile?.preferences, sheet_layout: layout })
      .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)));
  }

  $effect(() => {
    const page = pageEl;
    if (!scrolling || !page) return;
    const root = page.closest<HTMLElement>('.dnd-shell-scroll');
    const parts = [...page.querySelectorAll<HTMLElement>('.sheet-part')];
    if (!root) return;
    const mark = () => {
      const line = root.getBoundingClientRect().top + root.clientHeight * 0.3;
      const passed = parts.filter((part) => part.getBoundingClientRect().top <= line).at(-1);
      seen = (passed ?? parts[0]).id.replace('sheet-', '');
    };
    mark();
    root.addEventListener('scroll', mark, { passive: true });
    return () => root.removeEventListener('scroll', mark);
  });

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
        currentCharacterId.set(characterId);
        putProfileRecentCharacters(getRecentCharacters($userProfile?.preferences?.recent_characters ?? [], characterId))
          .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)));
        if (document.user_id === $user?.user_id) {
          putCharacterPlayed(characterId)
            .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)));
        } else {
          postNotice("Another player's character. You can read the sheet, but only they can change it.");
        }

        const campaignId = getCampaignId(document, $userProfile);
        if (campaignId) {
          getCampaign(campaignId)
            .then((found) => {
              campaign = found && { id: found.id, name: found.name };
              if (!found) fleet = 0;
            })
            .catch(() => {
              campaign = null;
              fleet = 0;
            });
        } else {
          fleet = 0;
        }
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

  let picking = $state(false)
  let shortResting = $state(false)

  function longRest() {
    if (!$rules.resolved) return
    postLongRest($rules.resolved)
  }

  function putPortrait(asset: MediaAsset | null) {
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
{#snippet part(id: string)}
  {#if id === 'overview'}
    <Held />
    <div class="sheet-vitals">
      <HitPoints onrest={() => (shortResting = true)} />
      {@render armorStat()}
      <Initiative initiative={bespoke('initiative') ?? $info.initiative}/>
      {@render paceStats()}
      {#each slots as slot (slot.id)}
        <PlainBox value={slot.value} title={slot.title} subTitle={slot.unit}/>
      {/each}
    </div>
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
  {:else if id === 'gear'}
    <InventoryTab part="gear"/>
  {:else if id === 'items'}
    <InventoryTab part="items"/>
  {:else if id === 'story'}
    <BackgroundTab />
  {/if}
{/snippet}

{#snippet face(size: 'sm' | 'md')}
  <button
    type="button"
    class="sheet-face"
    class:sheet-face-crest={size === 'sm'}
    title={owned ? 'Choose the portrait picture' : $info.name || 'Character'}
    disabled={!owned}
    onclick={() => (picking = true)}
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
    <Glyph name="gear" size="sm" />
  </IconBtn>
{/snippet}

{#snippet armorStat()}
  <Stat label="Armor" value={bespoke('armorClass') ?? $info.ac} tone="metal" title="Show armor class" onclick={() => (armorOpen = true)} />
{/snippet}

{#snippet paceStats()}
  <PlainBox value={$rules.resolved?.proficiency ?? $info.proficiencyBonus}
            title="Proficiency"
            prefix="+"
  />
  {#if speed}
    <Stat over={speed.title} value={speed.value} unit={speed.unit} label="Speed" />
  {:else}
    <Stat over="Walking" value={$info.speed} label="Speed" />
  {/if}
{/snippet}

{#snippet alarm()}
  {#if $characterWriteError}
    <p class="sheet-alarm" role="alert">{$characterWriteError}</p>
  {/if}
{/snippet}

{#snippet nav()}
  <nav class="sheet-nav" aria-label="Sheet pages" style:--sheet-marks={views.length > 1 ? views.length : 0}>
    <span class="sheet-nav-tabs">
      <PageTab value={scrolling ? seen : leaf} tabs={PAGES} onchange={openLeaf} />
    </span>
    <span class="sheet-pills">
      <span class="sheet-layout"><ToggleGroup label="Sheet layout">
        {#each SHEET_LAYOUTS as one (one.id)}
          <IconBtn title="{one.title}: {one.note}" active={$sheetLayout === one.id} onclick={() => putLayout(one.id)}>
            <Glyph name={one.id === 'scroll' ? 'alignjustify' : 'blocks'} size="sm" />
          </IconBtn>
        {/each}
      </ToggleGroup></span>
      <span class="sheet-pill">
        <Chip still glyph="heart">{$info.hp.current}/{$info.hp.max}{$info.hp.temporary ? ` +${$info.hp.temporary}` : ''}</Chip>
        <span class="sheet-pill-bar"><Meter value={$info.hp.current} max={$info.hp.max} tone="life" size="sm" /></span>
      </span>
      <span class="sheet-still" class:sheet-still-on={reading} use:still={reading}>
        <Chip glyph="shield" onclick={() => (armorOpen = true)}>Armor {bespoke('armorClass') ?? $info.ac}</Chip>
      </span>
      {#if focus}
        <Chip still glyph="eye">{focus.title}</Chip>
      {/if}
    </span>
  </nav>
{/snippet}

<Shell
  title={$info.name || 'Character'}
  width="full"
  drawers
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
      <button type="button" class="sheet-tool" onclick={() => postUIAction('openFrameDialog')}>
        <span class="sheet-tool-glyph"><Glyph name="gear" size="sm" /></span>
        <span class="sheet-tool-word">Choose the portrait frame</span>
      </button>
    {/if}
    {#each SHEET_LAYOUTS as one (one.id)}
      <button type="button" class="sheet-tool sheet-tool-layout" aria-pressed={$sheetLayout === one.id} onclick={() => putLayout(one.id)}>
        <span class="sheet-tool-glyph"><Glyph name={one.id === 'scroll' ? 'alignjustify' : 'blocks'} size="sm" /></span>
        <span class="sheet-tool-word">{one.title} layout</span>
      </button>
    {/each}
    <button type="button" class="sheet-tool" onclick={() => postUIAction('openThemeDialog')}>
      <span class="sheet-tool-glyph"><Glyph name="theme" size="sm" /></span>
      <span class="sheet-tool-word">Change theme</span>
    </button>
    <button type="button" class="sheet-tool" disabled={working} onclick={postCopy}>
      <span class="sheet-tool-glyph"><Glyph name="copy" size="sm" /></span>
      <span class="sheet-tool-word">Copy this character</span>
    </button>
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

  {#if loaded && views.length > 1}
    <nav class="sheet-marks" aria-label="Character views">
      {#each views as one (one.id)}
        <button
          type="button"
          class="sheet-mark"
          class:sheet-mark-on={view === one.id}
          aria-current={view === one.id ? 'page' : undefined}
          title={one.label}
          onclick={() => openView(one.id)}
        >
          <Glyph name={one.glyph} size="sm" />
          <span class="sheet-mark-word">{one.label}</span>
        </button>
      {/each}
    </nav>
  {/if}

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
    <header class="sheet-head" class:dnd-map={true} style:--sheet-marks={views.length > 1 ? views.length : 0}>
      {@render face('sm')}
      <span class="sheet-head-lines">
        <span class="sheet-title">
          {@render named()}
        </span>
        <span class="sheet-kin">{summary}</span>
      </span>
      <span class="sheet-head-tools">
        <span class="sheet-still" class:sheet-still-on={reading} use:still={reading}>
          <IconBtn title="Short rest" disabled={!$rules.resolved} onclick={() => (shortResting = true)}>
            <Glyph name="bonfire" size="sm" />
          </IconBtn>
          <IconBtn title="Long rest" disabled={!$rules.resolved} onclick={longRest}>
            <Glyph name="tent" size="sm" />
          </IconBtn>
        </span>
        <IconBtn title="Roll history" active={$chatOpen} onclick={uiStore.toggleChat}>
          <Glyph name="dice" size="sm" />
        </IconBtn>
        <Inspiration />
      </span>
    </header>

    <ShortRestDialog bind:isOpen={shortResting} />

    {@render alarm()}

    <div class="sheet-still" class:sheet-still-on={reading} use:still={reading}>
      <div class="sheet-page" class:sheet-page-scroll={scrolling} bind:this={pageEl}>
        {#if scrolling}
          {#each PAGES as one (one.id)}
            <section class="sheet-part" id="sheet-{one.id}" aria-labelledby="sheet-{one.id}-title">
              <h2 class="sheet-part-title" id="sheet-{one.id}-title">
                <span class="sheet-part-glyph"><Glyph name={one.glyph ?? 'book'} size="sm" /></span>
                {one.label}
              </h2>
              {@render part(one.id)}
            </section>
          {/each}
        {:else}
          {@render part(leaf)}
        {/if}
      </div>
    </div>
  {/if}
</Shell>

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

  .sheet-marks {
    position: absolute;
    inset-block-start: var(--space-2);
    inset-inline-end: var(--shell-hold-pad);
    z-index: 3;
    display: flex;
    gap: var(--space-1);
    padding: var(--space-0);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
  }

  .sheet-mark {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    min-inline-size: 2.25rem;
    block-size: 2.25rem;
    padding: 0 var(--space-2);
    border: none;
    border-radius: var(--radius-pill);
    background: none;
    color: var(--ink-dim);
    font: inherit;
    font-size: var(--text-sm);
    font-weight: 600;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .sheet-mark-word {
    position: absolute;
    inline-size: var(--border-hair);
    block-size: var(--border-hair);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  .sheet-mark:hover {
    background: color-mix(in srgb, var(--ink) 6%, transparent);
    color: var(--ink);
  }

  .sheet-mark:active {
    transform: scale(0.98);
  }

  .sheet-mark-on,
  .sheet-mark-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .sheet-mark:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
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
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .sheet-title > :global(.dnd-iconbtn) {
    color: var(--ink-faint);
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

  .sheet-name {
    min-width: 0;
    margin: 0;
    font-size: var(--text-2xl);
    line-height: 1.15;
    overflow-wrap: anywhere;
  }

  .sheet-kin {
    overflow: hidden;
    font-size: var(--text-sm);
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--ink-dim);
  }

  .sheet-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-5);
    min-width: 0;
    padding: var(--space-5) calc(var(--space-5) + var(--sheet-marks) * (2.25rem + var(--space-1))) var(--space-5) var(--space-5);
    border-radius: var(--radius-xl);
    background: radial-gradient(ellipse 70% 120% at 90% 0%, var(--metal-wash), transparent 70%), var(--ground-raised);
  }

  .sheet-head-lines {
    display: grid;
    flex: 1 1 12rem;
    gap: var(--space-1);
    min-width: 0;
  }

  .sheet-head-tools {
    display: flex;
    flex-wrap: wrap;
    flex: none;
    align-items: center;
    gap: var(--space-1);
    margin-inline-start: auto;
  }

  .sheet-head-tools > :global(.dnd-iconbtn),
  .sheet-head-tools > .sheet-still > :global(.dnd-iconbtn) {
    color: var(--ink-dim);
  }

  .sheet-nav {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-4);
    min-width: 0;
    padding-block: var(--space-2);
    padding-inline: var(--shell-hold-pad) calc(var(--shell-hold-pad) + var(--sheet-marks) * (2.25rem + var(--space-1)) + var(--space-3));
    background: var(--ground);
  }

  .sheet-nav-tabs {
    display: flex;
    flex: 1 1 16rem;
    min-width: 0;
  }

  .sheet-pills {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    margin-inline-start: auto;
  }

  .sheet-pill {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .sheet-pill-bar {
    inline-size: var(--space-7);
  }

  .sheet-page {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
    contain: inline-size;
  }

  .sheet-page-scroll {
    gap: var(--space-8);
  }

  .sheet-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
    scroll-margin-top: calc(var(--space-8) + var(--space-5));
  }

  .sheet-part-title {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .sheet-part-title::after {
    content: '';
    flex: 1;
    height: var(--border-hair);
    background: linear-gradient(90deg, color-mix(in srgb, var(--metal) 45%, transparent), transparent);
  }

  .sheet-part-glyph {
    display: flex;
    align-items: center;
    justify-content: center;
    inline-size: 2.25rem;
    block-size: 2.25rem;
    border-radius: var(--radius-pill);
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .sheet-vitals {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr));
    align-items: stretch;
    gap: var(--space-3);
    min-width: 0;
  }

  .sheet-vitals > :global(.dnd-stat) {
    background: var(--ground-raised);
  }

  .sheet-vitals > :global(.vitals) {
    grid-column: 1 / -1;
  }

  .sheet-stats {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(6.5rem, 100%), 1fr));
    gap: var(--space-3);
    min-width: 0;
  }

  .sheet-stats :global(.dnd-stat) {
    background: var(--ground-raised);
  }

  .sheet-columns {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(17rem, 100%), 1fr));
    align-items: start;
    gap: var(--space-4);
    min-width: 0;
  }

  .sheet-stack {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    min-width: 0;
  }

  @container page (min-width: 1100px) {
    .sheet-columns {
      grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.7fr) minmax(0, 1fr);
    }

    .sheet-vitals {
      grid-template-columns: minmax(0, 2.3fr);
      grid-auto-flow: column;
      grid-auto-columns: minmax(0, 1fr);
    }

    .sheet-vitals > :global(.vitals) {
      grid-column: auto;
    }
  }

  .sheet-tool.sheet-tool-layout {
    display: none;
  }

  @media (max-width: 40rem) {
    .sheet-nav {
      flex-wrap: nowrap;
      gap: var(--space-2);
      padding-inline: var(--space-3) calc(var(--space-3) + var(--sheet-marks) * (2.75rem + var(--space-1)));
    }

    .sheet-pills {
      flex-wrap: nowrap;
    }

    .sheet-layout,
    .sheet-pill-bar,
    .sheet-pills > .sheet-still {
      display: none;
    }

    .sheet-tool.sheet-tool-layout {
      display: flex;
    }
  }
</style>
