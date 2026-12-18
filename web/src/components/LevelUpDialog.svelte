<script lang="ts">
  import { onMount } from 'svelte';
  import type { Character, LevelUpData } from '$lib/character.types';
  import { getCharacterStore } from '$lib/engine';
  import { getCurrentCharacter } from '$lib/chat';
  import { getLevelledCharacter } from '$lib/dialogs/levelUp';
  import { getAttributeId } from '$lib/rules/sheet';
  import { getSystemStack } from '$lib/rules/system';
  import type { RuleSystem } from '$lib/rules/spec.types';
  import BaseDialog from './BaseDialog.svelte';
  import Button from '$components/ui/Button.svelte';
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte';
  import IconBtn from '$components/ui/IconBtn.svelte';
  import Stat from '$components/ui/Stat.svelte';

  let { isOpen = $bindable(false), levelUpData = $bindable(), onComplete }: {
    isOpen: boolean;
    levelUpData?: LevelUpData;
    onComplete?: () => void;
  } = $props();

  const { info, abilities, feats } = getCharacterStore();
  const character: Character | null = getCurrentCharacter();

  let system = $state<RuleSystem | null>(null);
  let picks = $state<string[][]>([]);
  let errors = $state<string[]>([]);

  const levelled = $derived(
    system && character && levelUpData ? getLevelledCharacter(character, system, levelUpData, picks) : null
  );
  const hitPointGain = $derived(levelled && character ? levelled.info.hp.max - character.info.hp.max : 0);
  const cap = $derived(system?.advancement?.improvement.cap ?? 0);

  onMount(() => {
    if (!character) return;

    getSystemStack(character.systems, character.overlay ?? undefined)
      .then((loaded) => (system = loaded))
      .catch((reason) => (errors = [reason instanceof Error ? reason.message : String(reason)]));
  });

  function closeDialog() {
    isOpen = false;
    picks = [];
    errors = [];
    onComplete?.();
  }

  function getTitle(id: string): string {
    return system?.attributes.find((attribute) => attribute.id === id)?.title ?? id;
  }

  function getScore(id: string): number {
    const held = character?.abilities.find((ability) => getAttributeId(ability.title) === id);
    return held?.score ?? system?.attributes.find((attribute) => attribute.id === id)?.default ?? 0;
  }

  function getCount(index: number, id: string): number {
    return (picks[index] ?? []).filter((picked) => picked === id).length;
  }

  function postPick(index: number, id: string) {
    const choice = levelUpData?.choices[index];
    const held = picks[index] ?? [];
    if (!choice || held.length >= choice.maxSelections) return;
    if (getScore(id) + getCount(index, id) >= cap) return;

    const next = [...picks];
    next[index] = [...held, id];
    picks = next;
  }

  function deletePicks(index: number) {
    const next = [...picks];
    next[index] = [];
    picks = next;
  }

  function validateSelections(): boolean {
    errors = [];

    if (!levelUpData) return false;

    levelUpData.choices.forEach((choice, index) => {
      if ((picks[index] ?? []).length < choice.maxSelections) {
        errors.push(`${choice.title}: spend all ${choice.maxSelections} points`);
      }
    });

    return errors.length === 0;
  }

  function confirmLevelUp() {
    if (!validateSelections() || !levelUpData || !levelled) return;

    info.set(levelled.info);
    abilities.set(levelled.abilities);
    feats.set(levelled.feats);

    const level = levelUpData.level;
    closeDialog();

    window.dispatchEvent(new CustomEvent('playLevelUp'));
    window.dispatchEvent(new CustomEvent('showFunnyText', {
      detail: { text: `Level ${level} achieved! Glory awaits!`, category: 'levelUp' }
    }));
    window.dispatchEvent(new CustomEvent('showLevelUpAnimation', { detail: { level } }));
  }
</script>


