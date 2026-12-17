<script lang="ts">
  import { getAssets, postFile } from '$lib/api'
  import type { Character } from '$lib/api/types'
  import { onMount } from "svelte";
  import { navigate, resolvedRoute } from "sly-svelte-location-router";
  import { getSystems } from "$lib/rules/system";
  import { getExpressionValue } from "$lib/rules/expression";
  import type { AttributeSpec, RuleSystem, RuleSystemOverlay } from "$lib/rules/spec.types";
  import { aiService, hasReplicateKey } from "$lib/ai";
  import { getSource, SOURCE_ACCEPT, type Source } from "$lib/sources";
  import { postNotice } from "$lib/stores/ui.store";
  import Button from "$components/ui/Button.svelte";
  import Field from "$components/ui/Field.svelte";
  import Dropdown from "$components/ui/Dropdown.svelte";
  import Glyph, { ACTION_GLYPHS } from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Ornament from "$components/ui/Ornament.svelte";
  import Menu from "$components/ui/Menu.svelte";
  import Section from "$components/ui/Section.svelte";
  import Shell from "$components/ui/Shell.svelte";
  import MediaDialog from "$components/MediaDialog.svelte";
  import Portrait from "$components/ui/Portrait.svelte";
  import CharacterClassPage from "./CharacterClassPage.svelte";
  import CharacterRacePage from "./CharacterRacePage.svelte";

  interface CharacterCreationData {
    name: string;
    level: number;
    backgroundUrl?: string;
    abilityScores: Record<string, number>;
    attributes: AttributeSpec[];
    sources: string[];
    imageUrl?: string;
    suggestedClass?: string;
    suggestedRace?: string;
    systems: string[];
    overlay: RuleSystemOverlay | null;
    campaignId?: string;
  }

  const KINDS: Record<Source['kind'], string> = {
    pdf: 'PDF',
    json: 'JSON',
    text: 'Text',
    image: 'Image'
  };

  const mcpUrl = `${location.origin}/mcp`;
  const claudeCommand = `claude mcp add --transport http quillborne ${mcpUrl}`;

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      postNotice('Copied', 'good');
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason));
    }
  }

  type Step = 'character' | 'class' | 'race';

  const arrived = new URLSearchParams(location.search);
  let query = $derived(new URLSearchParams($resolvedRoute.search));
  const step = $derived<Step>(query.get('step') === 'class' ? 'class' : query.get('step') === 'race' ? 'race' : 'character');

  function getAddress(changes: Record<string, string | null>): string {
    const next = new URLSearchParams(location.search);
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value);
      else next.delete(key);
    }
    const search = next.toString();
    return `${location.pathname}${search ? `?${search}` : ''}`;
  }

  function putQuery(changes: Record<string, string | null>) {
    history.replaceState(history.state, '', getAddress(changes));
    query = new URLSearchParams(location.search);
  }

  function putStep(next: Step, changes: Record<string, string | null> = {}) {
    navigate(getAddress({ ...changes, step: next === 'character' ? null : next }));
  }

  let creationData = $state<CharacterCreationData>({
    name: arrived.get('name') ?? '',
    level: Number(arrived.get('level')) || 1,
    abilityScores: {},
    attributes: [],
    sources: [],
    systems: [],
    overlay: null,
    campaignId: arrived.get('campaign') ?? undefined
  });

  let adding = $state(false);
  let newTitle = $state('');
  let newShort = $state('');
  let systems = $state<RuleSystem[]>([]);
  let chosen = $state<RuleSystem | null>(null);

  onMount(async () => {
    try {
      systems = await getSystems();
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
      return;
    }

    putSystem(systems.find((entry) => entry.id === arrived.get('system'))?.id ?? systems[0]?.id ?? '');
  });

  function getOwnAttributes(): AttributeSpec[] {
    return creationData.attributes.filter((spec) => !chosen?.attributes.some((entry) => entry.id === spec.id));
  }

  function putSystem(id: string) {
    const next = systems.find((entry) => entry.id === id);
    if (!next) return;

    const own = getOwnAttributes().filter((spec) => !next.attributes.some((entry) => entry.id === spec.id));
    const scores = creationData.abilityScores;

    creationData.attributes = [...next.attributes, ...own];
    creationData.abilityScores = Object.fromEntries(
      creationData.attributes.map((spec) => [spec.id, scores[spec.id] ?? spec.default])
    );
    chosen = next;
    putQuery({ system: next.id });
  }

  function postAttribute(spec: AttributeSpec) {
    if (creationData.attributes.some((held) => held.id === spec.id)) return;
    creationData.attributes.push(spec);
    creationData.abilityScores[spec.id] = spec.default;
  }

  function removeAttribute(id: string) {
    creationData.attributes = creationData.attributes.filter((spec) => spec.id !== id);
    delete creationData.abilityScores[id];
  }

  function postOwnAttribute() {
    const title = newTitle.trim();
    if (!title) return;

    const id = title.toLowerCase().replace(/[^a-z0-9]/g, '').slice(0, 12);
    if (!id || creationData.attributes.some((spec) => spec.id === id)) {
      error = `${title} is already on the sheet, or its name carries no letters.`;
      return;
    }

    postAttribute({
      id,
      title,
      short: (newShort.trim() || title.slice(0, 3)).toUpperCase(),
      default: 10,
      min: 1,
      max: 30,
      modifier: 'floor((score - 10) / 2)'
    });

    newTitle = '';
    newShort = '';
    adding = false;
    error = null;
  }

  let sources = $state<Source[]>([]);
  let reading = $state<string | null>(null);
  let importing = $state(false);
  let error = $state<string | null>(null);
  let word = $state<string | null>(null);
  let dragActive = $state(false);
  let portraitDragActive = $state(false);
  let portraitOpen = $state(false);
  let backgroundDragActive = $state(false);

  let canContinue = $derived(creationData.name.trim().length > 0 && Boolean(chosen));
  let busy = $derived(Boolean(reading) || importing);

  function modifier(spec: AttributeSpec, score: number): string {
    const value = getExpressionValue(spec.modifier, { score });
    return value >= 0 ? `+${value}` : String(value);
  }

  function drag(event: DragEvent, active: boolean): boolean {
    event.preventDefault();
    return active;
  }

  async function postSources(files: File[]) {
    error = null;
    word = null;

    for (const file of files) {
      reading = file.name;
      try {
        sources.push(await getSource(file));
      } catch (reason) {
        error = reason instanceof Error ? reason.message : String(reason);
      }
    }

    reading = null;
    if (!error && sources.length > 0) word = `${sources.length} source${sources.length === 1 ? '' : 's'} read.`;
  }

  async function handleSourceDrop(event: DragEvent) {
    event.preventDefault();
    dragActive = false;
    const files = event.dataTransfer?.files;
    if (files) await postSources(Array.from(files));
  }

  async function handleSourceInput(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    if (input.files) await postSources(Array.from(input.files));
    input.value = '';
  }

  function removeSource(index: number) {
    sources.splice(index, 1);
  }

  async function postCharacterReading() {
    if (sources.length === 0) return;

    importing = true;
    error = null;
    word = null;

    try {
      const found = await aiService.postCharacterImport(sources.map((entry) => entry.text));

      if (found.name) creationData.name = found.name;
      if (found.level) creationData.level = found.level;
      if (found.class) creationData.suggestedClass = found.class;
      if (found.race) creationData.suggestedRace = found.race;

      for (const spec of creationData.attributes) {
        const score = found.abilityScores?.[spec.id] ?? found.abilityScores?.[spec.title.toLowerCase()];
        if (typeof score === 'number') creationData.abilityScores[spec.id] = score;
      }

      word = found.name
        ? `Read ${found.name}${found.class ? `, ${found.class}` : ''} from your sources.`
        : 'Read what the sources hold. Check the fields before you continue.';
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
    } finally {
      importing = false;
    }
  }

  async function postPortrait(files: File[]) {
    const file = files.find((entry) => entry.type.startsWith('image/'));
    if (!file) return;

    error = null;

    try {
      creationData.imageUrl = (await postFile(file, { kind: 'user' })).url;
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
    }
  }

  async function handlePortraitDrop(event: DragEvent) {
    event.preventDefault();
    portraitDragActive = false;
    const files = event.dataTransfer?.files;
    if (files) await postPortrait(Array.from(files));
  }

  async function postBackground(files: File[]) {
    const file = files.find((entry) => entry.type.startsWith('image/') || entry.type.startsWith('video/'));
    if (!file) return;

    error = null;

    try {
      creationData.backgroundUrl = (await postFile(file, { kind: 'user' })).url;
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
    }
  }

  async function handleBackgroundDrop(event: DragEvent) {
    event.preventDefault();
    backgroundDragActive = false;
    const files = event.dataTransfer?.files;
    if (files) await postBackground(Array.from(files));
  }

  async function handleBackgroundInput(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    if (input.files) await postBackground(Array.from(input.files));
  }

  function putCreationData(data: unknown): boolean {
    try {
      sessionStorage.setItem('characterCreationData', JSON.stringify(data));
      return true;
    } catch {
      error = 'Your source material is too large to carry to the next step. Remove a source and try again.';
      return false;
    }
  }

  function continueToClass() {
    if (!canContinue || !chosen) {
      error = chosen ? 'Your character needs a name.' : 'Choose the rules your character plays by.';
      return;
    }

    const own = getOwnAttributes();

    creationData.sources = sources.map((entry) => entry.text);
    creationData.systems = [chosen.id];
    creationData.overlay = own.length > 0
      ? { id: 'own', title: `${creationData.name.trim()}, own rules`, version: '1.0.0', attributes: own }
      : null;

    if (!putCreationData(creationData)) return;
    putStep('class');
  }
