<script lang="ts">
  import { onMount } from "svelte";
  import { aiService, type CharacterImport } from "$lib/ai";
  import { getCatalog, postCatalogReading, type CatalogEntry } from "$lib/catalog";
  import { getSource } from "$lib/sources";
  import CatalogList from "$components/CatalogList.svelte";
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
    onnext,
    onlost
  }: {
    /** The class the address names as chosen. */
    chosen: string;
    /** Shows the list instead of the class read from the source material. */
    picking: boolean;
    /** Runs with the name of the class the reader chose. */
    onchoose: (name: string) => void;
    /** Runs when the reader asks for the list. */
    onpicking: () => void;
    /** Runs when the reader goes back to the character step. */
    onback: () => void;
    /** Runs when the chosen class is carried to the race step. */
    onnext: () => void;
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
    suggestedClass?: string;
    suggestedRace?: string;
  }

  let characterData = $state<CharacterData | null>(null);
  let isAnalyzing = $state(true);
  let error = $state<string | null>(null);
  let aiAnalysis = $state<CharacterImport | null>(null);
  let availableClasses = $state<CatalogEntry[]>([]);
  let reading = $state<string | null>(null);
  const selectedClass = $derived(chosen);
  const settled = $derived(Boolean(characterData?.suggestedClass) && !picking);

  onMount(async () => {
    const savedData = sessionStorage.getItem('characterCreationData');
    if (!savedData) {
      onlost();
      return;
    }

    characterData = JSON.parse(savedData);
    await analyzeCharacterSources();
  });

  async function analyzeCharacterSources() {
    if (!characterData) return;

    try {
      availableClasses = await getCatalog('classes');
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
      isAnalyzing = false;
      return;
    }

    if (characterData.suggestedClass && !chosen) {
      const named = availableClasses.find(
        (entry) => entry.name.toLowerCase() === characterData!.suggestedClass!.toLowerCase()
      );
      onchoose(named?.name ?? characterData.suggestedClass);
    }

    if (!characterData.sources?.length) {
      isAnalyzing = false;
      return;
    }

    try {
      aiAnalysis = await aiService.analyzeCharacterSources(
        characterData.sources,
        characterData.name,
        characterData.level
      );

      for (const found of aiAnalysis?.classes ?? []) {
        if (availableClasses.some((entry) => entry.name.toLowerCase() === found.name.toLowerCase())) continue;
        availableClasses.push({
          id: found.name.toLowerCase().replace(/[^a-z0-9]/g, ''),
          name: found.name,
          description: found.description,
          hitDie: Number(String(found.hitDie).replace(/\D/g, '')) || 8,
          primaryAbility: found.primaryAbility.split(/,\s*/),
          savingThrows: found.savingThrows.split(/,\s*/),
          source: 'uploaded'
        });
      }
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      isAnalyzing = false;
    }
  }

  async function postOwnClass(files: File[]) {
    error = null;

    try {
      const texts: string[] = [];
      for (const file of files) {
        reading = file.name;
        texts.push((await getSource(file)).text);
      }

      reading = 'Reading the class';
      const made = await postCatalogReading('classes', texts);

      availableClasses = [made, ...availableClasses.filter((entry) => entry.id !== made.id)];
      onchoose(made.name);
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
    } finally {
      reading = null;
    }
  }

  function continueToNext() {
    if (!selectedClass || !characterData) return;

    const picked = availableClasses.find((entry) => entry.name === selectedClass);

    try {
      sessionStorage.setItem(
        'characterCreationData',
        JSON.stringify({
          ...characterData,
          selectedClass,
          hitDie: (picked?.hitDie as number) ?? 8
        })
      );
    } catch {
      error = 'Your source material is too large to carry to the next step. Remove a source and try again.';
      return;
    }

    onnext();
  }
</script>

<Shell title="Choose a Class">
  <header class="pick-crown">
    <ol class="pick-steps" aria-label="Steps">
      <li class="pick-step pick-step-done">Character</li>
      <li class="pick-step pick-step-on" aria-current="step">Class</li>
      <li class="pick-step">Race</li>
    </ol>
    <h1 class="pick-name">Choose your class</h1>
  </header>

  {#if isAnalyzing}
    <div class="dnd-loading pick-wait">
      <span class="dnd-spinner"></span>
      <p class="pick-wait-note">
        Reading the classes{characterData?.sources?.length ? ' and the material you brought' : ''}…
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
      <p class="pick-settled-name">{selectedClass}</p>
      <p class="pick-settled-note">Nothing to choose. Change it if the reading got it wrong.</p>
      <IconBtn title="Choose a different class" onclick={onpicking}><Glyph name={ACTION_GLYPHS.edit} /></IconBtn>
    </div>

    <div class="pick-acts">
      <IconBtn title="Go back to the character" onclick={onback}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
      <Button variant="primary" onclick={continueToNext}>Continue as {selectedClass}</Button>
    </div>
  {:else}
    <CatalogList
      kind="classes"
      entries={availableClasses}
      selected={selectedClass}
      {reading}
      onpick={(entry) => onchoose(entry.name)}
      onupload={postOwnClass}
    />

    <div class="pick-acts">
      <IconBtn title="Go back to the character" onclick={onback}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
      <Button variant="primary" disabled={!selectedClass} onclick={continueToNext}>
        {selectedClass ? `Continue as ${selectedClass}` : 'Choose a class'}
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