{#if levelUpData}
  <BaseDialog
    isOpen={isOpen}
    onClose={closeDialog}
    title="Level {levelUpData.level}"
    description="What the new level gives, and the choices it asks of you; Level up writes them onto the sheet."
    width="44rem"
    maxWidth="95vw"
    maxHeight="90vh"
  >
    <div class="ledger">
      <section class="gains">
        <div class="gain">
          <span class="gain-label">Hit die</span>
          <span class="gain-value">+1d{levelUpData.hitDiceGain.die}</span>
        </div>
        <div class="gain">
          <span class="gain-label">Hit points</span>
          <span class="gain-value">+{hitPointGain}</span>
        </div>
        <div class="gain">
          <span class="gain-label">Proficiency</span>
          <span class="gain-value">+{levelUpData.proficiencyBonus}</span>
        </div>
      </section>

      {#if levelUpData.spellSlotChanges}
        <section class="part">
          <header class="head">
            <h3 class="dnd-heading">Spell slots at level {levelUpData.level}</h3>
          </header>
          <div class="slots">
            {#each Object.entries(levelUpData.spellSlotChanges) as [level, slots]}
              <div class="slot">
                <span class="slot-level">{level}{level === '1' ? 'st' : level === '2' ? 'nd' : level === '3' ? 'rd' : 'th'} level</span>
                <span class="slot-count">{slots} slots</span>
              </div>
            {/each}
          </div>
        </section>
      {/if}

      {#if levelUpData.newFeatures.length > 0}
        <section class="part">
          <header class="head">
            <h3 class="dnd-heading">New features</h3>
          </header>
          <ul class="boons">
            {#each levelUpData.newFeatures as feature}
              <li class="boon">
                <strong class="boon-name">{feature.title}</strong>
                <p class="boon-note">{feature.description}</p>
              </li>
            {/each}
          </ul>
        </section>
      {/if}

      {#if levelUpData.choices.length > 0}
        <section class="part">
          <header class="head">
            <h3 class="dnd-heading">Choices</h3>
          </header>
          <div class="ward">
            {#each levelUpData.choices as choice, index}
              <div class="choice">
                <div class="choice-head">
                  <h4 class="choice-title">{choice.title}</h4>
                  <span class="choice-count">{(picks[index] ?? []).length} / {choice.maxSelections}</span>
                  <IconBtn title="Clear the picks" disabled={(picks[index] ?? []).length === 0} onclick={() => deletePicks(index)}><Glyph name={ACTION_GLYPHS.revert} /></IconBtn>
                </div>
                <p class="choice-note">{choice.description}</p>

                <div class="raise">
                  {#each choice.options as id (id)}
                    <Stat
                      label={getTitle(id)}
                      value={getScore(id) + getCount(index, id)}
                      score={getCount(index, id) > 0 ? `+${getCount(index, id)}` : undefined}
                      lit={getCount(index, id) > 0}
                      title="Raise {getTitle(id)} by one"
                      onclick={() => postPick(index, id)}
                    />
                  {/each}
                </div>
              </div>
            {/each}
          </div>
        </section>
      {/if}

      {#if errors.length > 0}
        <section class="ward ward-bane" role="alert">
          <h3 class="ward-title">Still to choose</h3>
          <ul class="banes">
            {#each errors as error}
              <li>{error}</li>
            {/each}
          </ul>
        </section>
      {/if}
    </div>
    {#snippet actions()}
      <Button variant="primary" disabled={!levelled} onclick={confirmLevelUp}>Level up</Button>
    {/snippet}
  </BaseDialog>
{/if}

<style>
  .ledger {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
  }

  .part {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .gains {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr));
    gap: var(--space-3);
  }

  .gain {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-4) var(--space-3);
    border-radius: var(--radius-lg);
    background: var(--ground-veil);
  }

  .gain-label {
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .gain-value {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1.1;
    color: var(--ink);
  }

  .ward {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .ward-title {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .ward-bane {
    padding: var(--space-4);
    border-radius: var(--radius-lg);
    background: color-mix(in srgb, var(--state-bad) 12%, transparent);
  }

  .ward-bane .ward-title {
    font-size: var(--text-md);
    color: var(--state-bad);
  }

  .slots {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(8.75rem, 100%), 1fr));
    gap: var(--space-2);
  }

  .slot {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .slot-level {
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .slot-count {
    font-family: var(--font-figures);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink);
  }

  .boons {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .boon {
    padding-block: var(--space-3);
    border-block-start: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .boon:first-child {
    border-block-start: none;
    padding-block-start: 0;
  }

  .boon-name {
    display: block;
    margin-bottom: var(--space-1);
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-weight: 600;
    color: var(--ink);
  }

  .boon-note {
    margin: 0;
    font-family: var(--font-prose);
    font-size: var(--text-sm);
    line-height: 1.6;
    color: var(--ink-dim);
  }

  .choice {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-4);
    border-radius: var(--radius-lg);
    background: var(--ground-veil);
  }

  .choice-head {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  .choice-title {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: var(--text-md);
    font-weight: 600;
    color: var(--ink);
  }

  .choice-count {
    font-family: var(--font-figures);
    font-size: var(--text-sm);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--metal-bright);
  }

  .choice-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .raise {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(7rem, 100%), 1fr));
    gap: var(--space-2);
  }

  .banes {
    margin: 0;
    padding-inline-start: var(--space-5);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  @media (max-width: 40rem) {
    .raise {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
