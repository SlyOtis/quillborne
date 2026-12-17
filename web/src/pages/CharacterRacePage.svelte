<script lang="ts">
  import { postCharacter, putCharacterSources } from '$lib/api'
  import { onMount } from "svelte";
  import { navigate } from "sly-svelte-location-router";
  import { getCatalog, postCatalogReading, type CatalogEntry } from "$lib/catalog";
  import { getSource } from "$lib/sources";
  import CatalogList from "$components/CatalogList.svelte";
  import type { Character } from "$lib/character.types";
  import type { RuleSystemOverlay } from "$lib/rules/spec.types";
  import { getAbilities, getEmptyCharacter, getEmptyCharacterInfo } from "$lib/engine";
  import { getSystemStack } from "$lib/rules/system";
  import { getStartingCharacter } from "$lib/dialogs/levelUp";
  import { getStartingInventory, getWorldItems } from "$lib/resources";
  import Button from "$components/ui/Button.svelte";
  import Glyph, { ACTION_GLYPHS } from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Ornament from "$components/ui/Ornament.svelte";
  import Shell from "$components/ui/Shell.svelte";

  const {
    chosen,
    picking,
    onchoose,
    onpicking,
    onback,
    onlost
  }: {
    /** The race the address names as chosen. */
    chosen: string;
    /** Shows the list instead of the race read from the source material. */
    picking: boolean;
    /** Runs with the name of the race the reader chose. */
    onchoose: (name: string) => void;
    /** Runs when the reader asks for the list. */
    onpicking: () => void;
    /** Runs when the reader goes back to the class step. */
    onback: () => void;
    /** Runs when no character is carried from the character step. */
    onlost: () => void;
  } = $props();

  interface CharacterData {
    name: string;
    level: number;
    backgroundUrl?: string;
    abilityScores: Record<string, number>;
    sources: string[];
    imageUrl?: string;
    suggestedRace?: string;
    selectedClass?: string;
    hitDie?: number;
    attributes?: unknown[];
    systems: string[];
    overlay: RuleSystemOverlay | null;
    campaignId?: string;
  }

  let characterData = $state<CharacterData | null>(null);
  let isAnalyzing = $state(true);
  let error = $state<string | null>(null);
  let availableRaces = $state<CatalogEntry[]>([]);
  let reading = $state<string | null>(null);

  const selectedRace = $derived(chosen);
  const suggestedRace = $derived.by(() => {
    const suggested = characterData?.suggestedRace?.trim();
    if (!suggested) return '';
    return suggested.toLowerCase() === characterData?.selectedClass?.trim().toLowerCase() ? '' : suggested;
  });
  const settled = $derived(Boolean(suggestedRace) && !picking);

  onMount(async () => {
    const savedData = sessionStorage.getItem('characterCreationData');
    if (!savedData) {
      onlost();
      return;
    }

    characterData = JSON.parse(savedData);
    await getRaces();
  });

  async function getRaces() {
    if (!characterData) return;

    try {
      availableRaces = await getCatalog('races');
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
      isAnalyzing = false;
      return;
    }

    if (suggestedRace && !chosen) {
      const named = availableRaces.find((entry) => entry.name.toLowerCase() === suggestedRace.toLowerCase());
      onchoose(named?.name ?? suggestedRace);
    }

    isAnalyzing = false;
  }

  async function postOwnRace(files: File[]) {
    error = null;

    try {
      const texts: string[] = [];
      for (const file of files) {
        reading = file.name;
        texts.push((await getSource(file)).text);
      }

      reading = 'Reading the race';
      const made = await postCatalogReading('races', texts);

      availableRaces = [made, ...availableRaces.filter((entry) => entry.id !== made.id)];
      onchoose(made.name);
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
    } finally {
      reading = null;
    }
  }

  async function continueToNext() {
    if (!selectedRace || !characterData) return;

    try {
      const character: Character = {
        ...getEmptyCharacter(),
        info: {
          ...getEmptyCharacterInfo(),
          name: characterData.name,
          level: characterData.level,
          imageUrl: characterData.imageUrl ?? "",
          backgroundUrl: characterData.backgroundUrl,
          class: {
            name: characterData.selectedClass ?? "Unknown",
            hitDice: { amount: characterData.level, die: characterData.hitDie ?? 8 }
          },
          race: { name: selectedRace, type: "Unknown" }
        },
        abilities: getAbilities(characterData.abilityScores),
        background: { title: "Unknown", description: "" },
        systems: characterData.systems,
        overlay: characterData.overlay
      };

      const system = await getSystemStack(character.systems, character.overlay ?? undefined);
      const entry = (await getCatalog('classes')).find((one) => one.name === character.info.class.name) ?? null;

      const equipment = entry?.startingEquipment as Parameters<typeof getStartingInventory>[0]
      const inventory = equipment ? getStartingInventory(equipment, await getWorldItems()) : []

      const characterId = await postCharacter({ ...getStartingCharacter(character, system, entry), inventory }, {
        tags: characterData.sources.length > 0 ? ["ai-generated", "sources-uploaded"] : ["manually-created"]
      }, characterData.campaignId);

      if (characterData.sources?.length) {
        await putCharacterSources(characterId, characterData.sources);
      }

      navigate(`/main/character/${characterId}`);
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }
</script>

<Shell title="Choose a Race">
  <header class="pick-crown">
    <ol class="pick-steps" aria-label="Steps">
      <li class="pick-step pick-step-done">Character</li>
      <li class="pick-step pick-step-done">Class</li>
      <li class="pick-step pick-step-on" aria-current="step">Race</li>
    </ol>
    <h1 class="pick-name">Choose your race</h1>
  </header>

  {#if isAnalyzing}
    <div class="dnd-loading pick-wait">
      <span class="dnd-spinner"></span>
      <p class="pick-wait-note">
        Reading the races…
      </p>
    </div>
  {:else if error}
    <p class="pick-alarm" role="alert">{error}</p>
  {:else if settled}
    <div class="pick-settled">
      <span class="pick-niche">
        <span class="pick-niche-plate dnd-arch"></span>
        <Ornament name="lancet" tone="metal" />
      </span>
      <p class="dnd-label pick-settled-eyebrow">Read from your source material</p>
      <p class="pick-settled-name">{selectedRace}</p>
      <p class="pick-settled-note">Nothing to choose. Change it if the reading got it wrong.</p>
      <IconBtn title="Choose a different race" onclick={onpicking}><Glyph name={ACTION_GLYPHS.edit} /></IconBtn>
    </div>

    <div class="pick-acts">
      <IconBtn title="Go back to the class" onclick={onback}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
      <Button variant="primary" onclick={continueToNext}>Continue as {selectedRace}</Button>
    </div>
  {:else}
    <CatalogList
      kind="races"
      entries={availableRaces}
      selected={selectedRace}
      {reading}
      onpick={(entry) => onchoose(entry.name)}
      onupload={postOwnRace}
    />

    <div class="pick-acts">
      <IconBtn title="Go back to the class" onclick={onback}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
      <Button variant="primary" disabled={!selectedRace} onclick={continueToNext}>
        {selectedRace ? `Continue as ${selectedRace}` : 'Choose a race'}
      </Button>
    </div>
  {/if}
</Shell>

<style>
  .pick-crown {
    --pick-dot: var(--space-2);
    display: grid;
    gap: var(--space-4);
    min-width: 0;
    padding-block: var(--space-4) var(--space-2);
  }

  .pick-steps {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
    counter-reset: pick-step;
  }

  .pick-step {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-3) var(--space-1) 0;
    border-radius: var(--radius-pill);
    font-size: var(--text-sm);
    line-height: var(--space-5);
    font-weight: 600;
    color: var(--ink-faint);
    counter-increment: pick-step;
  }

  .pick-step::before {
    content: counter(pick-step);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    width: calc(var(--space-5) + var(--space-2) * 2);
    height: calc(var(--space-5) + var(--space-2) * 2);
    margin-block: calc(var(--space-2) * -1);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-family: var(--font-figures);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums lining-nums;
  }

  .pick-step-done {
    color: var(--ink-dim);
  }

  .pick-step-done::before {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .pick-step-on {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .pick-step-on::before {
    background: var(--metal);
    color: var(--ink-on);
  }

  .pick-name {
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

  .pick-wait {
    flex-direction: column;
    gap: var(--space-4);
  }

  .pick-wait-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .pick-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .pick-settled {
    --pick-niche-w: calc(var(--space-8) + var(--space-3));
    --pick-niche-h: calc(var(--space-8) * 1.5);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-6);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    text-align: center;
  }

  .pick-niche {
    font-size: var(--text-2xl);
    position: relative;
    isolation: isolate;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--pick-niche-w);
    height: var(--pick-niche-h);
    margin-bottom: var(--space-2);
  }

  .pick-niche-plate {
    position: absolute;
    inset: 0;
    z-index: -1;
    background: var(--ground-lift);
  }

  .pick-settled-eyebrow {
    margin: 0;
  }

  .pick-settled-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
    overflow-wrap: anywhere;
  }

  .pick-settled-note {
    margin: 0 0 var(--space-3);
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .pick-acts {
    position: sticky;
    bottom: 0;
    z-index: 2;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-3);
    padding-block: var(--space-4);
    background: linear-gradient(180deg, transparent, var(--ground) 40%);
  }
</style>