</script>

{#if step === 'class'}
  <CharacterClassPage
    chosen={query.get('class') ?? ''}
    picking={query.has('pick')}
    onchoose={(name) => putQuery({ class: name })}
    onpicking={() => putStep('class', { pick: 'list' })}
    onback={() => putStep('character', { pick: null })}
    onnext={() => putStep('race', { pick: null })}
    onlost={() => putQuery({ step: null, pick: null })}
  />
{:else if step === 'race'}
  <CharacterRacePage
    chosen={query.get('race') ?? ''}
    picking={query.has('pick')}
    onchoose={(name) => putQuery({ race: name })}
    onpicking={() => putStep('race', { pick: 'list' })}
    onback={() => putStep('class', { pick: null })}
    onlost={() => putQuery({ step: null, pick: null })}
  />
{:else}
<Shell drawers title="New Character" width="narrow">
  <header class="make-crown">
    <ol class="make-steps" aria-label="Steps">
      <li class="make-step make-step-on" aria-current="step">Character</li>
      <li class="make-step">Class</li>
      <li class="make-step">Race</li>
    </ol>
    <h1 class="make-name">Forge a character</h1>
  </header>

  <Section title="The character">
    <div class="make-top">
      <button
        type="button"
        class="make-drop make-face"
        class:make-drop-live={portraitDragActive}
        aria-label="Character image"
        ondragover={(event) => (portraitDragActive = drag(event, true))}
        ondragleave={() => (portraitDragActive = false)}
        ondrop={handlePortraitDrop}
        onclick={() => (portraitOpen = true)}
      >
        {#if creationData.imageUrl}
          <span class="make-face-glass"><Portrait src={creationData.imageUrl} alt="Character" size="fill" /></span>
        {:else}
          <span class="dnd-empty-mark"><Ornament name="portrait" tone="metal" /></span>
          <span class="make-drop-note">Drop a portrait, or pick one</span>
        {/if}
      </button>

      <div class="make-lines">
        <Field label="Character name" id="character-name" required>
          <input id="character-name" type="text" bind:value={creationData.name} placeholder="Enter character name" oninput={() => putQuery({ name: creationData.name.trim() || null })} />
        </Field>

        <Field label="Starting level" id="character-level">
          <input id="character-level" type="number" min="1" max="20" bind:value={creationData.level} oninput={() => putQuery({ level: creationData.level > 1 ? String(creationData.level) : null })} />
        </Field>

        <Field label="Rule system" id="character-system" help={chosen?.description}>
          <Dropdown
            id="character-system"
            label="Rule system"
            value={chosen?.id}
            disabled={systems.length === 0}
            options={systems.map((system) => ({ value: system.id, label: system.title }))}
            onchange={putSystem}
          />
        </Field>
      </div>
    </div>
  </Section>

  <Section title="Source material">
    <div class="make-part">
      <div class="make-ways">
        {#if !$hasReplicateKey}
          <div class="make-gate">
            <p class="make-gate-text">
              Reading source material runs on Replicate, and your account carries no key yet. Add one on your profile
              and it stays on your own user document.
            </p>
            <IconBtn title="Add a Replicate key on your profile" onclick={() => navigate('/main/user')}><Glyph name={ACTION_GLYPHS.open} /></IconBtn>
          </div>
        {/if}

        <div class="make-claude">
          <p class="make-claude-text">
            Read it with your own Claude instead. Connect Claude Code or Claude Desktop to Quillborne over MCP, hand it the
            material, and it makes the character through the same tools as you, with your claims.
          </p>

          <Field label="Claude Code" id="claude-code">
            <input id="claude-code" class="make-claude-line" type="text" readonly value={claudeCommand} />
            {#snippet action()}
              <IconBtn title="Copy the command" tone="ink" onclick={() => copy(claudeCommand)}><Glyph name={ACTION_GLYPHS.copy} /></IconBtn>
            {/snippet}
          </Field>

          <Field label="Claude Desktop, custom connector" id="claude-desktop" help="Settings, Connectors, Add custom connector, then this URL.">
            <input id="claude-desktop" class="make-claude-line" type="text" readonly value={mcpUrl} />
            {#snippet action()}
              <IconBtn title="Copy the URL" tone="ink" onclick={() => copy(mcpUrl)}><Glyph name={ACTION_GLYPHS.copy} /></IconBtn>
            {/snippet}
          </Field>
        </div>
      </div>

      {#if $hasReplicateKey}
        <div
          class="make-drop make-band"
          class:make-drop-live={dragActive}
          role="region"
          aria-label="Source material drop zone"
          ondragover={(event) => (dragActive = drag(event, true))}
          ondragleave={() => (dragActive = false)}
          ondrop={handleSourceDrop}
        >
          <p class="make-drop-note">Drop source material here, or pick it</p>
          <p class="make-drop-help">
            A PDF, a JSON or Markdown export, a class guide, or a screenshot of a D&amp;D Beyond sheet.
          </p>
          <input
            class="make-drop-input"
            type="file"
            multiple
            accept={SOURCE_ACCEPT}
            aria-label="Source material"
            disabled={busy}
            onchange={handleSourceInput}
          />
        </div>

        {#if reading}
          <p class="make-reading"><span class="dnd-spinner make-reading-mark"></span>Reading {reading}…</p>
        {/if}

        {#if sources.length > 0}
          <ul class="make-sources">
            {#each sources as source, index (source.name + index)}
              <li class="make-source">
                <span class="make-source-kind">{KINDS[source.kind]}</span>
                <span class="make-source-name">{source.name}</span>
                <span class="make-source-size">{source.text.length.toLocaleString()} characters</span>
                <Menu label="Actions for {source.name}" glyph="morevert" groups={[{ title: source.name, items: [{ value: 'remove', label: 'Remove' }] }]} onpick={() => removeSource(index)} />
              </li>
            {/each}
          </ul>

          <Button variant="secondary" loading={importing} disabled={busy} onclick={postCharacterReading}>
            Read the character from these
          </Button>
        {/if}
      {/if}
    </div>
  </Section>

  <Section title="Ability scores">
    <div class="make-part">
      <div class="make-scores">
        {#each creationData.attributes as spec (spec.id)}
          <div class="make-score">
            <label class="dnd-caption make-score-label" for="score-{spec.id}" title={spec.title}>{spec.short}</label>
            <input
              id="score-{spec.id}"
              class="dnd-num"
              type="number"
              min={spec.min}
              max={spec.max}
              bind:value={creationData.abilityScores[spec.id]}
            />
            <span class="make-score-mod">{modifier(spec, creationData.abilityScores[spec.id])}</span>
            <button
              type="button"
              class="make-score-drop"
              title="Drop {spec.title}"
              aria-label="Drop {spec.title}"
              onclick={() => removeAttribute(spec.id)}
            ><Glyph name="close" /></button>
          </div>
        {/each}
      </div>

      {#if adding}
        <div class="make-own">
          <Field label="Ability name" id="own-title">
            <input id="own-title" type="text" bind:value={newTitle} placeholder="Grit" />
          </Field>

          <Field label="Short" id="own-short" help="Three letters read best on the sheet.">
            <input id="own-short" type="text" maxlength="4" bind:value={newShort} placeholder="GRT" />
          </Field>

          <div class="make-own-acts">
            <Button variant="primary" size="sm" disabled={!newTitle.trim()} onclick={postOwnAttribute}>Add</Button>
          </div>
        </div>
      {/if}
    </div>

    {#snippet actions()}
      <IconBtn title="Add an ability" active={adding} onclick={() => (adding = !adding)}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
    {/snippet}
  </Section>

  <Section title="Background">
    <div class="make-part">
      <Field label="Image or video URL" id="character-background" help="Shown behind the sheet on the character page.">
        <input id="character-background" type="url" bind:value={creationData.backgroundUrl} placeholder="https://" />
      </Field>

      <div
        class="make-drop make-band"
        class:make-drop-live={backgroundDragActive}
        role="region"
        aria-label="Background image drop zone"
        ondragover={(event) => (backgroundDragActive = drag(event, true))}
        ondragleave={() => (backgroundDragActive = false)}
        ondrop={handleBackgroundDrop}
      >
        <p class="make-drop-note">Drop an image or a video, or pick one</p>
        <input
          class="make-drop-input"
          type="file"
          accept="image/*,video/*"
          aria-label="Background file"
          onchange={handleBackgroundInput}
        />
      </div>
    </div>
  </Section>

  {#if error}
    <p class="make-alarm" role="alert">{error}</p>
  {:else if word}
    <p class="make-word" role="status">{word}</p>
  {/if}

  <div class="make-acts">
    <IconBtn title="Leave without making a character" onclick={() => navigate('/main')}><Glyph name={ACTION_GLYPHS.close} /></IconBtn>
    <Button variant="primary" loading={busy} disabled={!canContinue} onclick={continueToClass}>Continue</Button>
  </div>
</Shell>
{/if}

{#if portraitOpen}
  <MediaDialog
    kind="image"
    current={creationData.imageUrl}
    getAssets={(query, kind) => getAssets(query, kind, { kind: 'user' })}
    uploadFile={(file) => postFile(file, { kind: 'user' })}
    onclose={(asset) => {
      if (asset) creationData.imageUrl = asset.url;
      portraitOpen = false;
    }}
  />
{/if}

<style>
  .make-crown {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
    padding-block: var(--space-4) var(--space-2);
  }

  .make-steps {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
    counter-reset: make-step;
  }

  .make-step {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-3) var(--space-1) 0;
    border-radius: var(--radius-pill);
    font-size: var(--text-sm);
    line-height: var(--space-5);
    font-weight: 600;
    color: var(--ink-faint);
    counter-increment: make-step;
  }

  .make-step::before {
    content: counter(make-step);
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

  .make-step-on {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .make-step-on::before {
    background: var(--metal);
    color: var(--ink-on);
  }

  .make-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-3xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.1;
    color: var(--ink);
  }

  .make-top {
    --make-portrait-col: calc(var(--space-8) * 3);
    display: grid;
    grid-template-columns: minmax(0, var(--make-portrait-col)) minmax(0, 1fr);
    gap: var(--space-5);
    align-items: stretch;
  }

  .make-lines {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: var(--space-3);
    align-self: stretch;
  }

  .make-drop {
    --make-band-h: calc(var(--space-8) + var(--space-6));
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    padding: var(--space-4);
    min-width: 0;
    overflow: hidden;
    border: var(--border-hair) dashed color-mix(in srgb, var(--ink) 18%, transparent);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    text-align: center;
    transition: border-color var(--speed) var(--ease), background var(--speed) var(--ease);
  }

  .make-drop:hover,
  .make-drop-live {
    border-color: var(--metal);
    background: var(--metal-wash);
  }

  .make-drop-live .make-drop-note {
    color: var(--metal-bright);
  }

  .make-drop:focus-within {
    border-color: var(--metal);
    box-shadow: var(--focus-ring);
  }

  .make-band {
    min-height: var(--make-band-h);
  }

  .make-face {
    width: 100%;
    font: inherit;
    color: inherit;
    cursor: pointer;
  }

  .make-face-glass {
    position: absolute;
    inset: 0;
    display: block;
  }

  .make-face-glass :global(img) {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .make-drop-note {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-dim);
  }

  .make-drop-help {
    max-width: 46ch;
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .make-drop-input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    opacity: 0;
    cursor: pointer;
  }

  .make-drop-input:disabled {
    cursor: progress;
  }

  .make-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
  }

  .make-ways {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: var(--space-4);
  }

  .make-ways > * {
    flex: 1 1 clamp(16rem, 40%, 100%);
    min-width: 0;
  }

  .make-claude {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-4);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .make-claude-text {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .make-claude .make-claude-line {
    font-family: var(--font-mono);
  }

  .make-gate {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-warn) 12%, transparent);
  }

  .make-gate-text {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .make-reading {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .make-reading-mark {
    width: var(--space-4);
    height: var(--space-4);
    flex: none;
  }

  .make-scores {
    --make-score-col: calc(var(--space-7) * 2);
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(var(--make-score-col), 100%), 1fr));
    gap: var(--space-3);
    min-width: 0;
  }

  .make-own {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    gap: var(--space-3);
    padding: var(--space-4);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .make-own-acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin-inline-start: auto;
  }

  .make-score-drop {
    position: absolute;
    top: var(--space-1);
    right: var(--space-1);
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--make-drop-d);
    height: var(--make-drop-d);
    padding: 0;
    border: none;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-faint);
    cursor: pointer;
    opacity: 0;
    transition: opacity var(--speed) var(--ease), color var(--speed) var(--ease), background var(--speed) var(--ease);
  }

  .make-score:hover .make-score-drop,
  .make-score-drop:focus-visible {
    opacity: 1;
  }

  .make-score-drop:hover {
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    color: var(--state-bad);
  }

  .make-score-drop:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .make-score {
    --make-drop-d: var(--space-5);
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-3);
    min-width: 0;
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .make-score-label {
    margin: 0;
  }

  .make-score-mod {
    font-family: var(--font-figures);
    font-size: var(--text-sm);
    font-weight: 600;
    font-variant-numeric: lining-nums tabular-nums;
    color: var(--ink-dim);
  }

  .make-sources {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .make-source {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .make-source-kind {
    flex: none;
    padding: var(--space-0) var(--space-2);
    border-radius: var(--radius-pill);
    background: var(--metal-wash);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--metal-bright);
  }

  .make-source-name {
    flex: 1;
    min-width: 0;
    font-size: var(--text-sm);
    color: var(--ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .make-source-size {
    flex: none;
    font-variant-numeric: lining-nums tabular-nums;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .make-word,
  .make-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .make-alarm {
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
  }

  .make-word {
    background: color-mix(in srgb, var(--state-good) 14%, transparent);
  }

  .make-acts {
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

  @container page (max-width: 640px) {
    .make-top {
      grid-template-columns: minmax(0, 1fr);
    }

    .make-face {
      aspect-ratio: 4 / 3;
    }

    .make-source {
      flex-wrap: wrap;
    }
  }
</style>
